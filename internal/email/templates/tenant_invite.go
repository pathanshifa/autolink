package templates

import "fmt"

func TenantInvite(firstName, tenantName, inviteLink string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
  <h2>Hi %s, you've been invited!</h2>
  <p>You have been invited to join <strong>%s</strong> on Autolink.</p>
  <p>Click the button below to accept the invitation.</p>
  <br/>
  <a href="%s" style="background-color:#4F46E5;color:white;padding:12px 24px;text-decoration:none;border-radius:4px;">
    Accept Invite
  </a>
  <br/><br/>
  <p>If you were not expecting this invitation, you can safely ignore this email.</p>
  <p>Thanks,<br/>The Autolink Team</p>
</body>
</html>`, firstName, tenantName, inviteLink)
}