package mail

import "log/slog"

// ConsoleMailer is the dev email provider. It NEVER claims delivery:
// it only logs that a message would be sent, and prints the token so
// the developer can complete verification / reset flows locally.
// Configure a real SMTP/API provider before production.
type ConsoleMailer struct{}

func (ConsoleMailer) SendVerification(email, token string) {
	slog.Info("mail: verification (console mailer, NOT delivered by email)",
		"email", email, "verification_token", token)
}
func (ConsoleMailer) SendReset(email, token string) {
	slog.Info("mail: password reset (console mailer, NOT delivered by email)",
		"email", email, "reset_token", token)
}
func (ConsoleMailer) SendNotification(email, subject, body string) {
	slog.Info("mail: notification (console mailer)", "email", email, "subject", subject)
}
