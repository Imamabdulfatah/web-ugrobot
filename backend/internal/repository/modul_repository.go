package repository

import (
	"context"

	"github.com/imam/webugrobot/internal/model"
	"gorm.io/gorm"
)

type ModulRepository interface {
	Create(ctx context.Context, m *model.Modul) error
	GetAll(ctx context.Context) ([]model.Modul, error)
	GetByID(ctx context.Context, id uint) (*model.Modul, error)
	Update(ctx context.Context, m *model.Modul) error
	Delete(ctx context.Context, id uint) error
}

type modulRepository struct {
	db *gorm.DB
}

func NewModulRepository(db *gorm.DB) ModulRepository {
	return &modulRepository{db: db}
}

func (r *modulRepository) Create(ctx context.Context, m *model.Modul) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *modulRepository) GetAll(ctx context.Context) ([]model.Modul, error) {
	var list []model.Modul
	err := r.db.WithContext(ctx).Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *modulRepository) GetByID(ctx context.Context, id uint) (*model.Modul, error) {
	var m model.Modul
	err := r.db.WithContext(ctx).First(&m, id).Error
	return &m, err
}

func (r *modulRepository) Update(ctx context.Context, m *model.Modul) error {
	return r.db.WithContext(ctx).Save(m).Error
}

func (r *modulRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Modul{}, id).Error
}
