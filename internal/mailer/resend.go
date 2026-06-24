package mailer

import (
	"fmt"

	"github.com/resend/resend-go/v2"

	"flystack-backend-go/internal/config"
)

// ResendMailer отправляет письма через HTTP API Resend (https://resend.com).
// Используется вместо SMTP, когда задан RESEND_API_KEY. Отправитель (From)
// должен быть на домене, подтверждённом в дашборде Resend (flystack.website).
type ResendMailer struct {
	client *resend.Client
	from   string
}

func NewResendMailer(cfg config.ResendConfig) *ResendMailer {
	return &ResendMailer{
		client: resend.NewClient(cfg.APIKey),
		from:   cfg.From,
	}
}

func (m *ResendMailer) SendVerification(to, verifyURL string) error {
	subject := "Подтверждение почты — Flystack"
	text := fmt.Sprintf(
		"Здравствуйте!\n\n"+
			"Чтобы подтвердить почту и активировать аккаунт Flystack, перейдите по ссылке:\n%s\n\n"+
			"Если вы не регистрировались, просто проигнорируйте это письмо.\n",
		verifyURL,
	)
	html := fmt.Sprintf(
		`<p>Здравствуйте!</p>`+
			`<p>Чтобы подтвердить почту и активировать аккаунт Flystack, нажмите на кнопку:</p>`+
			`<p><a href="%s" style="display:inline-block;padding:12px 20px;`+
			`background:#7b61ff;color:#fff;border-radius:12px;text-decoration:none">Подтвердить почту</a></p>`+
			`<p>Или перейдите по ссылке: <a href="%s">%s</a></p>`+
			`<p style="color:#888">Если вы не регистрировались, просто проигнорируйте это письмо.</p>`,
		verifyURL, verifyURL, verifyURL,
	)
	return m.send(to, subject, html, text)
}

// Send отправляет произвольное текстовое письмо (fallback-уведомления).
func (m *ResendMailer) Send(to, subject, body string) error {
	return m.send(to, subject, "", body)
}

func (m *ResendMailer) send(to, subject, html, text string) error {
	params := &resend.SendEmailRequest{
		From:    m.from,
		To:      []string{to},
		Subject: subject,
	}
	if html != "" {
		params.Html = html
	}
	if text != "" {
		params.Text = text
	}
	if _, err := m.client.Emails.Send(params); err != nil {
		return fmt.Errorf("resend send: %w", err)
	}
	return nil
}