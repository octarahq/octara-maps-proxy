package route

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"

	"octara-maps-proxy/internal/api/routes"
	"octara-maps-proxy/internal/db"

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

func fetchHazards(DB *db.DB, minLat, minLon, maxLat, maxLon float64, path [][]float64) []map[string]interface{} {
	hazards := []map[string]interface{}{}

	var dbHazards []db.Hazard
	res := DB.GormDB.Where("lat BETWEEN ? AND ? AND lon BETWEEN ? AND ?", minLat, maxLat, minLon, maxLon).Find(&dbHazards)
	if res.Error != nil {
		fmt.Println("DB error:", res.Error)
		return hazards
	}

	for _, el := range dbHazards {
		distAlong, distToRoute := getDistanceAlongRoute(el.Lon, el.Lat, path)
		if distToRoute > 50 {
			continue
		}

		hazards = append(hazards, map[string]interface{}{
			"id":                   el.ID,
			"type":                 el.Type,
			"subtype":              el.Subtype,
			"lat":                  el.Lat,
			"lon":                  el.Lon,
			"distance_along_route": distAlong,
			"length_meters":        0,
		})
	}

	return hazards
}

func handleNavigationRoute(c *gin.Context) {
	DB := c.MustGet("db").(*db.DB)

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

				hazards := fetchHazards(DB, minLat, minLon, maxLat, maxLon, path)
				routeMap["hazards"] = hazards
			}
		}
	}

	c.JSON(http.StatusOK, osrmData)
}
