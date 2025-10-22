package handler

import (
	"net/http"

	"notion-clone/internal/models"
	"notion-clone/internal/service"

	"github.com/gin-gonic/gin"
)


func RegisterUser(c *gin.Context) {
    var req models.User
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    user, err := service.RegisterUser(req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Registration failed"})
        return
    }

    c.JSON(http.StatusCreated, user)
}
