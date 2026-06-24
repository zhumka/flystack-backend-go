package model

import "time"

// Роли пользователей (§3 ТЗ).
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// Способы аутентификации (§8, поле auth_provider).
const (
	ProviderEmail    = "email"
	ProviderGoogle   = "google"
	ProviderTelegram = "telegram"
)

// User — пользователь системы (таблица users, §8).
// Email и часть полей nullable: при входе через Google/Telegram пароля нет,
// а email может отсутствовать. PasswordHash никогда не сериализуется в JSON.
type User struct {
	ID            string    `json:"id"`
	Email         *string   `json:"email"`
	PasswordHash  *string   `json:"-"`
	Name          string    `json:"name"`
	Role          string    `json:"role"`
	EmailVerified bool       `json:"email_verified"`
	AuthProvider  string    `json:"auth_provider"`
	GoogleID      *string   `json:"-"`
	TelegramID    *string   `json:"-"`
	AvatarURL     *string   `json:"avatar_url"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}
