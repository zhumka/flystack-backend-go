package service

import (
	"context"
	"encoding/json"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
)

// WorksService содержит бизнес-логику работ портфолио.
// Публично доступны только опубликованные работы (§6.2 ТЗ) — это правило
// инкапсулировано в методах репозитория, которые сервис здесь вызывает.
type WorksService struct {
	repo *repository.WorksRepository
}

func NewWorksService(repo *repository.WorksRepository) *WorksService {
	return &WorksService{repo: repo}
}

// PublicList возвращает опубликованные работы с фильтром по категории,
// свёрнутые в указанную локаль (тексты ru/en).
func (s *WorksService) PublicList(ctx context.Context, category, locale string) ([]model.PublicWork, error) {
	locale = model.NormalizeLocale(locale)
	works, err := s.repo.ListPublished(ctx, category)
	if err != nil {
		return nil, err
	}
	out := make([]model.PublicWork, len(works))
	for i, w := range works {
		out[i] = w.Localize(locale)
	}
	return out, nil
}

// PublicBySlug возвращает опубликованную работу по slug в указанной локали
// (repository.ErrNotFound, если не найдена).
func (s *WorksService) PublicBySlug(ctx context.Context, slug, locale string) (model.PublicWork, error) {
	w, err := s.repo.GetPublishedBySlug(ctx, slug)
	if err != nil {
		return model.PublicWork{}, err
	}
	return w.Localize(model.NormalizeLocale(locale)), nil
}

// AdminList возвращает все работы (любой статус) для админки.
func (s *WorksService) AdminList(ctx context.Context) ([]model.Work, error) {
	return s.repo.ListAll(ctx)
}

// AdminGet возвращает работу по id (любой статус).
func (s *WorksService) AdminGet(ctx context.Context, id string) (model.Work, error) {
	return s.repo.GetByID(ctx, id)
}

// Create создаёт работу (admin). Дублирующийся slug → repository.ErrConflict.
func (s *WorksService) Create(ctx context.Context, w model.Work) (model.Work, error) {
	normalizeWork(&w)
	if err := s.repo.Create(ctx, &w); err != nil {
		return model.Work{}, err
	}
	return w, nil
}

// Update полностью обновляет работу по id (admin).
func (s *WorksService) Update(ctx context.Context, w model.Work) (model.Work, error) {
	normalizeWork(&w)
	if err := s.repo.Update(ctx, &w); err != nil {
		return model.Work{}, err
	}
	return w, nil
}

// Delete удаляет работу по id (admin).
func (s *WorksService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// normalizeWork подставляет безопасные значения для NOT NULL-колонок,
// если клиент не прислал metrics/services/gallery или локализованные поля.
func normalizeWork(w *model.Work) {
	if len(w.Metrics) == 0 {
		w.Metrics = json.RawMessage("[]")
	}
	if w.Services == nil {
		w.Services = []string{}
	}
	if w.Gallery == nil {
		w.Gallery = []string{}
	}
	for _, t := range []*model.LocalizedText{
		&w.Title, &w.Subtitle, &w.Tagline, &w.Challenge, &w.Solution, &w.Result,
	} {
		if *t == nil {
			*t = model.LocalizedText{}
		}
	}
}
