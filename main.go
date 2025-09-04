package main

import (
	"linkshare-mvp/database"
	"linkshare-mvp/handlers"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()

	r := gin.Default()

	r.Static("/static", "./static")
	r.StaticFile("/", "./static/index.html")

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Test endpoint
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "LinkShare MVP is running!",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		api.POST("/links", handlers.CreateLink)
		api.GET("/links", handlers.GetLinks)
		api.DELETE("/links/:id", handlers.DeleteLink)

		api.POST("/sync/register", handlers.CreateSyncToken)
		api.GET("/sync/devices", handlers.GetSyncTokens)
		api.GET("/sync/:token/links", handlers.GetLinksByToken)
		api.POST("/sync/:token/links", handlers.CreateLinkByToken)
		api.GET("/sync/:token/qrcode", handlers.GetSyncQRCode)
	}

	log.Println("🚀 LinkShare MVP starting on http://localhost:8080")
	r.Run(":8080")
}
