package controller

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"flystack-backend-go/internal/middleware"
	"flystack-backend-go/internal/service"
)

// AuthController обслуживает маршруты авторизации (§9 ТЗ).
type AuthController struct {
	auth        *service.AuthService
	frontendURL string // для редиректа на фронтенд после OAuth
}

func NewAuthController(auth *service.AuthService, frontendURL string) *AuthController {
	return &AuthController{auth: auth, frontendURL: frontendURL}
}

type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type tokenRequest struct {
	Token string `json:"token" binding:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Register — POST /api/auth/register.
func (ctrl *AuthController) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := ctrl.auth.Register(c.Request.Context(), req.Email, req.Password, req.Name)
	if errors.Is(err, service.ErrEmailTaken) {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "registration failed"})
		return
	}

	c.JSON(http.StatusCreated, res)
}

// Login — POST /api/auth/login.
func (ctrl *AuthController) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := ctrl.auth.Login(c.Request.Context(), req.Email, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	if errors.Is(err, service.ErrUserBlocked) {
		c.JSON(http.StatusForbidden, gin.H{"error": "account is blocked"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// VerifyEmail — POST /api/auth/verify-email.
func (ctrl *AuthController) VerifyEmail(c *gin.Context) {
	var req tokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := ctrl.auth.VerifyEmail(c.Request.Context(), req.Token)
	if errors.Is(err, service.ErrInvalidToken) || errors.Is(err, service.ErrTokenExpired) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired token"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "verification failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "verified"})
}

// ResendVerification — POST /api/auth/resend-verification (требует AuthRequired).
// Отправляет новое письмо подтверждения текущему пользователю.
func (ctrl *AuthController) ResendVerification(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
		return
	}

	err := ctrl.auth.ResendVerification(c.Request.Context(), userID)
	if errors.Is(err, service.ErrAlreadyVerified) {
		c.JSON(http.StatusConflict, gin.H{"error": "email already verified"})
		return
	}
	if errors.Is(err, service.ErrNoEmail) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no email to verify"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to resend verification"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "sent"})
}

// Refresh — POST /api/auth/refresh (ротация refresh-токена).
func (ctrl *AuthController) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokens, err := ctrl.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if errors.Is(err, service.ErrInvalidToken) || errors.Is(err, service.ErrTokenExpired) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}
	if errors.Is(err, service.ErrUserBlocked) {
		c.JSON(http.StatusForbidden, gin.H{"error": "account is blocked"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "refresh failed"})
		return
	}

	c.JSON(http.StatusOK, tokens)
}

// Logout — POST /api/auth/logout (отзыв refresh-токена).
func (ctrl *AuthController) Logout(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.auth.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "logout failed"})
		return
	}

	c.Status(http.StatusNoContent)
}

// Me — GET /api/auth/me (требует AuthRequired).
func (ctrl *AuthController) Me(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
		return
	}

	user, err := ctrl.auth.Me(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load user"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// GoogleLogin — GET /api/auth/google: редирект на согласие Google.
// state кладём в cookie и проверяем в колбэке (защита от CSRF).
func (ctrl *AuthController) GoogleLogin(c *gin.Context) {
	state := randomState()
	c.SetCookie("oauth_state", state, 600, "/", "", false, true)
	c.Redirect(http.StatusTemporaryRedirect, ctrl.auth.GoogleAuthURL(state))
}

// GoogleCallback — GET /api/auth/google/callback.
// После успеха редиректит на фронтенд с токенами во фрагменте URL.
func (ctrl *AuthController) GoogleCallback(c *gin.Context) {
	state := c.Query("state")
	cookieState, err := c.Cookie("oauth_state")
	if err != nil || state == "" || state != cookieState {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid oauth state"})
		return
	}

	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing code"})
		return
	}

	res, err := ctrl.auth.GoogleCallback(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "google authentication failed"})
		return
	}

	redirect := ctrl.frontendURL + "/auth/callback#access_token=" +
		res.Tokens.AccessToken + "&refresh_token=" + res.Tokens.RefreshToken
	c.Redirect(http.StatusTemporaryRedirect, redirect)
}

// TelegramAuth — POST /api/auth/telegram: данные Telegram Login Widget.
func (ctrl *AuthController) TelegramAuth(c *gin.Context) {
	var data map[string]string
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := ctrl.auth.TelegramAuth(c.Request.Context(), data)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "telegram authentication failed"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// randomState генерирует случайный state для OAuth.
func randomState() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
