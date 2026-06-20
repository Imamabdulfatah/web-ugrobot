package service

import (
	"context"
	"time"

	"github.com/imam/webugrobot/internal/model"
	"github.com/imam/webugrobot/internal/repository"
)

type InformationService interface {
	Create(ctx context.Context, req CreateInformationRequest, authorID uint) (*model.Information, error)
	GetAll(ctx context.Context, search, category string) ([]model.Information, error)
	GetBySlug(ctx context.Context, slug string) (*model.Information, error)
	Update(ctx context.Context, id uint, req CreateInformationRequest) (*model.Information, error)
	Delete(ctx context.Context, id uint) error
}

type informationService struct {
	repo repository.InformationRepository
}

func NewInformationService(repo repository.InformationRepository) InformationService {
	return &informationService{repo: repo}
}

type CreateInformationRequest struct {
	Title    string `json:"title" binding:"required"`
	Slug     string `json:"slug" binding:"required"`
	Content  string `json:"content" binding:"required"`
	Excerpt  string `json:"excerpt"`
	Category string `json:"category"`
	ImageUrl string `json:"image_url"`
}

func (s *informationService) Create(ctx context.Context, req CreateInformationRequest, authorID uint) (*model.Information, error) {
	now := time.Now()
	info := &model.Information{
		Title:     req.Title,
		Slug:      req.Slug,
		Content:   req.Content,
		Excerpt:   req.Excerpt,
		Category:  req.Category,
		ImageUrl:  req.ImageUrl,
		AuthorID:  authorID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := s.repo.Create(ctx, info)
	if err != nil {
		return nil, err
	}

	return info, nil
}

func (s *informationService) GetAll(ctx context.Context, search, category string) ([]model.Information, error) {
	return s.repo.GetAll(ctx, search, category)
}

func (s *informationService) GetBySlug(ctx context.Context, slug string) (*model.Information, error) {
	return s.repo.GetBySlug(ctx, slug)
}

func (s *informationService) Update(ctx context.Context, id uint, req CreateInformationRequest) (*model.Information, error) {
	info, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	info.Title = req.Title
	info.Slug = req.Slug
	info.Content = req.Content
	info.Excerpt = req.Excerpt
	info.Category = req.Category
	info.ImageUrl = req.ImageUrl
	info.UpdatedAt = time.Now()

	err = s.repo.Update(ctx, info)
	if err != nil {
		return nil, err
	}

	return info, nil
}

func (s *informationService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
