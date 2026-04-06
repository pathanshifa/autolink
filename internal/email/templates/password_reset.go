package templates

import "fmt"

func PasswordReset(firstName, resetLink string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
  <h2>Hi %s, reset your password</h2>
  <p>We received a request to reset your Autolink password.</p>
  <p>Click the button below to reset it. This link expires in 1 hour.</p>
  <br/>
  <a href="%s" style="background-color:#4F46E5;color:white;padding:12px 24px;text-decoration:none;border-radius:4px;">
    Reset Password
  </a>
  <br/><br/>
  <p>If you did not request this, you can safely ignore this email.</p>
  <p>Thanks,<br/>The Autolink Team</p>
</body>
</html>`, firstName, resetLink)
}