package model

import (
	"time"
)

type Information struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"not null" json:"title"`
	Slug      string    `gorm:"uniqueIndex;not null;default:''" json:"slug"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	Excerpt   string    `gorm:"type:text" json:"excerpt"`
	Category  string    `gorm:"type:varchar(100);default:'General'" json:"category"`
	ImageUrl  string    `gorm:"type:varchar(255)" json:"image_url"`
	AuthorID  uint      `gorm:"not null" json:"author_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
