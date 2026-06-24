package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ErrNoToken — бот-токен не задан в конфигурации.
var ErrNoToken = errors.New("telegram bot token is not configured")

// Client — клиент Telegram Bot API: отправка/редактирование сообщений,
// ответы на callback-кнопки и регистрация вебхука.
type Client struct {
	token string
	http  *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		token: token,
		http:  &http.Client{Timeout: 10 * time.Second},
	}
}

// InlineKeyboardButton — кнопка под сообщением; нажатие шлёт callback_data боту.
type InlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
}

// InlineKeyboardMarkup — клавиатура из рядов кнопок (reply_markup).
type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

// SendMessage отправляет текстовое сообщение в указанный чат.
func (c *Client) SendMessage(ctx context.Context, chatID, text string) error {
	return c.SendMessageWithMarkup(ctx, chatID, text, nil)
}

// SendMessageWithMarkup отправляет сообщение с опциональной inline-клавиатурой.
func (c *Client) SendMessageWithMarkup(ctx context.Context, chatID, text string, markup *InlineKeyboardMarkup) error {
	payload := map[string]any{"chat_id": chatID, "text": text}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	return c.call(ctx, "sendMessage", payload)
}

// EditMessageText заменяет текст ранее отправленного сообщения и убирает
// (или заменяет) его клавиатуру — используется после модерации из чата.
func (c *Client) EditMessageText(ctx context.Context, chatID string, messageID int64, text string, markup *InlineKeyboardMarkup) error {
	payload := map[string]any{"chat_id": chatID, "message_id": messageID, "text": text}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	return c.call(ctx, "editMessageText", payload)
}

// AnswerCallbackQuery подтверждает нажатие кнопки (всплывающая подсказка).
// Telegram требует ответить на каждый callback_query, иначе у кнопки крутится
// индикатор загрузки.
func (c *Client) AnswerCallbackQuery(ctx context.Context, callbackID, text string) error {
	return c.call(ctx, "answerCallbackQuery", map[string]any{
		"callback_query_id": callbackID,
		"text":              text,
	})
}

// SetWebhook регистрирует URL вебхука и секрет. secret будет приходить в
// заголовке X-Telegram-Bot-Api-Secret-Token при каждом апдейте.
func (c *Client) SetWebhook(ctx context.Context, url, secret string) error {
	return c.call(ctx, "setWebhook", map[string]any{
		"url":          url,
		"secret_token": secret,
		// Принимаем только нужные типы апдейтов: команды и нажатия кнопок.
		"allowed_updates": []string{"message", "callback_query"},
	})
}

// call выполняет POST-запрос к методу Bot API и проверяет поле ok в ответе.
func (c *Client) call(ctx context.Context, method string, payload any) error {
	if c.token == "" {
		return ErrNoToken
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/%s", c.token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("telegram %s: %w", method, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram %s status %d: %s", method, resp.StatusCode, string(msg))
	}
	return nil
}