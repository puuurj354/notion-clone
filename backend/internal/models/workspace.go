package models

import (
	"time"

	"github.com/google/uuid"
)

type Workspace struct {
    ID        uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
    Name      string     `gorm:"not null" json:"name"`
    OwnerID   uuid.UUID  `gorm:"type:uuid;not null" json:"ownerId"`
    CreatedAt time.Time  `json:"createdAt"`
    UpdatedAt time.Time  `json:"updatedAt"`

    // Relations
    Owner     User              `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
    Members   []WorkspaceMember `gorm:"foreignKey:WorkspaceID" json:"members,omitempty"`
    Pages     []Page            `gorm:"foreignKey:WorkspaceID" json:"pages,omitempty"`
}
