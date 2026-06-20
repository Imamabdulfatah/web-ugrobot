package model

import (
	"time"
)

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"not null" json:"name"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Role         string    `gorm:"default:user" json:"role"`
	NPM          string    `json:"npm,omitempty"`
	Minat        string    `json:"minat,omitempty"`
	SumberInfo   string    `json:"sumber_info,omitempty"`
	IsOnboarded  bool      `gorm:"default:false" json:"is_onboarded"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
