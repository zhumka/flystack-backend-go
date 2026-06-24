package mailer

// Mailer отправляет письма. Интерфейс позволяет подменять реализацию
// (SMTP в проде, лог-заглушку в dev/тестах) без правок сервисов.
type Mailer interface {
	// SendVerification отправляет письмо со ссылкой подтверждения почты.
	SendVerification(to, verifyURL string) error
	// Send отправляет произвольное текстовое письмо (напр. fallback-уведомление).
	Send(to, subject, body string) error
}
