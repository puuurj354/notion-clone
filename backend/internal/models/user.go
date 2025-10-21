package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
    ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    Email        string    `gorm:"uniqueIndex;not null"`
    PasswordHash string    `gorm:"not null"`
    Name         string
    AvatarURL    *string
    CreatedAt    time.Time
    UpdatedAt    time.Time

    // Relations
    Workspaces       []Workspace       `gorm:"foreignKey:OwnerID"`
    WorkspaceMembers []WorkspaceMember `gorm:"foreignKey:UserID"`
    CreatedPages     []Page            `gorm:"foreignKey:CreatedBy"`
    UpdatedPages     []Page            `gorm:"foreignKey:UpdatedBy"`
}
