package models

import (
	"time"
	"gorm.io/gorm"
)

type User struct {
	ID uint `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"not null;size:100"`
	Email string `json:"email" gorm:"not null;unique;size:255"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"deleted_at, omitempty" gorm:"index"`
}

type CreateUserRequest struct {
	Name string `json:"name" binding:"required,min=2,max=100"`
	Email string `json:"email" binding:"required,email"`
}