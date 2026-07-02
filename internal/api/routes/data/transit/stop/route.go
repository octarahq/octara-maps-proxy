package stop

import (
	"fmt"
	"net/http"
	"octara-maps-proxy/internal/api/routes"
	"octara-maps-proxy/internal/db"
	"time"

	"github.com/gin-gonic/gin"
)

func init() {
	routes.Add(routes.Route{
		Method:  http.MethodGet,
		Path:    "/data/transit/stop/:id",
		Handler: handleStopInfo,
	})
}

func handleStopInfo(c *gin.Context) {
	b, exists := c.MustGet("db").(*db.DB)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Missing DB"})
		return
	}

	id := c.Param("id")
	t := c.Query("time")
	if t == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Missing query : time"})
		return
	}

	parsed, err := time.Parse(time.RFC3339, t)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid time"})
		return
	}

	var stop db.Stop
	if err := b.GormDB.First(&stop, "stop_id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stop not found"})
		return
	}

	seconds := parsed.Hour()*3600 + parsed.Minute()*60 + parsed.Second()
	seconds = seconds - 3600
	weekday := parsed.Weekday()
	weekdayColumn := map[time.Weekday]string{
		time.Monday:    "Trip__Service__Monday",
		time.Tuesday:   "Trip__Service__Tuesday",
		time.Wednesday: "Trip__Service__Wednesday",
		time.Thursday:  "Trip__Service__Thursday",
		time.Friday:    "Trip__Service__Friday",
		time.Saturday:  "Trip__Service__Saturday",
		time.Sunday:    "Trip__Service__Sunday",
	}[weekday]

	var stopTimes []db.StopTime
	if err := b.GormDB.
		Preload("Trip").
		Preload("Trip.Route").
		Preload("Trip.Service").
		Preload("Stop").
		Joins("Trip").
		Joins("Trip.Service").
		Where("stop_id = ? AND arrival_time > ? AND "+weekdayColumn+" = ?", id, seconds, true).
		Order("arrival_time ASC").
		Find(&stopTimes).Error; err != nil {
		fmt.Println("DB error:", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"stop":       stop,
		"departures": stopTimes,
	})
}
