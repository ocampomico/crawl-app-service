package main

import (
	"crawl-app-service/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func main() {
	log.SetFormatter(&log.TextFormatter{FullTimestamp: true})
	log.SetLevel(log.InfoLevel)

	router := gin.Default()

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept"}
	router.Use(cors.New(corsConfig))

	// Register routes.
	api := router.Group("/api")
	{
		api.GET("/health", handlers.Health)
		api.GET("/geocode", handlers.Geocode)
		api.POST("/search", handlers.Search)
		api.GET("/autocomplete", handlers.Autocomplete)
		api.GET("/weather", handlers.Weather)
	}

	log.Info("crawl-app-service starting on :8080")
	if err := router.Run(":8080"); err != nil {
		log.WithError(err).Fatal("failed to start server")
	}
}
