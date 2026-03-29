package models

import (
	"time"

	"gorm.io/gorm"
)

// Member merepresentasikan tabel 'members' di database PostgreSQL
type Member struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"type:varchar(100);not null" json:"name"`
	Email       string         `gorm:"type:varchar(100);unique;not null" json:"email"`
	Institution string         `gorm:"type:varchar(100);not null" json:"institution"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}	