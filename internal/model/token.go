package model

import "time"

// EmailVerification — токен подтверждения почты (таблица email_verifications).
type EmailVerification struct {
	ID        string
	UserID    string
	Token     string
	ExpiresAt time.Time
	Used      bool
}

// RefreshToken — выданный refresh-токен (таблица refresh_tokens).
// В БД хранится только хеш (TokenHash); сам токен у клиента.
type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	Revoked   bool
	CreatedAt time.Time
}
