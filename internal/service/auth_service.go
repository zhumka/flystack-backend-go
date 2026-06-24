package service

import (
	"context"
	"errors"
	"log"
	"time"

	"flystack-backend-go/internal/auth"
	"flystack-backend-go/internal/config"
	"flystack-backend-go/internal/mailer"
	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
)

// Доменные ошибки авторизации (контроллер мапит их в HTTP-статусы).
var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or unknown token")
	ErrTokenExpired       = errors.New("token expired")
	ErrOAuthFailed        = errors.New("oauth authentication failed")
	ErrUserBlocked        = errors.New("user is blocked")
	ErrAlreadyVerified    = errors.New("email already verified")
	ErrNoEmail            = errors.New("user has no email to verify")
)

// TokenPair — выданная пара токенов.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// AuthResult — результат успешной аутентификации.
type AuthResult struct {
	User   model.User `json:"user"`
	Tokens TokenPair  `json:"tokens"`
}

// AuthService — бизнес-логика аутентификации (email/пароль, Google, Telegram)
// и работы с токенами. Методы Google/Telegram — в соседних файлах пакета.
type AuthService struct {
	users    *repository.UsersRepository
	emailVer *repository.EmailVerificationRepository
	refresh  *repository.RefreshTokenRepository
	jwt      *auth.JWTManager
	mail     mailer.Mailer
	cfg      *config.Config
}

func NewAuthService(
	users *repository.UsersRepository,
	emailVer *repository.EmailVerificationRepository,
	refresh *repository.RefreshTokenRepository,
	jwt *auth.JWTManager,
	mail mailer.Mailer,
	cfg *config.Config,
) *AuthService {
	return &AuthService{users: users, emailVer: emailVer, refresh: refresh, jwt: jwt, mail: mail, cfg: cfg}
}

// Register создаёт аккаунт по email+паролю, шлёт письмо подтверждения
// и сразу выдаёт токены (до подтверждения почты отзывы будут недоступны).
func (s *AuthService) Register(ctx context.Context, email, password, name string) (AuthResult, error) {
	if _, err := s.users.GetByEmail(ctx, email); err == nil {
		return AuthResult{}, ErrEmailTaken
	} else if !errors.Is(err, repository.ErrNotFound) {
		return AuthResult{}, err
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return AuthResult{}, err
	}

	user := &model.User{
		Email:         &email,
		PasswordHash:  &hash,
		Name:          name,
		Role:          model.RoleUser,
		AuthProvider:  model.ProviderEmail,
		EmailVerified: false,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return AuthResult{}, err
	}

	s.sendVerificationEmail(ctx, user.ID, email)

	return s.authResult(ctx, *user)
}

// Login проверяет email и пароль и выдаёт токены.
func (s *AuthService) Login(ctx context.Context, email, password string) (AuthResult, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return AuthResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return AuthResult{}, err
	}

	// Аккаунты, заведённые через OAuth, пароля не имеют.
	if user.PasswordHash == nil || !auth.CheckPassword(*user.PasswordHash, password) {
		return AuthResult{}, ErrInvalidCredentials
	}
	if !user.IsActive {
		return AuthResult{}, ErrUserBlocked
	}

	return s.authResult(ctx, user)
}

// VerifyEmail подтверждает почту по токену из письма.
func (s *AuthService) VerifyEmail(ctx context.Context, token string) error {
	v, err := s.emailVer.GetByToken(ctx, token)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrInvalidToken
	}
	if err != nil {
		return err
	}
	if v.Used {
		return ErrInvalidToken
	}
	if time.Now().After(v.ExpiresAt) {
		return ErrTokenExpired
	}

	if err := s.users.SetEmailVerified(ctx, v.UserID); err != nil {
		return err
	}
	return s.emailVer.MarkUsed(ctx, v.ID)
}

// ResendVerification повторно отправляет письмо подтверждения текущему
// пользователю (для кнопки «Получить письмо повторно» в кабинете).
// Старая ссылка могла протухнуть — здесь создаётся свежий токен.
func (s *AuthService) ResendVerification(ctx context.Context, userID string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.EmailVerified {
		return ErrAlreadyVerified
	}
	if user.Email == nil {
		return ErrNoEmail
	}

	s.sendVerificationEmail(ctx, user.ID, *user.Email)
	return nil
}

// Refresh выполняет ротацию refresh-токена: старый отзывается, выдаётся новая пара.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	hash := auth.HashToken(refreshToken)

	rt, err := s.refresh.GetByHash(ctx, hash)
	if errors.Is(err, repository.ErrNotFound) {
		return TokenPair{}, ErrInvalidToken
	}
	if err != nil {
		return TokenPair{}, err
	}
	if rt.Revoked {
		return TokenPair{}, ErrInvalidToken
	}
	if time.Now().After(rt.ExpiresAt) {
		return TokenPair{}, ErrTokenExpired
	}

	user, err := s.users.GetByID(ctx, rt.UserID)
	if err != nil {
		return TokenPair{}, err
	}
	if !user.IsActive {
		return TokenPair{}, ErrUserBlocked
	}

	if err := s.refresh.Revoke(ctx, hash); err != nil {
		return TokenPair{}, err
	}
	return s.issueTokens(ctx, user)
}

// Logout отзывает переданный refresh-токен.
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.refresh.Revoke(ctx, auth.HashToken(refreshToken))
}

// Me возвращает пользователя по id (для GET /auth/me).
func (s *AuthService) Me(ctx context.Context, userID string) (model.User, error) {
	return s.users.GetByID(ctx, userID)
}

// --- внутренние помощники -------------------------------------------------

// issueTokens выпускает access (JWT) + refresh (opaque, хеш в БД).
func (s *AuthService) issueTokens(ctx context.Context, user model.User) (TokenPair, error) {
	access, err := s.jwt.GenerateAccess(user.ID, user.Role)
	if err != nil {
		return TokenPair{}, err
	}

	refreshToken, err := auth.GenerateOpaqueToken()
	if err != nil {
		return TokenPair{}, err
	}
	expiresAt := time.Now().Add(s.cfg.JWT.RefreshTTL)
	if err := s.refresh.Create(ctx, user.ID, auth.HashToken(refreshToken), expiresAt); err != nil {
		return TokenPair{}, err
	}

	return TokenPair{AccessToken: access, RefreshToken: refreshToken}, nil
}

// authResult собирает пользователя и пару токенов в один результат.
func (s *AuthService) authResult(ctx context.Context, user model.User) (AuthResult, error) {
	tokens, err := s.issueTokens(ctx, user)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{User: user, Tokens: tokens}, nil
}

// sendVerificationEmail создаёт токен и отправляет письмо. Best-effort:
// сбой почты не валит регистрацию — пользователь сможет запросить письмо позже.
func (s *AuthService) sendVerificationEmail(ctx context.Context, userID, email string) {
	// Гасим прежние неиспользованные токены: при повторной отправке должна
	// действовать только последняя ссылка.
	if _, err := s.emailVer.InvalidateForUser(ctx, userID); err != nil {
		log.Printf("auth: invalidate old verification tokens: %v", err)
	}

	token, err := auth.GenerateOpaqueToken()
	if err != nil {
		log.Printf("auth: generate verification token: %v", err)
		return
	}
	expiresAt := time.Now().Add(s.cfg.JWT.EmailVerifyTTL)
	if err := s.emailVer.Create(ctx, userID, token, expiresAt); err != nil {
		log.Printf("auth: store verification token: %v", err)
		return
	}

	verifyURL := s.cfg.App.FrontendURL + "/verify-email?token=" + token
	if err := s.mail.SendVerification(email, verifyURL); err != nil {
		log.Printf("auth: send verification email to %s: %v", email, err)
	}
}
