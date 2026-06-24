package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// GenerateOpaqueToken возвращает криптостойкий случайный токен (hex, 64 символа).
// Используется для refresh-токенов и токенов подтверждения почты.
func GenerateOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashToken возвращает SHA-256-хеш токена в hex. В БД храним только хеш,
// чтобы утечка таблицы не раскрывала действующие токены.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
