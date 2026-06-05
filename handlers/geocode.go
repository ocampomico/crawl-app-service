package handlers

import (
	"net/http"

	"crawl-app-service/services"

	"github.com/gin-gonic/gin"
)

// Geocode handles GET /api/geocode?q=<address>.
func Geocode(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'q' is required"})
		return
	}

	result, err := services.Geocode(q)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
