package models

import (
    "time"
    "gorm.io/gorm"
)

type Transaction struct {
    ID        uint           `json:"id" gorm:"primaryKey"`
    Amount    float64        `json:"amount" gorm:"not null"`
    Category  string         `json:"category" gorm:"not null;size:100"`
    Comment   string         `json:"comment,omitempty" gorm:"size:500"`
    CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
    DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

type CreateTransactionRequest struct {
    Amount   float64 `json:"amount" binding:"required,gt=0"`
    Category string  `json:"category" binding:"required,oneof=food transport entertainment income savings healthcare other"`
    Comment  string  `json:"comment,omitempty" binding:"max=500"`
}