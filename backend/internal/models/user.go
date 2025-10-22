package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
    ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
    Username    string    `gorm:"uniqueIndex;not null" json:"username"`
    Email        string    `gorm:"uniqueIndex;not null" json:"email"`
    PasswordHash string    `gorm:"not null" json:"-"`
    Name         string    `json:"name"`
    AvatarURL    *string   `json:"avatarUrl,omitempty"`
    CreatedAt    time.Time `json:"createdAt"`
    UpdatedAt    time.Time `json:"updatedAt"`

    // Relations
    Workspaces       []Workspace       `gorm:"foreignKey:OwnerID" json:"workspaces,omitempty"`
    WorkspaceMembers []WorkspaceMember `gorm:"foreignKey:UserID" json:"workspaceMembers,omitempty"`
    CreatedPages     []Page            `gorm:"foreignKey:CreatedBy" json:"createdPages,omitempty"`
    UpdatedPages     []Page            `gorm:"foreignKey:UpdatedBy" json:"updatedPages,omitempty"`
}

type RegisterRequest struct {
    Username string `json:"username" binding:"required,min=2,max=100"`
    Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
    Username string `json:"username" binding:"required,min=2,max=100"`
    Password string `json:"password" binding:"required"`
}