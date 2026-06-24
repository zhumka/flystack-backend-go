package service

import (
	"context"
	"errors"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
)

// ErrInvalidRole — недопустимая роль пользователя.
var ErrInvalidRole = errors.New("invalid role")

// UsersService — админская работа с пользователями.
type UsersService struct {
	users *repository.UsersRepository
}

func NewUsersService(users *repository.UsersRepository) *UsersService {
	return &UsersService{users: users}
}

// List возвращает всех пользователей.
func (s *UsersService) List(ctx context.Context) ([]model.User, error) {
	return s.users.List(ctx)
}

// Update меняет роль и/или флаг активности. Передаются только изменяемые поля;
// nil — оставить как есть.
func (s *UsersService) Update(ctx context.Context, id string, role *string, isActive *bool) (model.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return model.User{}, err
	}

	if role != nil {
		if *role != model.RoleUser && *role != model.RoleAdmin {
			return model.User{}, ErrInvalidRole
		}
		user.Role = *role
	}
	if isActive != nil {
		user.IsActive = *isActive
	}

	if err := s.users.UpdateAdmin(ctx, id, user.Role, user.IsActive); err != nil {
		return model.User{}, err
	}
	return user, nil
}
