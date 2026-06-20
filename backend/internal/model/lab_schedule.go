package model

import (
	"time"
)

type LabSchedule struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DayName   string    `gorm:"not null" json:"day_name"`
	IsOpen    bool      `gorm:"not null;default:true" json:"is_open"`
	OpenTime  string    `json:"open_time"`
	CloseTime string    `json:"close_time"`
	Notes     string    `gorm:"type:text" json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
