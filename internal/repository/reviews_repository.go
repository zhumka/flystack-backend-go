package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"flystack-backend-go/internal/model"
)

// ReviewsRepository — доступ к таблице reviews.
type ReviewsRepository struct {
	db *pgxpool.Pool
}

func NewReviewsRepository(db *pgxpool.Pool) *ReviewsRepository {
	return &ReviewsRepository{db: db}
}

// Create вставляет отзыв и заполняет ID/CreatedAt.
func (r *ReviewsRepository) Create(ctx context.Context, rev *model.Review) error {
	err := r.db.QueryRow(ctx,
		`INSERT INTO reviews (user_id, work_id, author_name, role_text, rating, text, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		rev.UserID, rev.WorkID, rev.AuthorName, rev.RoleText, rev.Rating, rev.Text, rev.Status,
	).Scan(&rev.ID, &rev.CreatedAt)
	if err != nil {
		return fmt.Errorf("create review: %w", err)
	}
	return nil
}

// listItemSelect — общий SELECT для ленты и кабинета (отзыв + работа).
// Заголовок работы локализован (jsonb): резолвим под $1 с откатом на ru.
const listItemSelect = `
	SELECT r.id, r.author_name, r.role_text, r.rating, r.text, r.status, r.created_at,
	       w.id, w.slug, COALESCE(w.title->>$1, w.title->>'ru', ''), w.category
	FROM reviews r
	JOIN works w ON w.id = r.work_id`

// ListApproved возвращает опубликованные отзывы, опц. отфильтрованные
// по категории работы (пустая строка — все категории), в локали locale.
func (r *ReviewsRepository) ListApproved(ctx context.Context, category, locale string) ([]model.ReviewListItem, error) {
	query := listItemSelect + `
		WHERE r.status = 'approved' AND ($2 = '' OR w.category = $2)
		ORDER BY r.created_at DESC`
	return r.queryItems(ctx, query, locale, category)
}

// ListByUser возвращает все отзывы пользователя (любой статус) для кабинета.
func (r *ReviewsRepository) ListByUser(ctx context.Context, userID, locale string) ([]model.ReviewListItem, error) {
	query := listItemSelect + `
		WHERE r.user_id = $2
		ORDER BY r.created_at DESC`
	return r.queryItems(ctx, query, locale, userID)
}

// ListByStatus возвращает отзывы для модерации. Пустой статус — все статусы.
func (r *ReviewsRepository) ListByStatus(ctx context.Context, status, locale string) ([]model.ReviewListItem, error) {
	query := listItemSelect + `
		WHERE ($2 = '' OR r.status = $2)
		ORDER BY r.created_at DESC`
	return r.queryItems(ctx, query, locale, status)
}

// Moderate меняет статус отзыва и фиксирует модератора и время.
// Пустой moderatorID сохраняется как NULL (модерация из Telegram-чата,
// не привязанного к пользователю).
func (r *ReviewsRepository) Moderate(ctx context.Context, id, status, moderatorID string) error {
	var modBy *string
	if moderatorID != "" {
		modBy = &moderatorID
	}
	tag, err := r.db.Exec(ctx,
		`UPDATE reviews SET status = $2, moderated_at = now(), moderated_by = $3 WHERE id = $1`,
		id, status, modBy)
	if err != nil {
		return fmt.Errorf("moderate review: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ReviewsRepository) queryItems(ctx context.Context, query string, args ...any) ([]model.ReviewListItem, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query reviews: %w", err)
	}
	defer rows.Close()

	items := make([]model.ReviewListItem, 0)
	for rows.Next() {
		var it model.ReviewListItem
		if err := rows.Scan(
			&it.ID, &it.AuthorName, &it.RoleText, &it.Rating, &it.Text, &it.Status, &it.CreatedAt,
			&it.Work.ID, &it.Work.Slug, &it.Work.Title, &it.Work.Category,
		); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reviews: %w", err)
	}
	return items, nil
}
