package model

import "time"

// NotificationRecipient — получатель уведомлений администратора.
// Каналы опциональны по отдельности, но хотя бы один обязателен (CHECK в БД).
type NotificationRecipient struct {
	ID             string    `json:"id"`
	Label          string    `json:"label"`
	TelegramChatID *string   `json:"telegram_chat_id"`
	Email          *string   `json:"email"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
}
