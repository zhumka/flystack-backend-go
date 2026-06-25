package service

import (
	"context"
	"errors"
	"math"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
)

// Ошибки отзывов.
var (
	ErrEmailNotVerified = errors.New("email not verified")
	ErrWorkNotFound     = errors.New("work not found")
	ErrInvalidStatus    = errors.New("invalid review status")
)

// validModerationStatus разрешает целевые статусы модерации (§6.10):
// approved/rejected, а также pending — «снять с публикации».
var validModerationStatus = map[string]bool{
	model.ReviewStatusPending:  true,
	model.ReviewStatusApproved: true,
	model.ReviewStatusRejected: true,
}

// ReviewInput — данные формы «Оставить отзыв» (§6.7).
// author_name берётся из профиля, поэтому в форме его нет.
type ReviewInput struct {
	WorkID   string
	RoleText string
	Rating   int
	Text     string
}

// ReviewsSummary — сводка публичной ленты (§6.5).
type ReviewsSummary struct {
	Average float64 `json:"average"`
	Count   int     `json:"count"`
}

// PublicFeed — ответ публичной ленты отзывов.
type PublicFeed struct {
	Reviews []model.ReviewListItem `json:"reviews"`
	Summary ReviewsSummary         `json:"summary"`
}

// ReviewsCounts — счётчики кабинета (§6.8).
type ReviewsCounts struct {
	Total    int `json:"total"`
	Pending  int `json:"pending"`
	Approved int `json:"approved"`
	Rejected int `json:"rejected"`
}

// MyReviews — ответ личного кабинета.
type MyReviews struct {
	Reviews []model.ReviewListItem `json:"reviews"`
	Counts  ReviewsCounts          `json:"counts"`
}

// ReviewsService — бизнес-логика отзывов.
type ReviewsService struct {
	reviews  *repository.ReviewsRepository
	works    *repository.WorksRepository
	users    *repository.UsersRepository
	notifier *NotificationService
}

func NewReviewsService(
	reviews *repository.ReviewsRepository,
	works *repository.WorksRepository,
	users *repository.UsersRepository,
	notifier *NotificationService,
) *ReviewsService {
	return &ReviewsService{reviews: reviews, works: works, users: users, notifier: notifier}
}

// Create создаёт отзыв со статусом pending (§7). Требует подтверждённой почты
// (§6.7). author_name берётся из профиля. Уведомляет администраторов.
func (s *ReviewsService) Create(ctx context.Context, userID string, in ReviewInput) (model.Review, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return model.Review{}, err
	}
	if !user.EmailVerified {
		return model.Review{}, ErrEmailNotVerified
	}

	exists, err := s.works.Exists(ctx, in.WorkID)
	if err != nil {
		return model.Review{}, err
	}
	if !exists {
		return model.Review{}, ErrWorkNotFound
	}

	review := &model.Review{
		UserID:     userID,
		WorkID:     in.WorkID,
		AuthorName: user.Name,
		RoleText:   in.RoleText,
		Rating:     in.Rating,
		Text:       in.Text,
		Status:     model.ReviewStatusPending,
	}
	if err := s.reviews.Create(ctx, review); err != nil {
		return model.Review{}, err
	}

	// Уведомление о модерации — best-effort.
	s.notifier.NotifyNewReview(ctx, model.ReviewListItem{
		ID:         review.ID,
		AuthorName: review.AuthorName,
		RoleText:   review.RoleText,
		Rating:     review.Rating,
		Text:       review.Text,
		Work:       model.WorkRef{ID: in.WorkID},
	})

	return *review, nil
}

// Feed возвращает опубликованные отзывы и сводку (средняя оценка, число)
// с заголовками работ в локали locale.
func (s *ReviewsService) Feed(ctx context.Context, category, locale string) (PublicFeed, error) {
	items, err := s.reviews.ListApproved(ctx, category, model.NormalizeLocale(locale))
	if err != nil {
		return PublicFeed{}, err
	}

	sum := 0
	for _, it := range items {
		sum += it.Rating
	}
	avg := 0.0
	if len(items) > 0 {
		avg = math.Round(float64(sum)/float64(len(items))*10) / 10
	}

	return PublicFeed{
		Reviews: items,
		Summary: ReviewsSummary{Average: avg, Count: len(items)},
	}, nil
}

// AdminList возвращает отзывы для модерации (фильтр по статусу, пустой — все).
func (s *ReviewsService) AdminList(ctx context.Context, status, locale string) ([]model.ReviewListItem, error) {
	if status != "" && !validModerationStatus[status] {
		return nil, ErrInvalidStatus
	}
	return s.reviews.ListByStatus(ctx, status, model.NormalizeLocale(locale))
}

// Moderate меняет статус отзыва (approve/reject/снять с публикации).
func (s *ReviewsService) Moderate(ctx context.Context, reviewID, status, moderatorID string) error {
	if !validModerationStatus[status] {
		return ErrInvalidStatus
	}
	return s.reviews.Moderate(ctx, reviewID, status, moderatorID)
}

// Mine возвращает отзывы пользователя и счётчики по статусам.
func (s *ReviewsService) Mine(ctx context.Context, userID, locale string) (MyReviews, error) {
	items, err := s.reviews.ListByUser(ctx, userID, model.NormalizeLocale(locale))
	if err != nil {
		return MyReviews{}, err
	}

	counts := ReviewsCounts{Total: len(items)}
	for _, it := range items {
		switch it.Status {
		case model.ReviewStatusPending:
			counts.Pending++
		case model.ReviewStatusApproved:
			counts.Approved++
		case model.ReviewStatusRejected:
			counts.Rejected++
		}
	}

	return MyReviews{Reviews: items, Counts: counts}, nil
}
