package models

import "time"

type Job struct {
	ID         string    `bson:"_id,omitempty" json:"id"`
	Title      string    `bson:"title" json:"title"`
	Subject    string    `bson:"subject" json:"subject"`
	Body       string    `bson:"body" json:"body"`
	Recipients []string  `bson:"recipients" json:"recipients"`
	Cron       string    `bson:"cron" json:"cron"` // cron expression
	CreatedAt  time.Time `bson:"created_at" json:"created_at"`
}
