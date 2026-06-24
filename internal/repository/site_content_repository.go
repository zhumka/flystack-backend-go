package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"flystack-backend-go/internal/model"
)

// SiteContentRepository — доступ к таблице site_content.
type SiteContentRepository struct {
	db *pgxpool.Pool
}

func NewSiteContentRepository(db *pgxpool.Pool) *SiteContentRepository {
	return &SiteContentRepository{db: db}
}

// GetByLocale возвращает весь контент для указанной локали.
func (r *SiteContentRepository) GetByLocale(ctx context.Context, locale string) ([]model.SiteContent, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, key, locale, value, updated_at, updated_by
		 FROM site_content WHERE locale = $1 ORDER BY key`, locale)
	if err != nil {
		return nil, fmt.Errorf("get content: %w", err)
	}
	defer rows.Close()

	items := make([]model.SiteContent, 0)
	for rows.Next() {
		var c model.SiteContent
		if err := rows.Scan(&c.ID, &c.Key, &c.Locale, &c.Value, &c.UpdatedAt, &c.UpdatedBy); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate content: %w", err)
	}
	return items, nil
}

// Upsert создаёт или обновляет запись контента по паре (key, locale).
func (r *SiteContentRepository) Upsert(ctx context.Context, key, locale string, value json.RawMessage, updatedBy string) (model.SiteContent, error) {
	var c model.SiteContent
	err := r.db.QueryRow(ctx,
		`INSERT INTO site_content (key, locale, value, updated_by)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (key, locale)
		 DO UPDATE SET value = EXCLUDED.value, updated_at = now(), updated_by = EXCLUDED.updated_by
		 RETURNING id, key, locale, value, updated_at, updated_by`,
		key, locale, value, updatedBy,
	).Scan(&c.ID, &c.Key, &c.Locale, &c.Value, &c.UpdatedAt, &c.UpdatedBy)
	if err != nil {
		return model.SiteContent{}, fmt.Errorf("upsert content: %w", err)
	}
	return c, nil
}
