package auth

import (
	"context"
	"errors"

	"go-lambda/internal/repositories"
	"go-lambda/internal/schemas"
)

var ErrUserNotFound = errors.New("user not found")

type UserService struct {
	users *repositories.UserRepo
}

func NewUserService(users *repositories.UserRepo) *UserService {
	return &UserService{users: users}
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*schemas.User, error) {
	if email == "" {
		return nil, ErrUserNotFound
	}

	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return user, nil
}
