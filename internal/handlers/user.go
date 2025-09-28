package handlers

import (
    "net/http"
    "strconv"

    "github.com/1racker/fintech-lite/internal/models"
    "github.com/1racker/fintech-lite/internal/repository"
    "github.com/gin-gonic/gin"
)

type UserHandler struct {
    repo *repository.UserRepository
}

func NewUserHandler(repo *repository.UserRepository) *UserHandler {
    return &UserHandler{repo: repo}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
    var input models.CreateUserRequest
    
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error":   "invalid input",
            "details": err.Error(),
        })
        return
    }

    user := models.User{
        Name:  input.Name,
        Email: input.Email,
    }

    if err := h.repo.Create(&user); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "could not create user",
        })
        return
    }

    c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) GetUser(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseUint(idStr, 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "invalid user ID",
        })
        return
    }

    user, err := h.repo.GetByID(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "user not found",
        })
        return
    }

    c.JSON(http.StatusOK, user)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
    users, err := h.repo.GetAll()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "could not fetch users",
        })
        return
    }

    c.JSON(http.StatusOK, users)
}