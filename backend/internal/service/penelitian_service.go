package service

import (
	"context"
	"time"

	"github.com/imam/webugrobot/internal/model"
	"github.com/imam/webugrobot/internal/repository"
)

type PenelitianService interface {
	Create(ctx context.Context, req CreatePenelitianRequest, authorID uint) (*model.Penelitian, error)
	GetAll(ctx context.Context) ([]model.Penelitian, error)
	Update(ctx context.Context, id uint, req CreatePenelitianRequest) (*model.Penelitian, error)
	Delete(ctx context.Context, id uint) error
}

type penelitianService struct {
	repo repository.PenelitianRepository
}

func NewPenelitianService(repo repository.PenelitianRepository) PenelitianService {
	return &penelitianService{repo: repo}
}

type CreatePenelitianRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func (s *penelitianService) Create(ctx context.Context, req CreatePenelitianRequest, authorID uint) (*model.Penelitian, error) {
	now := time.Now()
	p := &model.Penelitian{
		Title:     req.Title,
		Content:   req.Content,
		AuthorID:  authorID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := s.repo.Create(ctx, p)
	if err != nil {
		return nil, err
	}

	return p, nil
}

func (s *penelitianService) GetAll(ctx context.Context) ([]model.Penelitian, error) {
	return s.repo.GetAll(ctx)
}

func (s *penelitianService) Update(ctx context.Context, id uint, req CreatePenelitianRequest) (*model.Penelitian, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	p.Title = req.Title
	p.Content = req.Content
	p.UpdatedAt = time.Now()

	err = s.repo.Update(ctx, p)
	if err != nil {
		return nil, err
	}

	return p, nil
}

func (s *penelitianService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
