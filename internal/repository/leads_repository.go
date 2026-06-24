package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"flystack-backend-go/internal/model"
)

const leadColumns = `id, name, contact, service, budget, message, status, created_at`

// LeadsRepository — доступ к таблице leads.
type LeadsRepository struct {
	db *pgxpool.Pool
}

func NewLeadsRepository(db *pgxpool.Pool) *LeadsRepository {
	return &LeadsRepository{db: db}
}

// Create вставляет заявку и заполняет ID/CreatedAt из БД.
func (r *LeadsRepository) Create(ctx context.Context, lead *model.Lead) error {
	err := r.db.QueryRow(ctx,
		`INSERT INTO leads (name, contact, service, budget, message, status)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at`,
		lead.Name, lead.Contact, lead.Service, lead.Budget, lead.Message, lead.Status,
	).Scan(&lead.ID, &lead.CreatedAt)
	if err != nil {
		return fmt.Errorf("create lead: %w", err)
	}
	return nil
}

// List возвращает заявки (фильтр по статусу, пустой — все), новые сверху.
func (r *LeadsRepository) List(ctx context.Context, status string) ([]model.Lead, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+leadColumns+` FROM leads
		 WHERE ($1 = '' OR status = $1)
		 ORDER BY created_at DESC`, status)
	if err != nil {
		return nil, fmt.Errorf("list leads: %w", err)
	}
	defer rows.Close()

	leads := make([]model.Lead, 0)
	for rows.Next() {
		var l model.Lead
		if err := rows.Scan(&l.ID, &l.Name, &l.Contact, &l.Service, &l.Budget, &l.Message, &l.Status, &l.CreatedAt); err != nil {
			return nil, err
		}
		leads = append(leads, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate leads: %w", err)
	}
	return leads, nil
}

// UpdateStatus меняет статус заявки.
func (r *LeadsRepository) UpdateStatus(ctx context.Context, id, status string) error {
	tag, err := r.db.Exec(ctx, `UPDATE leads SET status = $2 WHERE id = $1`, id, status)
	if err != nil {
		return fmt.Errorf("update lead status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
