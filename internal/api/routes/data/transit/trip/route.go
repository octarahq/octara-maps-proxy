package trip

import (
	"fmt"
	"net/http"
	"octara-maps-proxy/internal/api/routes"
	"octara-maps-proxy/internal/db"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
	routes.Add(routes.Route{
		Method:  http.MethodGet,
		Path:    "/data/transit/trip/:id",
		Handler: handleTripInfo,
	})
}

func handleTripInfo(c *gin.Context) {
	b, exists := c.MustGet("db").(*db.DB)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Missing DB"})
		return
	}

	id := c.Param("id")

	var trip db.Trip
	if err := b.GormDB.
		Preload("Service").
		Preload("StopTimes", func(db *gorm.DB) *gorm.DB {
			return db.Order("stop_sequence ASC")
		}).
		Preload("StopTimes.Stop").
		Joins("Route").
		Joins("Shape").
		Joins("Service").
		Where("trip_id = ?", id).
		Find(&trip).Error; err != nil {
		fmt.Println("DB error:", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"trip": trip,
	})
}
