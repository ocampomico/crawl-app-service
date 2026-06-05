package handlers

import (
	"net/http"

	"crawl-app-service/services"

	"github.com/gin-gonic/gin"
)

// Autocomplete handles GET /api/autocomplete?q=<query>.
func Autocomplete(c *gin.Context) {
	q := c.Query("q")
	if len(q) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'q' must be at least 2 characters"})
		return
	}

	suggestions, err := services.Autocomplete(q)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"suggestions": suggestions})
}
