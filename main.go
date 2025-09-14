package main

import (
	"job_scheduler/config"
	"job_scheduler/db"
	"job_scheduler/handlers"
	"job_scheduler/scheduler"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load config and connect DB
	config.LoadConfig()
	db.ConnectDB()

	// Start the scheduler in the background
	go scheduler.StartScheduler()

	// Setup Gin router
	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Define route
	r.POST("/jobs", handlers.CreateJob)

	// Run server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // fallback for local
	}
	r.Run(":" + port)

}
