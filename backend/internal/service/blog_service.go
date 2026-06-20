package service

import (
	"context"
	"time"

	"github.com/imam/webugrobot/internal/model"
	"github.com/imam/webugrobot/internal/repository"
)

type BlogService interface {
	GetAllBlogs(ctx context.Context) ([]model.Blog, error)
	GetBlogByID(ctx context.Context, id uint) (model.Blog, error)
	CreateBlog(ctx context.Context, req CreateBlogRequest) (model.Blog, error)
	UpdateBlog(ctx context.Context, id uint, req UpdateBlogRequest) (model.Blog, error)
	DeleteBlog(ctx context.Context, id uint) error
}

type blogService struct {
	repo repository.BlogRepository
}

func NewBlogService(repo repository.BlogRepository) BlogService {
	return &blogService{repo: repo}
}

type CreateBlogRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type UpdateBlogRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func (s *blogService) GetAllBlogs(ctx context.Context) ([]model.Blog, error) {
	return s.repo.FindAll(ctx)
}

func (s *blogService) GetBlogByID(ctx context.Context, id uint) (model.Blog, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *blogService) CreateBlog(ctx context.Context, req CreateBlogRequest) (model.Blog, error) {
	now := time.Now()
	blog := model.Blog{
		Title:     req.Title,
		Content:   req.Content,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := s.repo.Create(ctx, &blog)
	return blog, err
}

func (s *blogService) UpdateBlog(ctx context.Context, id uint, req UpdateBlogRequest) (model.Blog, error) {
	blog, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return model.Blog{}, err
	}

	blog.Title = req.Title
	blog.Content = req.Content
	blog.UpdatedAt = time.Now()

	err = s.repo.Update(ctx, id, &blog)
	return blog, err
}

func (s *blogService) DeleteBlog(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
