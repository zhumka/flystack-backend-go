package service

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
	"flystack-backend-go/internal/telegram"
)

// Префикс и действия callback_data кнопок модерации. Формат: "mod:<action>:<reviewID>".
// Влезает в лимит Telegram (64 байта): "mod:a:" + 36-символьный UUID = 42 байта.
const (
	callbackModerate = "mod"
	actionApprove    = "a"
	actionReject     = "r"
)

// pendingListLimit — сколько отзывов показывать по команде /pending.
const pendingListLimit = 10

// moderationKeyboard строит inline-клавиатуру под уведомлением об отзыве.
func moderationKeyboard(reviewID string) *telegram.InlineKeyboardMarkup {
	return &telegram.InlineKeyboardMarkup{
		InlineKeyboard: [][]telegram.InlineKeyboardButton{{
			{Text: "✅ Опубликовать", CallbackData: callbackModerate + ":" + actionApprove + ":" + reviewID},
			{Text: "❌ Отклонить", CallbackData: callbackModerate + ":" + actionReject + ":" + reviewID},
		}},
	}
}

// TelegramBot обрабатывает входящие апдейты Telegram: команды и нажатия
// кнопок модерации. Живёт в пакете service, т.к. использует доменные сервисы
// и репозитории (пакет telegram остаётся чистым API-клиентом без зависимостей).
type TelegramBot struct {
	tg         *telegram.Client
	reviews    *ReviewsService
	recipients *repository.NotificationRecipientRepository
	users      *repository.UsersRepository
}

func NewTelegramBot(
	tg *telegram.Client,
	reviews *ReviewsService,
	recipients *repository.NotificationRecipientRepository,
	users *repository.UsersRepository,
) *TelegramBot {
	return &TelegramBot{tg: tg, reviews: reviews, recipients: recipients, users: users}
}

// HandleUpdate разбирает апдейт и направляет его в нужный обработчик.
// Ошибки логируются (вебхук всегда должен отвечать 200), наружу не пробрасываются.
func (b *TelegramBot) HandleUpdate(ctx context.Context, upd telegram.Update) {
	switch {
	case upd.CallbackQuery != nil:
		b.handleCallback(ctx, upd.CallbackQuery)
	case upd.Message != nil && upd.Message.Text != "":
		b.handleMessage(ctx, upd.Message)
	}
}

// handleMessage обрабатывает текстовые команды бота.
func (b *TelegramBot) handleMessage(ctx context.Context, msg *telegram.Message) {
	chatID := strconv.FormatInt(msg.Chat.ID, 10)

	// Команда может прийти как "/start@botname" — отрезаем имя бота и аргументы.
	cmd := strings.Fields(msg.Text)[0]
	cmd = strings.SplitN(cmd, "@", 2)[0]

	switch cmd {
	case "/start", "/help":
		b.reply(ctx, chatID, helpText)
	case "/id":
		b.reply(ctx, chatID, fmt.Sprintf("ID этого чата: %s\nДобавьте его в получатели уведомлений в админке (или используйте /subscribe).", chatID))
	case "/subscribe":
		b.handleSubscribe(ctx, chatID)
	case "/pending":
		b.handlePending(ctx, chatID)
	default:
		b.reply(ctx, chatID, "Неизвестная команда. "+helpText)
	}
}

const helpText = "Бот модерации Flystack.\n\n" +
	"/subscribe — получать уведомления о новых отзывах и заявках в этот чат\n" +
	"/pending — показать отзывы, ожидающие модерации\n" +
	"/id — показать ID этого чата\n\n" +
	"Под каждым уведомлением об отзыве есть кнопки «Опубликовать» и «Отклонить»."

// handleSubscribe регистрирует чат как активного получателя уведомлений.
func (b *TelegramBot) handleSubscribe(ctx context.Context, chatID string) {
	existing, err := b.recipients.ListAll(ctx)
	if err != nil {
		log.Printf("bot: list recipients: %v", err)
		b.reply(ctx, chatID, "Не удалось подписать чат, попробуйте позже.")
		return
	}
	for _, r := range existing {
		if r.TelegramChatID != nil && *r.TelegramChatID == chatID {
			b.reply(ctx, chatID, "Этот чат уже получает уведомления.")
			return
		}
	}

	rec := model.NotificationRecipient{
		Label:          "Telegram " + chatID,
		TelegramChatID: &chatID,
		Active:         true,
	}
	if err := b.recipients.Create(ctx, &rec); err != nil {
		log.Printf("bot: create recipient: %v", err)
		b.reply(ctx, chatID, "Не удалось подписать чат, попробуйте позже.")
		return
	}
	b.reply(ctx, chatID, "Готово! Этот чат будет получать уведомления о новых отзывах и заявках.")
}

// handlePending показывает отзывы со статусом pending с кнопками модерации.
func (b *TelegramBot) handlePending(ctx context.Context, chatID string) {
	items, err := b.reviews.AdminList(ctx, model.ReviewStatusPending, model.LocaleRU)
	if err != nil {
		log.Printf("bot: list pending: %v", err)
		b.reply(ctx, chatID, "Не удалось получить список, попробуйте позже.")
		return
	}
	if len(items) == 0 {
		b.reply(ctx, chatID, "Отзывов на модерации нет 🎉")
		return
	}

	shown := items
	if len(shown) > pendingListLimit {
		shown = shown[:pendingListLimit]
	}
	for _, it := range shown {
		if err := b.tg.SendMessageWithMarkup(ctx, chatID, formatReview(it), moderationKeyboard(it.ID)); err != nil {
			log.Printf("bot: send pending item: %v", err)
		}
	}
	if len(items) > pendingListLimit {
		b.reply(ctx, chatID, fmt.Sprintf("Показаны первые %d из %d. Остальные — в админке.", pendingListLimit, len(items)))
	}
}

// handleCallback обрабатывает нажатие inline-кнопки модерации.
func (b *TelegramBot) handleCallback(ctx context.Context, cb *telegram.CallbackQuery) {
	parts := strings.SplitN(cb.Data, ":", 3)
	if len(parts) != 3 || parts[0] != callbackModerate {
		b.tg.AnswerCallbackQuery(ctx, cb.ID, "Непонятное действие")
		return
	}
	action, reviewID := parts[1], parts[2]

	status, verb := model.ReviewStatusApproved, "опубликован"
	if action == actionReject {
		status, verb = model.ReviewStatusRejected, "отклонён"
	} else if action != actionApprove {
		b.tg.AnswerCallbackQuery(ctx, cb.ID, "Непонятное действие")
		return
	}

	moderatorID, ok := b.authorizeModerator(ctx, cb)
	if !ok {
		b.tg.AnswerCallbackQuery(ctx, cb.ID, "Нет прав на модерацию")
		return
	}

	if err := b.reviews.Moderate(ctx, reviewID, status, moderatorID); err != nil {
		log.Printf("bot: moderate %s -> %s: %v", reviewID, status, err)
		b.tg.AnswerCallbackQuery(ctx, cb.ID, "Не удалось изменить статус")
		return
	}

	b.tg.AnswerCallbackQuery(ctx, cb.ID, "Отзыв "+verb)

	// Обновляем исходное сообщение: убираем кнопки и помечаем результат.
	if cb.Message != nil {
		chatID := strconv.FormatInt(cb.Message.Chat.ID, 10)
		text := cb.Message.Text + "\n\n— Отзыв " + verb
		if err := b.tg.EditMessageText(ctx, chatID, cb.Message.MessageID, text, nil); err != nil {
			log.Printf("bot: edit message: %v", err)
		}
	}
}

// authorizeModerator проверяет право на модерацию и возвращает ID модератора
// (для записи в moderated_by). Допускаются:
//   - пользователь-админ, привязанный к Telegram (по telegram_id) — его ID пишется;
//   - любой зарегистрированный активный чат-получатель — модератор остаётся пустым.
func (b *TelegramBot) authorizeModerator(ctx context.Context, cb *telegram.CallbackQuery) (string, bool) {
	if cb.From != nil {
		tgID := strconv.FormatInt(cb.From.ID, 10)
		if user, err := b.users.GetByTelegramID(ctx, tgID); err == nil {
			if user.Role == model.RoleAdmin {
				return user.ID, true
			}
		}
	}

	if cb.Message != nil {
		chatID := strconv.FormatInt(cb.Message.Chat.ID, 10)
		if recipients, err := b.recipients.ListActive(ctx); err == nil {
			for _, r := range recipients {
				if r.TelegramChatID != nil && *r.TelegramChatID == chatID {
					return "", true
				}
			}
		}
	}
	return "", false
}

// reply отправляет текстовый ответ в чат, логируя ошибку доставки.
func (b *TelegramBot) reply(ctx context.Context, chatID, text string) {
	if err := b.tg.SendMessage(ctx, chatID, text); err != nil {
		log.Printf("bot: reply to %s: %v", chatID, err)
	}
}
