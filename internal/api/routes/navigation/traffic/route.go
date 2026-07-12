package navtraffic

import (
	"net/http"
	"octara-maps-proxy/internal/api/routes"
	"octara-maps-proxy/internal/db"
	"strings"

	"github.com/gin-gonic/gin"
)

type getAlertRequest struct {
	Routes []string `json:"routes"`
}

func init() {
	routes.Add(routes.Route{
		Method:  http.MethodPost,
		Path:    "/navigation/traffic/getalert",
		Handler: handleGetAlert,
	})
}

func handleGetAlert(c *gin.Context) {
	b, exists := c.MustGet("db").(*db.DB)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Missing DB"})
		return
	}

	var req getAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if len(req.Routes) == 0 {
		c.JSON(http.StatusOK, []db.TrafficEvent{})
		return
	}

	normalized := make([]string, 0, len(req.Routes))
	for _, r := range req.Routes {
		r = strings.TrimSpace(r)
		r = strings.ToUpper(r)
		if r != "" {
			normalized = append(normalized, r)
		}
	}

	if len(normalized) == 0 {
		c.JSON(http.StatusOK, []db.TrafficEvent{})
		return
	}

	var events []db.TrafficEvent
	if err := b.GormDB.
		Where("is_ended = false AND UPPER(road_name) IN ?", normalized).
		Find(&events).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch traffic data"})
		return
	}

	if events == nil {
		events = []db.TrafficEvent{}
	}

	c.JSON(http.StatusOK, events)
}
