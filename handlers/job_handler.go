package handlers

import (
	"context"
	"job_scheduler/db"
	"job_scheduler/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreateJob(c *gin.Context) {
	var job models.Job

	// Bind JSON input
	if err := c.BindJSON(&job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Add metadata
	job.ID = primitive.NewObjectID().Hex()
	job.CreatedAt = time.Now()

	// Insert into MongoDB
	_, err := db.Client.Database(db.Client.Database("scheduler").Name()).Collection("jobs").InsertOne(context.TODO(), job)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save job"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Job created successfully", "job": job})
}
