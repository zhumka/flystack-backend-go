package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"flystack-backend-go/internal/model"
)

// NotificationRecipientRepository — доступ к таблице notification_recipients.
type NotificationRecipientRepository struct {
	db *pgxpool.Pool
}

func NewNotificationRecipientRepository(db *pgxpool.Pool) *NotificationRecipientRepository {
	return &NotificationRecipientRepository{db: db}
}

const recipientColumns = `id, label, telegram_chat_id, email, active, created_at`

// Create вставляет получателя и заполняет ID/CreatedAt.
func (r *NotificationRecipientRepository) Create(ctx context.Context, rec *model.NotificationRecipient) error {
	err := r.db.QueryRow(ctx,
		`INSERT INTO notification_recipients (label, telegram_chat_id, email, active)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at`,
		rec.Label, rec.TelegramChatID, rec.Email, rec.Active,
	).Scan(&rec.ID, &rec.CreatedAt)
	if err != nil {
		return fmt.Errorf("create recipient: %w", err)
	}
	return nil
}

// ListAll возвращает всех получателей (для админки).
func (r *NotificationRecipientRepository) ListAll(ctx context.Context) ([]model.NotificationRecipient, error) {
	return r.list(ctx, `SELECT `+recipientColumns+` FROM notification_recipients ORDER BY created_at DESC`)
}

// ListActive возвращает только активных получателей (для рассылки).
func (r *NotificationRecipientRepository) ListActive(ctx context.Context) ([]model.NotificationRecipient, error) {
	return r.list(ctx, `SELECT `+recipientColumns+` FROM notification_recipients WHERE active = TRUE`)
}

func (r *NotificationRecipientRepository) list(ctx context.Context, query string) ([]model.NotificationRecipient, error) {
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query recipients: %w", err)
	}
	defer rows.Close()

	recipients := make([]model.NotificationRecipient, 0)
	for rows.Next() {
		var rec model.NotificationRecipient
		if err := rows.Scan(&rec.ID, &rec.Label, &rec.TelegramChatID, &rec.Email, &rec.Active, &rec.CreatedAt); err != nil {
			return nil, err
		}
		recipients = append(recipients, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recipients: %w", err)
	}
	return recipients, nil
}

// Update полностью обновляет поля получателя по id.
func (r *NotificationRecipientRepository) Update(ctx context.Context, rec *model.NotificationRecipient) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE notification_recipients
		 SET label = $2, telegram_chat_id = $3, email = $4, active = $5
		 WHERE id = $1`,
		rec.ID, rec.Label, rec.TelegramChatID, rec.Email, rec.Active)
	if err != nil {
		return fmt.Errorf("update recipient: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetByID возвращает получателя по id (ErrNotFound, если нет).
func (r *NotificationRecipientRepository) GetByID(ctx context.Context, id string) (model.NotificationRecipient, error) {
	var rec model.NotificationRecipient
	err := r.db.QueryRow(ctx,
		`SELECT `+recipientColumns+` FROM notification_recipients WHERE id = $1`, id,
	).Scan(&rec.ID, &rec.Label, &rec.TelegramChatID, &rec.Email, &rec.Active, &rec.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.NotificationRecipient{}, ErrNotFound
	}
	if err != nil {
		return model.NotificationRecipient{}, fmt.Errorf("get recipient: %w", err)
	}
	return rec, nil
}

// Delete удаляет получателя по id.
func (r *NotificationRecipientRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM notification_recipients WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete recipient: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
