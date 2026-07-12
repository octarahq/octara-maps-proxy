package traffic

import (
	"math"
	"net/http"
	"octara-maps-proxy/internal/api/routes"
	"octara-maps-proxy/internal/db"
	"strconv"

	"github.com/gin-gonic/gin"
)

func init() {
	routes.Add(routes.Route{
		Method:  http.MethodGet,
		Path:    "/data/traffic/:z/:x/:y",
		Handler: handleTrafficData,
	})
	routes.Add(routes.Route{
		Method:  http.MethodGet,
		Path:    "/data/traffic",
		Handler: handleAllTrafficData,
	})
}

func handleAllTrafficData(c *gin.Context) {
	b, exists := c.MustGet("db").(*db.DB)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Missing DB"})
		return
	}

	var events []db.TrafficEvent
	if err := b.GormDB.Find(&events).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch traffic data"})
		return
	}

	c.JSON(http.StatusOK, events)
}

func tileToBoundingBox(x, y, z int) (minLat, maxLat, minLon, maxLon float64) {
	n := math.Exp2(float64(z))
	minLon = float64(x)/n*360.0 - 180.0
	maxLon = float64(x+1)/n*360.0 - 180.0

	maxLat = math.Atan(math.Sinh(math.Pi*(1-2*float64(y)/n))) * 180.0 / math.Pi
	minLat = math.Atan(math.Sinh(math.Pi*(1-2*float64(y+1)/n))) * 180.0 / math.Pi

	return minLat, maxLat, minLon, maxLon
}

func handleTrafficData(c *gin.Context) {
	b, exists := c.MustGet("db").(*db.DB)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Missing DB"})
		return
	}

	z, errZ := strconv.Atoi(c.Param("z"))
	x, errX := strconv.Atoi(c.Param("x"))
	yStr := c.Param("y")

	if len(yStr) > 5 && yStr[len(yStr)-5:] == ".json" {
		yStr = yStr[:len(yStr)-5]
	}
	y, errY := strconv.Atoi(yStr)

	if errZ != nil || errX != nil || errY != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tile coordinates"})
		return
	}

	minLat, maxLat, minLon, maxLon := tileToBoundingBox(x, y, z)

	events := make([]db.TrafficEvent, 0)
	if err := b.GormDB.Where("lat >= ? AND lat <= ? AND lon >= ? AND lon <= ?", minLat, maxLat, minLon, maxLon).Find(&events).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch traffic data"})
		return
	}

	c.JSON(http.StatusOK, events)
}
