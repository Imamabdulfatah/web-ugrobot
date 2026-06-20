package service

import (
	"context"
	"time"

	"github.com/imam/webugrobot/internal/model"
	"github.com/imam/webugrobot/internal/repository"
)

type LabScheduleService interface {
	Create(ctx context.Context, req CreateLabScheduleRequest) (*model.LabSchedule, error)
	GetAll(ctx context.Context) ([]model.LabSchedule, error)
	Update(ctx context.Context, id uint, req CreateLabScheduleRequest) (*model.LabSchedule, error)
	Delete(ctx context.Context, id uint) error
}

type labScheduleService struct {
	repo repository.LabScheduleRepository
}

func NewLabScheduleService(repo repository.LabScheduleRepository) LabScheduleService {
	return &labScheduleService{repo: repo}
}

type CreateLabScheduleRequest struct {
	DayName   string `json:"day_name" binding:"required"`
	IsOpen    bool   `json:"is_open"`
	OpenTime  string `json:"open_time"`
	CloseTime string `json:"close_time"`
	Notes     string `json:"notes"`
}

func (s *labScheduleService) Create(ctx context.Context, req CreateLabScheduleRequest) (*model.LabSchedule, error) {
	now := time.Now()
	schedule := &model.LabSchedule{
		DayName:   req.DayName,
		IsOpen:    req.IsOpen,
		OpenTime:  req.OpenTime,
		CloseTime: req.CloseTime,
		Notes:     req.Notes,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := s.repo.Create(ctx, schedule)
	if err != nil {
		return nil, err
	}

	return schedule, nil
}

func (s *labScheduleService) GetAll(ctx context.Context) ([]model.LabSchedule, error) {
	return s.repo.GetAll(ctx)
}

func (s *labScheduleService) Update(ctx context.Context, id uint, req CreateLabScheduleRequest) (*model.LabSchedule, error) {
	schedule, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	schedule.DayName = req.DayName
	schedule.IsOpen = req.IsOpen
	schedule.OpenTime = req.OpenTime
	schedule.CloseTime = req.CloseTime
	schedule.Notes = req.Notes
	schedule.UpdatedAt = time.Now()

	err = s.repo.Update(ctx, schedule)
	if err != nil {
		return nil, err
	}

	return schedule, nil
}

func (s *labScheduleService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
