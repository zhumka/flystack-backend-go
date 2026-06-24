package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"testing"

	"flystack-backend-go/internal/config"
)

// computeTelegramHash повторяет алгоритм Telegram, чтобы собрать валидную подпись.
func computeTelegramHash(token string, data map[string]string) string {
	pairs := make([]string, 0, len(data))
	for k, v := range data {
		if k == "hash" {
			continue
		}
		pairs = append(pairs, k+"="+v)
	}
	sort.Strings(pairs)

	secret := sha256.Sum256([]byte(token))
	mac := hmac.New(sha256.New, secret[:])
	mac.Write([]byte(strings.Join(pairs, "\n")))
	return hex.EncodeToString(mac.Sum(nil))
}

func newTelegramService(token string) *AuthService {
	return &AuthService{cfg: &config.Config{
		Telegram: config.TelegramConfig{BotToken: token},
	}}
}

func TestVerifyTelegramHashValid(t *testing.T) {
	const token = "123456:ABCDEF"
	s := newTelegramService(token)

	data := map[string]string{"id": "42", "first_name": "Ann", "auth_date": "1700000000"}
	data["hash"] = computeTelegramHash(token, data)

	if !s.verifyTelegramHash(data) {
		t.Error("valid signature must verify")
	}
}

func TestVerifyTelegramHashTampered(t *testing.T) {
	const token = "123456:ABCDEF"
	s := newTelegramService(token)

	data := map[string]string{"id": "42", "auth_date": "1700000000"}
	data["hash"] = computeTelegramHash(token, data)
	data["id"] = "999" // подменили данные после подписи

	if s.verifyTelegramHash(data) {
		t.Error("tampered data must not verify")
	}
}

func TestVerifyTelegramHashMissing(t *testing.T) {
	s := newTelegramService("123456:ABCDEF")
	if s.verifyTelegramHash(map[string]string{"id": "42"}) {
		t.Error("missing hash must not verify")
	}
}
