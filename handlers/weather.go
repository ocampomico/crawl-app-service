package handlers

import (
	"net/http"
	"strconv"

	"crawl-app-service/services"

	"github.com/gin-gonic/gin"
)

// Weather handles GET /api/weather?lat=<lat>&lng=<lng>.
func Weather(c *gin.Context) {
	latStr := c.Query("lat")
	lngStr := c.Query("lng")

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'lat' must be a valid number"})
		return
	}

	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'lng' must be a valid number"})
		return
	}

	result, err := services.GetWeather(lat, lng)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
