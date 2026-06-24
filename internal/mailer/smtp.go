package mailer

import (
	"fmt"
	"net/smtp"
	"strings"

	"flystack-backend-go/internal/config"
)

// SMTPMailer отправляет письма через SMTP с PLAIN-аутентификацией.
type SMTPMailer struct {
	cfg config.SMTPConfig
}

func NewSMTPMailer(cfg config.SMTPConfig) *SMTPMailer {
	return &SMTPMailer{cfg: cfg}
}

func (m *SMTPMailer) SendVerification(to, verifyURL string) error {
	subject := "Подтверждение почты — Flystack"
	body := fmt.Sprintf(
		"Здравствуйте!\r\n\r\n"+
			"Чтобы подтвердить почту и активировать аккаунт Flystack, перейдите по ссылке:\r\n%s\r\n\r\n"+
			"Если вы не регистрировались, просто проигнорируйте это письмо.\r\n",
		verifyURL,
	)
	return m.Send(to, subject, body)
}

// Send формирует MIME-сообщение и отправляет его через SMTP.
func (m *SMTPMailer) Send(to, subject, body string) error {
	headers := map[string]string{
		"From":         m.cfg.From,
		"To":           to,
		"Subject":      subject,
		"MIME-Version": "1.0",
		"Content-Type": "text/plain; charset=\"utf-8\"",
	}

	var msg strings.Builder
	for k, v := range headers {
		fmt.Fprintf(&msg, "%s: %s\r\n", k, v)
	}
	msg.WriteString("\r\n")
	msg.WriteString(body)

	auth := smtp.PlainAuth("", m.cfg.User, m.cfg.Password, m.cfg.Host)
	if err := smtp.SendMail(m.cfg.Addr(), auth, m.cfg.From, []string{to}, []byte(msg.String())); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}
	return nil
}
