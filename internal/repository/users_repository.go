package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"flystack-backend-go/internal/model"
)

// UsersRepository отвечает за доступ к таблице users.
type UsersRepository struct {
	db *pgxpool.Pool
}

func NewUsersRepository(db *pgxpool.Pool) *UsersRepository {
	return &UsersRepository{db: db}
}

const userColumns = `
	id, email, password_hash, name, role, email_verified,
	auth_provider, google_id, telegram_id, avatar_url, is_active, created_at`

// Create вставляет нового пользователя и заполняет ID/CreatedAt из БД.
func (r *UsersRepository) Create(ctx context.Context, u *model.User) error {
	query := `
		INSERT INTO users
			(email, password_hash, name, role, email_verified,
			 auth_provider, google_id, telegram_id, avatar_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at`

	err := r.db.QueryRow(ctx, query,
		u.Email, u.PasswordHash, u.Name, u.Role, u.EmailVerified,
		u.AuthProvider, u.GoogleID, u.TelegramID, u.AvatarURL,
	).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *UsersRepository) GetByID(ctx context.Context, id string) (model.User, error) {
	return r.getBy(ctx, "id", id)
}

func (r *UsersRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	return r.getBy(ctx, "email", email)
}

func (r *UsersRepository) GetByGoogleID(ctx context.Context, googleID string) (model.User, error) {
	return r.getBy(ctx, "google_id", googleID)
}

func (r *UsersRepository) GetByTelegramID(ctx context.Context, telegramID string) (model.User, error) {
	return r.getBy(ctx, "telegram_id", telegramID)
}

// getBy выбирает пользователя по одному из уникальных столбцов.
// column не приходит от пользователя — только из методов выше, поэтому
// интерполяция в запрос безопасна (значение всегда через плейсхолдер).
func (r *UsersRepository) getBy(ctx context.Context, column, value string) (model.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE ` + column + ` = $1`

	u, err := scanUser(r.db.QueryRow(ctx, query, value))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("get user by %s: %w", column, err)
	}
	return u, nil
}

// List возвращает всех пользователей (для админки), новые сверху.
func (r *UsersRepository) List(ctx context.Context) ([]model.User, error) {
	rows, err := r.db.Query(ctx, `SELECT `+userColumns+` FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

// UpdateAdmin изменяет роль и флаг активности пользователя (админка).
func (r *UsersRepository) UpdateAdmin(ctx context.Context, id, role string, isActive bool) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE users SET role = $2, is_active = $3 WHERE id = $1`, id, role, isActive)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetEmailVerified помечает почту пользователя подтверждённой.
func (r *UsersRepository) SetEmailVerified(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET email_verified = TRUE WHERE id = $1`, userID)
	if err != nil {
		return fmt.Errorf("set email verified: %w", err)
	}
	return nil
}

func scanUser(row rowScanner) (model.User, error) {
	var u model.User
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.EmailVerified,
		&u.AuthProvider, &u.GoogleID, &u.TelegramID, &u.AvatarURL, &u.IsActive, &u.CreatedAt,
	)
	if err != nil {
		return model.User{}, err
	}
	return u, nil
}
