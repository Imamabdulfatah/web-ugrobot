package service

import (
	"context"

	"github.com/imam/webugrobot/internal/model"
	"github.com/imam/webugrobot/internal/repository"
)

type UserService interface {
	GetAll(ctx context.Context) ([]model.User, error)
	GetProfile(ctx context.Context, id uint) (*model.User, error)
	UpdateRole(ctx context.Context, id uint, role string) error
	UpdateOnboarding(ctx context.Context, id uint, npm, minat, sumberInfo string) error
	UpdateProfile(ctx context.Context, id uint, name, npm, minat string) error
	Delete(ctx context.Context, id uint) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetAll(ctx context.Context) ([]model.User, error) {
	return s.repo.GetAll(ctx)
}

func (s *userService) GetProfile(ctx context.Context, id uint) (*model.User, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *userService) UpdateRole(ctx context.Context, id uint, role string) error {
	return s.repo.UpdateRole(ctx, id, role)
}

func (s *userService) UpdateOnboarding(ctx context.Context, id uint, npm, minat, sumberInfo string) error {
	return s.repo.UpdateOnboarding(ctx, id, npm, minat, sumberInfo)
}

func (s *userService) UpdateProfile(ctx context.Context, id uint, name, npm, minat string) error {
	return s.repo.UpdateProfile(ctx, id, name, npm, minat)
}

func (s *userService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
