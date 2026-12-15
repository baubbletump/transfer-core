package users

import (
	"context"

	"github.com/google/uuid"
)

type Store interface {
	GetUser(context.Context, uuid.UUID) (*User, error)
	NewUser(context.Context, UserRequest) (uuid.UUID, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) GetUser(ctx context.Context, userID uuid.UUID) (*UserResponse, error) {
	user, err := s.store.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return ToResponse(*user), nil
}

func (s *Service) NewUser(ctx context.Context, user UserRequest) (uuid.UUID, error) {
	return s.store.NewUser(ctx, user)
}
