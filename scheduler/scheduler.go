package scheduler

import (
	"context"
	"fmt"
	"job_scheduler/db"
	"job_scheduler/models"
	"job_scheduler/utils"
	"time"

	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson"
)

func StartScheduler() {
	c := cron.New()

	go func() {
		for {
			ctx := context.TODO()
			collection := db.Client.Database("scheduler").Collection("jobs")

			cursor, err := collection.Find(ctx, bson.M{})
			if err != nil {
				fmt.Println("❌ Failed to fetch jobs:", err)
				time.Sleep(30 * time.Second)
				continue
			}

			var jobs []models.Job
			if err := cursor.All(ctx, &jobs); err != nil {
				fmt.Println("❌ Failed to parse jobs:", err)
				time.Sleep(30 * time.Second)
				continue
			}

			for _, job := range jobs {
				j := job
				_, err := c.AddFunc(j.Cron, func() {
					fmt.Println("🕒 Running job:", j.Title)
					err := utils.SendEmail(j.Recipients, j.Subject, j.Body)
					if err != nil {
						fmt.Println("❌ Job failed:", err)
					}
				})
				if err != nil {
					fmt.Println("❌ Failed to schedule job:", j.Title, err)
				}
			}

			time.Sleep(30 * time.Second) // poll every 30 seconds for new jobs
		}
	}()

	fmt.Println("✅ Scheduler started")
	c.Start()

	select {} // keep running
}
