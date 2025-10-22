package service

import (
	"notion-clone/internal/models"
	"notion-clone/internal/repository"
)

func RegisterUser(user models.User) (*models.User, error) {

    return repository.CreateUser(user)
}