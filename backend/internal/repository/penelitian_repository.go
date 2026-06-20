package repository

import (
	"context"

	"github.com/imam/webugrobot/internal/model"
	"gorm.io/gorm"
)

type PenelitianRepository interface {
	Create(ctx context.Context, p *model.Penelitian) error
	GetAll(ctx context.Context) ([]model.Penelitian, error)
	GetByID(ctx context.Context, id uint) (*model.Penelitian, error)
	Update(ctx context.Context, p *model.Penelitian) error
	Delete(ctx context.Context, id uint) error
}

type penelitianRepository struct {
	db *gorm.DB
}

func NewPenelitianRepository(db *gorm.DB) PenelitianRepository {
	return &penelitianRepository{db: db}
}

func (r *penelitianRepository) Create(ctx context.Context, p *model.Penelitian) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *penelitianRepository) GetAll(ctx context.Context) ([]model.Penelitian, error) {
	var list []model.Penelitian
	err := r.db.WithContext(ctx).Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *penelitianRepository) GetByID(ctx context.Context, id uint) (*model.Penelitian, error) {
	var p model.Penelitian
	err := r.db.WithContext(ctx).First(&p, id).Error
	return &p, err
}

func (r *penelitianRepository) Update(ctx context.Context, p *model.Penelitian) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *penelitianRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Penelitian{}, id).Error
}
