package service

import (
	"notion-clone/internal/dto"
	"notion-clone/internal/models"
	"notion-clone/internal/repository"
)

func RegisterUser(req dto.RegisterRequest) (*models.User, error) {

    return repository.CreateUser(req)
}