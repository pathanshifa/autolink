package email

import (
	"autolink/internal/email/templates"
	"autolink/internal/infrastructure/smtp"
	"context"
)

type emailSender struct {
	client *smtp.Client
}

func NewEmailSender(client *smtp.Client) EmailSender {
	return &emailSender{client: client}
}

func (s *emailSender) SendWelcome(ctx context.Context, to, firstName string) error {
	return s.client.Send(to, "Welcome to Autolink!", templates.Welcome(firstName))
}

func (s *emailSender) SendPasswordReset(ctx context.Context, to, firstName, resetLink string) error {
	return s.client.Send(to, "Reset your Autolink password", templates.PasswordReset(firstName, resetLink))
}

func (s *emailSender) SendEmailVerification(ctx context.Context, to, firstName, verifyLink string) error {
	return s.client.Send(to, "Verify your Autolink email", templates.EmailVerification(firstName, verifyLink))
}

func (s *emailSender) SendTenantInvite(ctx context.Context, to, firstName, tenantName, inviteLink string) error {
	return s.client.Send(to, "You've been invited to "+tenantName, templates.TenantInvite(firstName, tenantName, inviteLink))
}
