package repository

import (
	"time"
	"github.com/1racker/fintech-lite/internal/models"
)

type TransactionRepositoryInterface interface {
	Create(tx *models.Transaction) error
	GetAll() ([]models.Transaction, error)
	GetByID(id uint) (*models.Transaction, error)
	GetByCategory(category string) ([]models.Transaction, error)
	Delete(id uint) error
}

type MockTransactionRepo struct {
	Transactions []models.Transaction
	Err error
}

func NewMockTransactionRepo() *MockTransactionRepo {
	return &MockTransactionRepo{
		Transactions: []models.Transaction{},
	}
}

func (m *MockTransactionRepo) Create(tx *models.Transaction) error {
	if m.Err != nil{
		return m.Err
	}
	
	tx.ID = uint(len(m.Transactions)+1)
	if tx.CreatedAt.IsZero() {
		tx.CreatedAt = time.Now()
	}
	m.Transactions = append(m.Transactions, *tx)
	return nil
}

func (m *MockTransactionRepo) GetAll() ([]models.Transaction, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	return m.Transactions, nil
}

func (m *MockTransactionRepo) GetByID(id uint) (*models.Transaction, error) {
    if m.Err != nil {
        return nil, m.Err
    }
    for _, tx := range m.Transactions {
        if tx.ID == id {
            return &tx, nil
        }
    }
    return nil, nil
}

func (m *MockTransactionRepo) GetByCategory(category string) ([]models.Transaction, error) {
    if m.Err != nil {
        return nil, m.Err
    }
    var result []models.Transaction
    for _, tx := range m.Transactions {
        if tx.Category == category {
            result = append(result, tx)
        }
    }
    return result, nil
}

func (m *MockTransactionRepo) Delete(id uint) error {
    if m.Err != nil {
        return m.Err
    }
    for i, tx := range m.Transactions {
        if tx.ID == id {
            m.Transactions = append(m.Transactions[:i], m.Transactions[i+1:]...)
            return nil
        }
    }
    return nil
}

func (m *MockTransactionRepo) SeedSample() {
    m.Transactions = []models.Transaction{
        {ID: 1, Amount: 100, Category: "food", Comment: "pizza", CreatedAt: time.Now()},
        {ID: 2, Amount: 200, Category: "transport", Comment: "taxi", CreatedAt: time.Now()},
    }
}

var _ TransactionRepositoryInterface = (*MockTransactionRepo)(nil)