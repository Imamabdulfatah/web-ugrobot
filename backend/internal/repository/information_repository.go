package repository

import (
	"context"

	"github.com/imam/webugrobot/internal/model"
	"gorm.io/gorm"
)

type InformationRepository interface {
	Create(ctx context.Context, info *model.Information) error
	GetAll(ctx context.Context, search, category string) ([]model.Information, error)
	GetByID(ctx context.Context, id uint) (*model.Information, error)
	GetBySlug(ctx context.Context, slug string) (*model.Information, error)
	Update(ctx context.Context, info *model.Information) error
	Delete(ctx context.Context, id uint) error
}

type informationRepository struct {
	db *gorm.DB
}

func NewInformationRepository(db *gorm.DB) InformationRepository {
	return &informationRepository{db: db}
}

func (r *informationRepository) Create(ctx context.Context, info *model.Information) error {
	return r.db.WithContext(ctx).Create(info).Error
}

func (r *informationRepository) GetAll(ctx context.Context, search, category string) ([]model.Information, error) {
	var infos []model.Information
	query := r.db.WithContext(ctx)

	if search != "" {
		query = query.Where("title ILIKE ? OR content ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	if category != "" && category != "Semua" {
		query = query.Where("category = ?", category)
	}

	err := query.Order("created_at desc").Find(&infos).Error
	return infos, err
}

func (r *informationRepository) GetBySlug(ctx context.Context, slug string) (*model.Information, error) {
	var info model.Information
	err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&info).Error
	return &info, err
}

func (r *informationRepository) GetByID(ctx context.Context, id uint) (*model.Information, error) {
	var info model.Information
	err := r.db.WithContext(ctx).First(&info, id).Error
	return &info, err
}

func (r *informationRepository) Update(ctx context.Context, info *model.Information) error {
	return r.db.WithContext(ctx).Save(info).Error
}

func (r *informationRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Information{}, id).Error
}
