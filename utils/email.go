package utils

import (
	"fmt"
	"job_scheduler/config"

	"gopkg.in/gomail.v2"
)

// SendEmail sends an email to multiple recipients (one by one so they can't see each other)
func SendEmail(to []string, subject, body string) error {
	for _, recipient := range to {
		m := gomail.NewMessage()
		m.SetHeader("From", config.AppConfig.SMTPUser)
		m.SetHeader("To", recipient) // only this recipient
		m.SetHeader("Subject", subject)
		m.SetBody("text/html", body)

		d := gomail.NewDialer(
			config.AppConfig.SMTPHost,
			587,
			config.AppConfig.SMTPUser,
			config.AppConfig.SMTPPass,
		)

		if err := d.DialAndSend(m); err != nil {
			fmt.Println("❌ Failed to send email to:", recipient, err)
			return err // stop and return the error
		} else {
			fmt.Println("✅ Email sent to:", recipient)
		}
	}
	return nil // all emails sent successfully
}
