package service

import (
	"context"
	"fmt"
	"log"
	"strings"

	"flystack-backend-go/internal/mailer"
	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
	"flystack-backend-go/internal/telegram"
)

// NotificationService рассылает уведомления администраторам.
// Получатели берутся из БД (управляются в админке). При сбое Telegram —
// fallback на email тем получателям, у кого указана почта.
type NotificationService struct {
	recipients *repository.NotificationRecipientRepository
	tg         *telegram.Client
	mail       mailer.Mailer
}

func NewNotificationService(
	recipients *repository.NotificationRecipientRepository,
	tg *telegram.Client,
	mail mailer.Mailer,
) *NotificationService {
	return &NotificationService{recipients: recipients, tg: tg, mail: mail}
}

// NotifyNewLead уведомляет о новой заявке. Best-effort: ошибки логируются и
// не прерывают вызывающий код (заявка уже сохранена).
func (s *NotificationService) NotifyNewLead(ctx context.Context, lead model.Lead) {
	s.dispatch(ctx, "Новая заявка на Flystack", formatLead(lead), nil)
}

// NotifyNewReview уведомляет о новом отзыве, ждущем модерации (§7 ТЗ).
// К уведомлению прикрепляются inline-кнопки «Опубликовать»/«Отклонить»,
// позволяющие модерировать отзыв прямо из Telegram.
func (s *NotificationService) NotifyNewReview(ctx context.Context, item model.ReviewListItem) {
	s.dispatch(ctx, "Новый отзыв на модерации", formatReview(item), moderationKeyboard(item.ID))
}

// dispatch рассылает уведомление активным получателям: сначала в Telegram,
// при сбое — fallback на email. markup (опционально) — inline-клавиатура.
// Best-effort, все ошибки только логируются.
func (s *NotificationService) dispatch(ctx context.Context, subject, text string, markup *telegram.InlineKeyboardMarkup) {
	recipients, err := s.recipients.ListActive(ctx)
	if err != nil {
		log.Printf("notify: list recipients: %v", err)
		return
	}
	if len(recipients) == 0 {
		log.Printf("notify: no active recipients, %q not delivered", subject)
		return
	}

	var lastErr error
	telegramFailed := false
	for _, r := range recipients {
		if r.TelegramChatID == nil {
			continue
		}
		if err := s.tg.SendMessageWithMarkup(ctx, *r.TelegramChatID, subject+"\n\n"+text, markup); err != nil {
			log.Printf("notify: telegram to %s: %v", *r.TelegramChatID, err)
			telegramFailed = true
			lastErr = err
		}
	}

	// Fallback на email при сбое Telegram-доставки.
	if telegramFailed {
		s.emailFallback(recipients, subject, text, lastErr)
	}
}

// emailFallback шлёт письмо получателям с email, добавляя текст ошибки Telegram.
func (s *NotificationService) emailFallback(recipients []model.NotificationRecipient, subject, text string, cause error) {
	body := fmt.Sprintf(
		"%s\n\n(Это письмо отправлено, потому что не удалось доставить уведомление в Telegram.)\nОшибка: %v\n",
		text, cause,
	)
	for _, r := range recipients {
		if r.Email == nil {
			continue
		}
		if err := s.mail.Send(*r.Email, "[fallback] "+subject, body); err != nil {
			log.Printf("notify: email fallback to %s: %v", *r.Email, err)
		}
	}
}

// formatLead формирует человекочитаемый текст заявки.
func formatLead(lead model.Lead) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Имя: %s\n", orDash(lead.Name))
	fmt.Fprintf(&b, "Контакт: %s\n", lead.Contact)
	fmt.Fprintf(&b, "Услуга: %s\n", orDash(lead.Service))
	fmt.Fprintf(&b, "Бюджет: %s\n", orDash(lead.Budget))
	fmt.Fprintf(&b, "Задача: %s", orDash(lead.Message))
	return b.String()
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

// formatReview формирует человекочитаемый текст отзыва для уведомления.
func formatReview(item model.ReviewListItem) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Автор: %s\n", orDash(item.AuthorName))
	fmt.Fprintf(&b, "Кто: %s\n", orDash(item.RoleText))
	fmt.Fprintf(&b, "Работа: %s\n", orDash(item.Work.Title))
	fmt.Fprintf(&b, "Оценка: %d/5\n", item.Rating)
	fmt.Fprintf(&b, "Текст: %s", item.Text)
	return b.String()
}
