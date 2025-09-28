package repository

import (
    "github.com/1racker/fintech-lite/internal/models"
    "gorm.io/gorm"
)

type TransactionRepository struct {
    db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
    return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(tx *models.Transaction) error {
    return r.db.Create(tx).Error
}

func (r *TransactionRepository) GetAll() ([]models.Transaction, error) {
    var transactions []models.Transaction
    err := r.db.Order("created_at DESC").Find(&transactions).Error
    return transactions, err
}

func (r *TransactionRepository) GetByID(id uint) (*models.Transaction, error) {
    var transaction models.Transaction
    err := r.db.First(&transaction, id).Error
    if err != nil {
        return nil, err
    }
    return &transaction, nil
}

func (r *TransactionRepository) GetByCategory(category string) ([]models.Transaction, error) {
    var transactions []models.Transaction
    err := r.db.Where("category = ?", category).Order("created_at DESC").Find(&transactions).Error
    return transactions, err
}

func (r *TransactionRepository) Delete(id uint) error {
    return r.db.Delete(&models.Transaction{}, id).Error
}