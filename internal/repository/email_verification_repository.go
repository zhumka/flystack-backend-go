package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"flystack-backend-go/internal/model"
)

// EmailVerificationRepository — доступ к таблице email_verifications.
type EmailVerificationRepository struct {
	db *pgxpool.Pool
}

func NewEmailVerificationRepository(db *pgxpool.Pool) *EmailVerificationRepository {
	return &EmailVerificationRepository{db: db}
}

// Create сохраняет токен подтверждения почты.
func (r *EmailVerificationRepository) Create(ctx context.Context, userID, token string, expiresAt time.Time) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO email_verifications (user_id, token, expires_at)
		 VALUES ($1, $2, $3)`,
		userID, token, expiresAt)
	if err != nil {
		return fmt.Errorf("create email verification: %w", err)
	}
	return nil
}

// InvalidateForUser гасит все ещё не использованные токены пользователя.
// Вызывается перед выдачей нового, чтобы у пользователя был ровно один
// действующий токен подтверждения. Возвращает число погашенных записей.
func (r *EmailVerificationRepository) InvalidateForUser(ctx context.Context, userID string) (int64, error) {
	tag, err := r.db.Exec(ctx,
		`UPDATE email_verifications SET used = TRUE
		 WHERE user_id = $1 AND used = FALSE`, userID)
	if err != nil {
		return 0, fmt.Errorf("invalidate email verifications: %w", err)
	}
	return tag.RowsAffected(), nil
}

// GetByToken возвращает запись подтверждения по токену (ErrNotFound, если нет).
func (r *EmailVerificationRepository) GetByToken(ctx context.Context, token string) (model.EmailVerification, error) {
	var v model.EmailVerification
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, token, expires_at, used
		 FROM email_verifications WHERE token = $1`, token,
	).Scan(&v.ID, &v.UserID, &v.Token, &v.ExpiresAt, &v.Used)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.EmailVerification{}, ErrNotFound
	}
	if err != nil {
		return model.EmailVerification{}, fmt.Errorf("get email verification: %w", err)
	}
	return v, nil
}

// MarkUsed помечает токен использованным, чтобы по нему нельзя было пройти повторно.
func (r *EmailVerificationRepository) MarkUsed(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE email_verifications SET used = TRUE WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("mark verification used: %w", err)
	}
	return nil
}
