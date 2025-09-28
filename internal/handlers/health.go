package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Healthhandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"service": "fintech-lite",
		"timestamp": c.GetTime("request_time"),
	})
}