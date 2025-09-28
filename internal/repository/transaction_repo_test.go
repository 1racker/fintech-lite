package repository

import (
    "testing"
    "github.com/1racker/fintech-lite/internal/models"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    if err != nil {
        t.Fatalf("failed to open test database: %v", err)
    }

    if err := db.AutoMigrate(&models.Transaction{}); err != nil {
        t.Fatalf("failed to migrate database: %v", err)
    }

    return db
}

func TestCreateTransaction(t *testing.T) {
    db := setupTestDB(t)
    repo := NewTransactionRepository(db)

    tx := &models.Transaction{
        Amount:    123.45,
        Category:  "test",
        Comment:   "test transaction",
    }

    err := repo.Create(tx)
    if err != nil {
        t.Fatalf("Create() failed: %v", err)
    }

    if tx.ID == 0 {
        t.Error("Expected transaction ID to be set")
    }
}

func TestGetAllTransactions(t *testing.T) {
    db := setupTestDB(t)
    repo := NewTransactionRepository(db)

    // Создаем тестовые данные
    tx1 := &models.Transaction{
        Amount:   100,
        Category: "food",
        Comment:  "Test transaction 1",
    }
    tx2 := &models.Transaction{
        Amount:   200,
        Category: "transport",
        Comment:  "Test transaction 2",
    }

    err := repo.Create(tx1)
    if err != nil {
        t.Fatalf("Failed to create tx1: %v", err)
    }
    
    err = repo.Create(tx2)
    if err != nil {
        t.Fatalf("Failed to create tx2: %v", err)
    }

    transactions, err := repo.GetAll()
    if err != nil {
        t.Fatalf("GetAll() failed: %v", err)
    }

    if len(transactions) != 2 {
        t.Errorf("Expected 2 transactions, got %d", len(transactions))
    }
}

func TestGetByID(t *testing.T) {
    db := setupTestDB(t)
    repo := NewTransactionRepository(db)

    tx := &models.Transaction{
        Amount:   150,
        Category: "test",
        Comment:  "test transaction",
    }

    err := repo.Create(tx)
    if err != nil {
        t.Fatalf("Failed to create transaction: %v", err)
    }

    found, err := repo.GetByID(tx.ID)
    if err != nil {
        t.Fatalf("GetByID() failed: %v", err)
    }

    if found.Amount != tx.Amount {
        t.Errorf("Expected amount %f, got %f", tx.Amount, found.Amount)
    }
}