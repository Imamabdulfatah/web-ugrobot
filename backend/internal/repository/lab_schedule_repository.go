package repository

import (
	"context"

	"github.com/imam/webugrobot/internal/model"
	"gorm.io/gorm"
)

type LabScheduleRepository interface {
	Create(ctx context.Context, schedule *model.LabSchedule) error
	GetAll(ctx context.Context) ([]model.LabSchedule, error)
	GetByID(ctx context.Context, id uint) (*model.LabSchedule, error)
	Update(ctx context.Context, schedule *model.LabSchedule) error
	Delete(ctx context.Context, id uint) error
}

type labScheduleRepository struct {
	db *gorm.DB
}

func NewLabScheduleRepository(db *gorm.DB) LabScheduleRepository {
	return &labScheduleRepository{db: db}
}

func (r *labScheduleRepository) Create(ctx context.Context, schedule *model.LabSchedule) error {
	return r.db.WithContext(ctx).Create(schedule).Error
}

func (r *labScheduleRepository) GetAll(ctx context.Context) ([]model.LabSchedule, error) {
	var schedules []model.LabSchedule
	err := r.db.WithContext(ctx).Order("id asc").Find(&schedules).Error
	return schedules, err
}

func (r *labScheduleRepository) GetByID(ctx context.Context, id uint) (*model.LabSchedule, error) {
	var schedule model.LabSchedule
	err := r.db.WithContext(ctx).First(&schedule, id).Error
	return &schedule, err
}

func (r *labScheduleRepository) Update(ctx context.Context, schedule *model.LabSchedule) error {
	return r.db.WithContext(ctx).Save(schedule).Error
}

func (r *labScheduleRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.LabSchedule{}, id).Error
}
