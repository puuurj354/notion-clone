package dto

type RegisterRequest struct {
    Email    string `json:"email" binding:"required,email"`
		Username string `json:"username" binding:"required,min=2,max=100"`
    Password string `json:"password" binding:"required,min=6"`
    Name     string `json:"name" binding:"required,min=2,max=100"`
}


type LoginRequest struct {
    Username string `json:"username" binding:"required,min=2,max=100"`
    Password string `json:"password" binding:"required"`
}