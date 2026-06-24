package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
)

const googleUserInfoURL = "https://www.googleapis.com/oauth2/v2/userinfo"

// googleUserInfo — нужные поля ответа Google userinfo.
type googleUserInfo struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

// oauthConfig собирает конфигурацию Google OAuth из настроек приложения.
func (s *AuthService) oauthConfig() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     s.cfg.Google.ClientID,
		ClientSecret: s.cfg.Google.ClientSecret,
		RedirectURL:  s.cfg.Google.RedirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}
}

// GoogleAuthURL возвращает URL для редиректа пользователя на согласие Google.
// state защищает от CSRF и проверяется в колбэке.
func (s *AuthService) GoogleAuthURL(state string) string {
	return s.oauthConfig().AuthCodeURL(state, oauth2.AccessTypeOffline)
}

// GoogleCallback обменивает code на токен, получает профиль и
// находит/создаёт пользователя, после чего выдаёт токены.
func (s *AuthService) GoogleCallback(ctx context.Context, code string) (AuthResult, error) {
	conf := s.oauthConfig()

	tok, err := conf.Exchange(ctx, code)
	if err != nil {
		return AuthResult{}, fmt.Errorf("%w: exchange: %v", ErrOAuthFailed, err)
	}

	resp, err := conf.Client(ctx, tok).Get(googleUserInfoURL)
	if err != nil {
		return AuthResult{}, fmt.Errorf("%w: userinfo: %v", ErrOAuthFailed, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return AuthResult{}, fmt.Errorf("%w: read userinfo: %v", ErrOAuthFailed, err)
	}

	var info googleUserInfo
	if err := json.Unmarshal(body, &info); err != nil || info.ID == "" {
		return AuthResult{}, fmt.Errorf("%w: parse userinfo", ErrOAuthFailed)
	}

	user, err := s.findOrCreateGoogleUser(ctx, info)
	if err != nil {
		return AuthResult{}, err
	}
	return s.authResult(ctx, user)
}

// findOrCreateGoogleUser ищет пользователя по google_id, затем по email
// (привязка к существующему аккаунту), иначе создаёт нового.
func (s *AuthService) findOrCreateGoogleUser(ctx context.Context, info googleUserInfo) (model.User, error) {
	user, err := s.users.GetByGoogleID(ctx, info.ID)
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return model.User{}, err
	}

	if info.Email != "" {
		user, err = s.users.GetByEmail(ctx, info.Email)
		if err == nil {
			return user, nil
		}
		if !errors.Is(err, repository.ErrNotFound) {
			return model.User{}, err
		}
	}

	newUser := &model.User{
		Email:         optString(info.Email),
		Name:          info.Name,
		Role:          model.RoleUser,
		AuthProvider:  model.ProviderGoogle,
		EmailVerified: true, // Google уже подтвердил почту
		GoogleID:      &info.ID,
		AvatarURL:     optString(info.Picture),
	}
	if err := s.users.Create(ctx, newUser); err != nil {
		return model.User{}, err
	}
	return *newUser, nil
}

// optString возвращает nil для пустой строки (для nullable-колонок).
func optString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
