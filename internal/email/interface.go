package email

import "context"

type EmailSender interface {
	SendWelcome(ctx context.Context, to, firstName string) error
	SendPasswordReset(ctx context.Context, to, firstName, resetLink string) error
	SendEmailVerification(ctx context.Context, to, firstName, verifyLink string) error
	SendTenantInvite(ctx context.Context, to, firstName, tenantName, inviteLink string) error
}