package service

import (
	"context"
	"time"

	"github.com/imam/webugrobot/internal/model"
	"github.com/imam/webugrobot/internal/repository"
)

type ModulService interface {
	Create(ctx context.Context, req CreateModulRequest, authorID uint) (*model.Modul, error)
	GetAll(ctx context.Context) ([]model.Modul, error)
	Update(ctx context.Context, id uint, req CreateModulRequest) (*model.Modul, error)
	Delete(ctx context.Context, id uint) error
}

type modulService struct {
	repo repository.ModulRepository
}

func NewModulService(repo repository.ModulRepository) ModulService {
	return &modulService{repo: repo}
}

type CreateModulRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func (s *modulService) Create(ctx context.Context, req CreateModulRequest, authorID uint) (*model.Modul, error) {
	now := time.Now()
	m := &model.Modul{
		Title:     req.Title,
		Content:   req.Content,
		AuthorID:  authorID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := s.repo.Create(ctx, m)
	if err != nil {
		return nil, err
	}

	return m, nil
}

func (s *modulService) GetAll(ctx context.Context) ([]model.Modul, error) {
	return s.repo.GetAll(ctx)
}

func (s *modulService) Update(ctx context.Context, id uint, req CreateModulRequest) (*model.Modul, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	m.Title = req.Title
	m.Content = req.Content
	m.UpdatedAt = time.Now()

	err = s.repo.Update(ctx, m)
	if err != nil {
		return nil, err
	}

	return m, nil
}

func (s *modulService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
