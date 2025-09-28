package db

import (
    "fmt"
    "os"
    "path/filepath"

    "github.com/1racker/fintech-lite/internal/models"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

func Connect() (*gorm.DB, error) {
    dbDir := filepath.Dir("./data/fintech.db")
    if err := os.MkdirAll(dbDir, 0755); err != nil {
        return nil, fmt.Errorf("failed to create database directory: %w", err)
    }

    dsn := "./data/fintech.db?_journal_mode=WAL&_synchronous=NORMAL"
    db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Silent),
    })
    if err != nil {
        return nil, fmt.Errorf("failed to connect to database: %w", err)
    }

    if err := db.AutoMigrate(
        &models.Transaction{},
        &models.User{},
    ); err != nil {
        return nil, fmt.Errorf("failed to migrate database: %w", err)
    }

    return db, nil
}