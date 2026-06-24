package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"flystack-backend-go/internal/model"
)

// ErrNotFound возвращается, когда запись не найдена в БД.
var ErrNotFound = errors.New("not found")

// ErrConflict — нарушение уникальности (например, дублирующийся slug).
var ErrConflict = errors.New("conflict")

// isUniqueViolation сообщает, что ошибка — нарушение уникального индекса (код 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// WorksRepository отвечает за доступ к таблице works.
type WorksRepository struct {
	db *pgxpool.Pool
}

func NewWorksRepository(db *pgxpool.Pool) *WorksRepository {
	return &WorksRepository{db: db}
}

const worksColumns = `
	id, slug, title, subtitle, category, year, cover_url, tagline,
	challenge, solution, result, metrics, services, gallery,
	published, sort_order, created_at, updated_at`

// ListPublished возвращает опубликованные работы, опционально отфильтрованные
// по категории (пустая строка — все категории). Сортировка по sort_order.
func (r *WorksRepository) ListPublished(ctx context.Context, category string) ([]model.Work, error) {
	query := `SELECT ` + worksColumns + `
		FROM works
		WHERE published = TRUE
		  AND ($1 = '' OR category = $1)
		ORDER BY sort_order ASC, created_at DESC`

	rows, err := r.db.Query(ctx, query, category)
	if err != nil {
		return nil, fmt.Errorf("query works: %w", err)
	}
	defer rows.Close()

	works := make([]model.Work, 0)
	for rows.Next() {
		w, err := scanWork(rows)
		if err != nil {
			return nil, err
		}
		works = append(works, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate works: %w", err)
	}

	return works, nil
}

// GetPublishedBySlug возвращает одну опубликованную работу по slug.
// Если работы нет (или она не опубликована) — ErrNotFound.
func (r *WorksRepository) GetPublishedBySlug(ctx context.Context, slug string) (model.Work, error) {
	query := `SELECT ` + worksColumns + `
		FROM works
		WHERE slug = $1 AND published = TRUE`

	w, err := scanWork(r.db.QueryRow(ctx, query, slug))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Work{}, ErrNotFound
	}
	if err != nil {
		return model.Work{}, fmt.Errorf("get work by slug: %w", err)
	}

	return w, nil
}

// Exists сообщает, существует ли работа с таким id (для валидации отзывов).
func (r *WorksRepository) Exists(ctx context.Context, id string) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM works WHERE id = $1)`, id,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("check work exists: %w", err)
	}
	return exists, nil
}

// ListAll возвращает все работы (для админки), независимо от статуса.
func (r *WorksRepository) ListAll(ctx context.Context) ([]model.Work, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+worksColumns+` FROM works ORDER BY sort_order ASC, created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list works: %w", err)
	}
	defer rows.Close()

	works := make([]model.Work, 0)
	for rows.Next() {
		w, err := scanWork(rows)
		if err != nil {
			return nil, err
		}
		works = append(works, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate works: %w", err)
	}
	return works, nil
}

// GetByID возвращает работу по id (любой статус). ErrNotFound, если нет.
func (r *WorksRepository) GetByID(ctx context.Context, id string) (model.Work, error) {
	w, err := scanWork(r.db.QueryRow(ctx, `SELECT `+worksColumns+` FROM works WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Work{}, ErrNotFound
	}
	if err != nil {
		return model.Work{}, fmt.Errorf("get work by id: %w", err)
	}
	return w, nil
}

// Create вставляет работу и заполняет ID/CreatedAt/UpdatedAt.
// Дублирующийся slug → ErrConflict.
func (r *WorksRepository) Create(ctx context.Context, w *model.Work) error {
	err := r.db.QueryRow(ctx,
		`INSERT INTO works
			(slug, title, subtitle, category, year, cover_url, tagline,
			 challenge, solution, result, metrics, services, gallery, published, sort_order)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		 RETURNING id, created_at, updated_at`,
		w.Slug, w.Title, w.Subtitle, w.Category, w.Year, w.CoverURL, w.Tagline,
		w.Challenge, w.Solution, w.Result, w.Metrics, w.Services, w.Gallery, w.Published, w.SortOrder,
	).Scan(&w.ID, &w.CreatedAt, &w.UpdatedAt)
	if isUniqueViolation(err) {
		return ErrConflict
	}
	if err != nil {
		return fmt.Errorf("create work: %w", err)
	}
	return nil
}

// Update полностью обновляет работу по id и возвращает свежий updated_at.
func (r *WorksRepository) Update(ctx context.Context, w *model.Work) error {
	err := r.db.QueryRow(ctx,
		`UPDATE works SET
			slug=$2, title=$3, subtitle=$4, category=$5, year=$6, cover_url=$7, tagline=$8,
			challenge=$9, solution=$10, result=$11, metrics=$12, services=$13, gallery=$14,
			published=$15, sort_order=$16, updated_at=now()
		 WHERE id=$1
		 RETURNING updated_at`,
		w.ID, w.Slug, w.Title, w.Subtitle, w.Category, w.Year, w.CoverURL, w.Tagline,
		w.Challenge, w.Solution, w.Result, w.Metrics, w.Services, w.Gallery, w.Published, w.SortOrder,
	).Scan(&w.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if isUniqueViolation(err) {
		return ErrConflict
	}
	if err != nil {
		return fmt.Errorf("update work: %w", err)
	}
	return nil
}

// Delete удаляет работу по id.
func (r *WorksRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM works WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete work: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// rowScanner объединяет pgx.Row и pgx.Rows — у обоих есть Scan.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanWork(row rowScanner) (model.Work, error) {
	var w model.Work
	err := row.Scan(
		&w.ID, &w.Slug, &w.Title, &w.Subtitle, &w.Category, &w.Year,
		&w.CoverURL, &w.Tagline, &w.Challenge, &w.Solution, &w.Result,
		&w.Metrics, &w.Services, &w.Gallery, &w.Published, &w.SortOrder,
		&w.CreatedAt, &w.UpdatedAt,
	)
	if err != nil {
		return model.Work{}, err
	}
	return w, nil
}
