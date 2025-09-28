package handlers

import (
    "net/http"
    "strconv"

    "github.com/1racker/fintech-lite/internal/models"
    "github.com/1racker/fintech-lite/internal/repository"
    "github.com/1racker/fintech-lite/internal/services"
    "github.com/gin-gonic/gin"
)

type TransactionHandler struct {
    repo *repository.TransactionRepository
}

func NewTransactionHandler(repo *repository.TransactionRepository) *TransactionHandler {
    return &TransactionHandler{repo: repo}
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
    var input models.CreateTransactionRequest
    
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error":   "invalid input",
            "details": err.Error(),
        })
        return
    }

    transaction := models.Transaction{
        Amount:   input.Amount,
        Category: input.Category,
        Comment:  input.Comment,
    }

    if err := h.repo.Create(&transaction); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "could not create transaction",
        })
        return
    }

    c.JSON(http.StatusCreated, transaction)
}

func (h *TransactionHandler) ListTransactions(c *gin.Context) {
    category := c.Query("category")
    
    var transactions []models.Transaction
    var err error

    if category != "" {
        transactions, err = h.repo.GetByCategory(category)
    } else {
        transactions, err = h.repo.GetAll()
    }

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "could not fetch transactions",
        })
        return
    }

    c.JSON(http.StatusOK, transactions)
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseUint(idStr, 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "invalid transaction ID",
        })
        return
    }

    transaction, err := h.repo.GetByID(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "transaction not found",
        })
        return
    }

    c.JSON(http.StatusOK, transaction)
}

func (h *TransactionHandler) DeleteTransaction(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseUint(idStr, 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "invalid transaction ID",
        })
        return
    }

    if err := h.repo.Delete(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "could not delete transaction",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "transaction deleted successfully",
    })
}

func (h *TransactionHandler) GetAnalytics(c *gin.Context) {
    transactions, err := h.repo.GetAll()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "could not fetch transactions for analytics",
        })
        return
    }

    analytics := services.CalculateAnalytics(transactions)
    c.JSON(http.StatusOK, analytics)
}