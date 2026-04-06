package templates

import "fmt"

func EmailVerification(firstName, verifyLink string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
  <h2>Hi %s, verify your email</h2>
  <p>Thanks for signing up for Autolink. Please verify your email address.</p>
  <p>Click the button below. This link expires in 24 hours.</p>
  <br/>
  <a href="%s" style="background-color:#4F46E5;color:white;padding:12px 24px;text-decoration:none;border-radius:4px;">
    Verify Email
  </a>
  <br/><br/>
  <p>If you did not create an account, you can safely ignore this email.</p>
  <p>Thanks,<br/>The Autolink Team</p>
</body>
</html>`, firstName, verifyLink)
}