package repository

import (
	"notion-clone/internal/dto"
	"notion-clone/internal/models"
)

func CreateUser(req dto.RegisterRequest) (*models.User, error) {
	
		user := models.User{
			Name:         req.Name,
			Username:     req.Username,
			Email:        req.Email,
			PasswordHash: req.Password, 
		}

		return &user, nil
}