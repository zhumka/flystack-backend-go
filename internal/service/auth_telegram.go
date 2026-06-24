package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
)

// telegramAuthMaxAge — максимальный возраст данных Login Widget.
const telegramAuthMaxAge = 24 * time.Hour

// TelegramAuth проверяет подпись данных Telegram Login Widget и
// находит/создаёт пользователя. data — все поля, присланные виджетом.
func (s *AuthService) TelegramAuth(ctx context.Context, data map[string]string) (AuthResult, error) {
	if s.cfg.Telegram.BotToken == "" {
		return AuthResult{}, ErrOAuthFailed
	}
	if !s.verifyTelegramHash(data) {
		return AuthResult{}, ErrOAuthFailed
	}

	// Защита от переигрывания старых данных.
	if ts, err := strconv.ParseInt(data["auth_date"], 10, 64); err != nil ||
		time.Since(time.Unix(ts, 0)) > telegramAuthMaxAge {
		return AuthResult{}, ErrOAuthFailed
	}

	tgID := data["id"]
	if tgID == "" {
		return AuthResult{}, ErrOAuthFailed
	}

	user, err := s.findOrCreateTelegramUser(ctx, data)
	if err != nil {
		return AuthResult{}, err
	}
	return s.authResult(ctx, user)
}

// verifyTelegramHash проверяет HMAC-SHA256 подпись по алгоритму Telegram:
// secret = SHA256(bot_token); data_check_string — отсортированные "key=value"
// (без hash), соединённые "\n".
func (s *AuthService) verifyTelegramHash(data map[string]string) bool {
	hash := data["hash"]
	if hash == "" {
		return false
	}

	pairs := make([]string, 0, len(data))
	for k, v := range data {
		if k == "hash" {
			continue
		}
		pairs = append(pairs, k+"="+v)
	}
	sort.Strings(pairs)
	checkString := strings.Join(pairs, "\n")

	secret := sha256.Sum256([]byte(s.cfg.Telegram.BotToken))
	mac := hmac.New(sha256.New, secret[:])
	mac.Write([]byte(checkString))
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(hash))
}

// findOrCreateTelegramUser ищет пользователя по telegram_id, иначе создаёт.
func (s *AuthService) findOrCreateTelegramUser(ctx context.Context, data map[string]string) (model.User, error) {
	tgID := data["id"]

	user, err := s.users.GetByTelegramID(ctx, tgID)
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return model.User{}, err
	}

	name := strings.TrimSpace(data["first_name"] + " " + data["last_name"])
	if name == "" {
		name = data["username"]
	}

	newUser := &model.User{
		Name:          name,
		Role:          model.RoleUser,
		AuthProvider:  model.ProviderTelegram,
		EmailVerified: false, // у Telegram-аккаунта почты нет
		TelegramID:    &tgID,
		AvatarURL:     optString(data["photo_url"]),
	}
	if err := s.users.Create(ctx, newUser); err != nil {
		return model.User{}, err
	}
	return *newUser, nil
}
