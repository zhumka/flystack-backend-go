package service

import (
	"context"
	"encoding/json"
	"errors"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
)

// ErrInvalidLocale — недопустимая локаль (только ru/en).
var ErrInvalidLocale = errors.New("invalid locale")

// ContentService — контент сайта (ru/en).
type ContentService struct {
	repo *repository.SiteContentRepository
}

func NewContentService(repo *repository.SiteContentRepository) *ContentService {
	return &ContentService{repo: repo}
}

func validLocale(locale string) bool {
	return locale == model.LocaleRU || locale == model.LocaleEN
}

// Get возвращает контент для локали (по умолчанию ru при пустом значении).
func (s *ContentService) Get(ctx context.Context, locale string) ([]model.SiteContent, error) {
	if locale == "" {
		locale = model.LocaleRU
	}
	if !validLocale(locale) {
		return nil, ErrInvalidLocale
	}
	return s.repo.GetByLocale(ctx, locale)
}

// Put создаёт/обновляет контент по ключу и локали.
func (s *ContentService) Put(ctx context.Context, key, locale string, value json.RawMessage, updatedBy string) (model.SiteContent, error) {
	if !validLocale(locale) {
		return model.SiteContent{}, ErrInvalidLocale
	}
	return s.repo.Upsert(ctx, key, locale, value, updatedBy)
}
