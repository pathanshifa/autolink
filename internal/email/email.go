package email

import (
	"autolink/internal/infrastructure/smtp"
)

type Email struct {
	Sender EmailSender
}

func NewEmail(client *smtp.Client) *Email {
	return &Email{
		Sender: NewEmailSender(client),
	}
}