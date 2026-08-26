package route

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"

	"octara-maps-proxy/internal/api/routes"

	"github.com/gin-gonic/gin"
)

func init() {
	routes.Add(routes.Route{
		Method:  http.MethodGet,
		Path:    "/navigation/route/v1/:mode/*coords",
		Handler: handleNavigationRoute,
	})
}

func haversine(lon1, lat1, lon2, lat2 float64) float64 {
	const R = 6371e3
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	dPhi := (lat2 - lat1) * math.Pi / 180
	dLambda := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dPhi/2)*math.Sin(dPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(dLambda/2)*math.Sin(dLambda/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

func getDistanceAlongRoute(pLon, pLat float64, path [][]float64) (float64, float64) {
	minDist := math.MaxFloat64
	bestIdx := 0

	for i, pt := range path {
		d := haversine(pLon, pLat, pt[0], pt[1])
		if d < minDist {
			minDist = d
			bestIdx = i
		}
	}

	distAlong := 0.0
	for i := 0; i < bestIdx; i++ {
		distAlong += haversine(path[i][0], path[i][1], path[i+1][0], path[i+1][1])
	}

	return distAlong, minDist
}

type OverpassResponse struct {
	Elements []struct {
		Id   int64             `json:"id"`
		Lat  float64           `json:"lat"`
		Lon  float64           `json:"lon"`
		Tags map[string]string `json:"tags"`
	} `json:"elements"`
}

func fetchHazards(minLat, minLon, maxLat, maxLon float64, path [][]float64) []map[string]interface{} {
	query := fmt.Sprintf(`[out:json][timeout:25];
(
  node["traffic_calming"](%f,%f,%f,%f);
  node["highway"="speed_camera"](%f,%f,%f,%f);
  node["railway"="level_crossing"](%f,%f,%f,%f);
  node["amenity"~"school|kindergarten"](%f,%f,%f,%f);
);
out center;`,
		minLat, minLon, maxLat, maxLon,
		minLat, minLon, maxLat, maxLon,
		minLat, minLon, maxLat, maxLon,
		minLat, minLon, maxLat, maxLon)

	resp, err := http.PostForm("https://overpass-api.de/api/interpreter", url.Values{"data": {query}})
	if err != nil {
		fmt.Println("Overpass error:", err)
		return []map[string]interface{}{}
	}
	defer resp.Body.Close()

	var opResp OverpassResponse
	if err := json.NewDecoder(resp.Body).Decode(&opResp); err != nil {
		fmt.Println("Overpass decode error:", err)
		return []map[string]interface{}{}
	}

	hazards := []map[string]interface{}{}

	for _, el := range opResp.Elements {
		distAlong, distToRoute := getDistanceAlongRoute(el.Lon, el.Lat, path)
		if distToRoute > 50 {
			continue
		}

		hType := "unknown"
		hSubtype := "general"

		if val, ok := el.Tags["traffic_calming"]; ok {
			hType = "speed_bump"
			hSubtype = val
		} else if el.Tags["highway"] == "speed_camera" {
			hType = "speed_camera"
			hSubtype = "fixed"
		} else if el.Tags["railway"] == "level_crossing" {
			hType = "level_crossing"
			hSubtype = el.Tags["crossing:barrier"]
			if hSubtype == "" {
				hSubtype = "unknown"
			}
		} else if el.Tags["amenity"] == "school" || el.Tags["amenity"] == "kindergarten" {
			hType = "school_zone"
			hSubtype = el.Tags["amenity"]
		}

		hazards = append(hazards, map[string]interface{}{
			"id":                   el.Id,
			"type":                 hType,
			"subtype":              hSubtype,
			"lat":                  el.Lat,
			"lon":                  el.Lon,
			"distance_along_route": distAlong,
			"length_meters":        0,
		})
	}

	return hazards
}

func handleNavigationRoute(c *gin.Context) {
	mode := c.Param("mode")
	coords := c.Param("coords")
	if strings.HasPrefix(coords, "/") {
		coords = strings.TrimPrefix(coords, "/")
	}

	osrmHost := "https://routing.openstreetmap.de/routed-car"
	if mode == "bicycling" || mode == "bike" {
		osrmHost = "https://routing.openstreetmap.de/routed-bike"
	} else if mode == "walking" || mode == "foot" {
		osrmHost = "https://routing.openstreetmap.de/routed-foot"
	}

	targetURL := fmt.Sprintf("%s/route/v1/%s/%s?%s", osrmHost, mode, coords, c.Request.URL.RawQuery)

	resp, err := http.Get(targetURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch from OSRM"})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read OSRM response"})
		return
	}

	if resp.StatusCode != http.StatusOK {
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
		return
	}

	var osrmData map[string]interface{}
	if err := json.Unmarshal(body, &osrmData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse OSRM response"})
		return
	}

	routesArr, ok := osrmData["routes"].([]interface{})
	if ok {
		for _, rObj := range routesArr {
			routeMap, ok := rObj.(map[string]interface{})
			if !ok {
				continue
			}
			geometry, ok := routeMap["geometry"].(map[string]interface{})
			if !ok {
				continue
			}
			coordinates, ok := geometry["coordinates"].([]interface{})
			if !ok {
				continue
			}

			var path [][]float64
			minLon, minLat, maxLon, maxLat := 180.0, 90.0, -180.0, -90.0
			for _, coord := range coordinates {
				point, ok := coord.([]interface{})
				if ok && len(point) >= 2 {
					lon := point[0].(float64)
					lat := point[1].(float64)
					path = append(path, []float64{lon, lat})
					if lon < minLon {
						minLon = lon
					}
					if lat < minLat {
						minLat = lat
					}
					if lon > maxLon {
						maxLon = lon
					}
					if lat > maxLat {
						maxLat = lat
					}
				}
			}

			if len(path) > 0 {
				marginLat := 0.002
				marginLon := 0.003
				minLat -= marginLat
				maxLat += marginLat
				minLon -= marginLon
				maxLon += marginLon

				hazards := fetchHazards(minLat, minLon, maxLat, maxLon, path)
				routeMap["hazards"] = hazards
			}
		}
	}

	c.JSON(http.StatusOK, osrmData)
}
