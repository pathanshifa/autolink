package templates

import "fmt"

func Welcome(firstName string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
  <h2>Welcome to Autolink, %s!</h2>
  <p>Your account has been created successfully.</p>
  <p>You can now log in and start using Autolink.</p>
  <br/>
  <p>Thanks,<br/>The Autolink Team</p>
</body>
</html>`, firstName)
}