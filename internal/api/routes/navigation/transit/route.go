package transit

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"octara-maps-proxy/internal/api/middleware"
	"octara-maps-proxy/internal/api/routes"
	"octara-maps-proxy/internal/config"
	models "octara-maps-proxy/pkg/models/nativation/transit"

	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type cacheEntry struct {
	data      models.Primresponsefull
	expiresAt time.Time
}

var (
	routeCache = struct {
		sync.RWMutex
		m map[string]cacheEntry
	}{m: make(map[string]cacheEntry)}

	rawRouteCache = struct {
		sync.RWMutex
		m map[string]rawCacheEntry
	}{m: make(map[string]rawCacheEntry)}
)

type rawCacheEntry struct {
	data      json.RawMessage
	expiresAt time.Time
}

func init() {
	routes.Add(routes.Route{
		Method:  http.MethodGet,
		Path:    "/navigation/transit",
		Handler: handleTransit,
	})

	StartCacheJanitor(5 * time.Minute)
}

func StartCacheJanitor(interval time.Duration) {
	go func() {
		for {
			time.Sleep(interval)
			routeCache.Lock()
			for k, v := range routeCache.m {
				if time.Now().After(v.expiresAt) {
					delete(routeCache.m, k)
				}
			}
			routeCache.Unlock()
		}
	}()
}

func injectTransportModes(params url.Values) {
	if len(params["first_section_mode[]"]) == 0 {
		params.Add("first_section_mode[]", "walking")
		params.Add("first_section_mode[]", "bike")
		params.Add("first_section_mode[]", "bss")
	}
	if len(params["last_section_mode[]"]) == 0 {
		params.Add("last_section_mode[]", "walking")
		params.Add("last_section_mode[]", "bike")
		params.Add("last_section_mode[]", "bss")
	}
}

func handleTransit(c *gin.Context) {
	rateLimit := middleware.RateLimiter()
	rateLimit(c)
	if c.IsAborted() {
		return
	}

	cfg, exists := c.MustGet("config").(config.Env)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Missing config files"})
		return
	}

	primQueryParams := url.Values{}

	fromID := c.Query("from_id")
	fromLat := c.Query("from_lat")
	fromLon := c.Query("from_lon")

	var from string
	if fromID != "" {
		from = fromID
	} else if fromLat != "" && fromLon != "" {
		from = fromLon + ";" + fromLat
	} else {
		from = c.Query("from")
	}

	toID := c.Query("to_id")
	toLat := c.Query("to_lat")
	toLon := c.Query("to_lon")

	var to string
	if toID != "" {
		to = toID
	} else if toLat != "" && toLon != "" {
		to = toLon + ";" + toLat
	} else {
		to = c.Query("to")
	}

	if from != "" {
		primQueryParams.Set("from", from)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing departure location"})
		return
	}

	if to != "" {
		primQueryParams.Set("to", to)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing arrival location"})
		return
	}

	for key, values := range c.Request.URL.Query() {
		if key == "from_lat" || key == "from_lon" || key == "to_lat" || key == "to_lon" || key == "from_id" || key == "to_id" || key == "from" || key == "to" {
			continue
		}
		for _, value := range values {
			primQueryParams.Add(key, value)
		}
	}

	injectTransportModes(primQueryParams)

	queryString := primQueryParams.Encode()
	cacheKey := c.Request.URL.String()

	routeCache.RLock()
	if entry, found := routeCache.m[cacheKey]; found && time.Now().Before(entry.expiresAt) {
		routeCache.RUnlock()
		response := gin.H{}
		data, _ := json.Marshal(entry.data)
		json.Unmarshal(data, &response)
		response["cached"] = true
		c.JSON(http.StatusOK, response)
		return
	}
	routeCache.RUnlock()

	finalURL := "https://prim.iledefrance-mobilites.fr/marketplace/v2/navitia/journeys?" + queryString
	log.Printf("[transit] PRIM request: %s", finalURL)

	req, err := http.NewRequest("GET", finalURL, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Request creation error"})
		return
	}
	req.Header.Set("apiKey", cfg.PrimApiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to contact PRIM"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.JSON(resp.StatusCode, gin.H{"error": "Error from transport partner", "status": resp.StatusCode})
		return
	}

	var primData models.Primresponsefull
	if err := json.NewDecoder(resp.Body).Decode(&primData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error parsing JSON", "details": err.Error()})
		return
	}

	var filteredJourneys []models.Journeys
	for _, journey := range primData.Journeys {
		hasPT := false
		for _, section := range journey.Sections {
			if section.Type == "public_transport" || section.Type == "on_demand_transport" {
				hasPT = true
				break
			}
		}
		if !hasPT {
			continue
		}

		var newTags []string
		for _, tag := range journey.Tags {
			if tag != "walking" {
				newTags = append(newTags, tag)
			}
		}
		newTags = append(newTags, "public_transport")
		journey.Tags = newTags

		filteredJourneys = append(filteredJourneys, journey)
	}

	if len(filteredJourneys) > 0 {
		primData.Journeys = filteredJourneys
	} else {
		c.JSON(http.StatusNotFound, gin.H{"error": "No available transit"})
		return
	}

	routeCache.Lock()
	routeCache.m[cacheKey] = cacheEntry{
		data:      primData,
		expiresAt: time.Now().Add(1 * time.Minute),
	}
	routeCache.Unlock()

	response := gin.H{}
	data, _ := json.Marshal(primData)
	json.Unmarshal(data, &response)
	response["cached"] = false
	c.JSON(http.StatusOK, response)
}
