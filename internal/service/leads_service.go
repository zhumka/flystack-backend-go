package service

import (
	"context"
	"errors"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
)

// ErrInvalidLeadStatus — недопустимый статус заявки.
var ErrInvalidLeadStatus = errors.New("invalid lead status")

var validLeadStatus = map[string]bool{
	model.LeadStatusNew:        true,
	model.LeadStatusInProgress: true,
	model.LeadStatusDone:       true,
}

// LeadInput — данные формы «Обсудить проект».
type LeadInput struct {
	Name    string
	Contact string
	Service string
	Budget  string
	Message string
}

// LeadsService — бизнес-логика заявок.
type LeadsService struct {
	repo     *repository.LeadsRepository
	notifier *NotificationService
}

func NewLeadsService(repo *repository.LeadsRepository, notifier *NotificationService) *LeadsService {
	return &LeadsService{repo: repo, notifier: notifier}
}

// Create сохраняет заявку со статусом new и уведомляет администраторов.
// Уведомление — best-effort: его сбой не влияет на результат создания заявки.
func (s *LeadsService) Create(ctx context.Context, in LeadInput) (model.Lead, error) {
	lead := &model.Lead{
		Name:    in.Name,
		Contact: in.Contact,
		Service: in.Service,
		Budget:  in.Budget,
		Message: in.Message,
		Status:  model.LeadStatusNew,
	}
	if err := s.repo.Create(ctx, lead); err != nil {
		return model.Lead{}, err
	}

	s.notifier.NotifyNewLead(ctx, *lead)

	return *lead, nil
}

// AdminList возвращает заявки для админки (фильтр по статусу, пустой — все).
func (s *LeadsService) AdminList(ctx context.Context, status string) ([]model.Lead, error) {
	if status != "" && !validLeadStatus[status] {
		return nil, ErrInvalidLeadStatus
	}
	return s.repo.List(ctx, status)
}

// UpdateStatus меняет статус заявки (new/in_progress/done).
func (s *LeadsService) UpdateStatus(ctx context.Context, id, status string) error {
	if !validLeadStatus[status] {
		return ErrInvalidLeadStatus
	}
	return s.repo.UpdateStatus(ctx, id, status)
}
