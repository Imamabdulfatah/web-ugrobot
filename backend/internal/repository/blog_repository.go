package repository

import (
	"context"

	"github.com/imam/webugrobot/internal/model"
	"gorm.io/gorm"
)

type BlogRepository interface {
	FindAll(ctx context.Context) ([]model.Blog, error)
	FindByID(ctx context.Context, id uint) (model.Blog, error)
	Create(ctx context.Context, blog *model.Blog) error
	Update(ctx context.Context, id uint, blog *model.Blog) error
	Delete(ctx context.Context, id uint) error
}

type blogRepository struct {
	db *gorm.DB
}

func NewBlogRepository(db *gorm.DB) BlogRepository {
	return &blogRepository{db: db}
}

func (r *blogRepository) FindAll(ctx context.Context) ([]model.Blog, error) {
	var blogs []model.Blog
	err := r.db.WithContext(ctx).Order("created_at desc").Find(&blogs).Error
	if blogs == nil {
		blogs = []model.Blog{}
	}
	return blogs, err
}

func (r *blogRepository) FindByID(ctx context.Context, id uint) (model.Blog, error) {
	var blog model.Blog
	err := r.db.WithContext(ctx).First(&blog, id).Error
	return blog, err
}

func (r *blogRepository) Create(ctx context.Context, blog *model.Blog) error {
	return r.db.WithContext(ctx).Create(blog).Error
}

func (r *blogRepository) Update(ctx context.Context, id uint, blog *model.Blog) error {
	var existing model.Blog
	if err := r.db.WithContext(ctx).First(&existing, id).Error; err != nil {
		return err
	}
	
	existing.Title = blog.Title
	existing.Content = blog.Content
	existing.UpdatedAt = blog.UpdatedAt

	return r.db.WithContext(ctx).Save(&existing).Error
}

func (r *blogRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Blog{}, id).Error
}
