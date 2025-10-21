package models

import (
	"time"

	"github.com/google/uuid"
)

type Workspace struct {
    ID        uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    Name      string     `gorm:"not null"`
    OwnerID   uuid.UUID  `gorm:"type:uuid;not null"`
    CreatedAt time.Time
    UpdatedAt time.Time

    // Relations
    Owner     User              `gorm:"foreignKey:OwnerID"`
    Members   []WorkspaceMember `gorm:"foreignKey:WorkspaceID"`
    Pages     []Page            `gorm:"foreignKey:WorkspaceID"`
}
