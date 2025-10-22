package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Page struct {
    ID          uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
    WorkspaceID uuid.UUID      `gorm:"type:uuid;not null" json:"workspaceId"`
    ParentID    *uuid.UUID     `gorm:"type:uuid" json:"parentId,omitempty"`
    Title       string         `gorm:"not null" json:"title"`
    Content     datatypes.JSON `gorm:"type:jsonb" json:"content"`
    CreatedBy   uuid.UUID      `gorm:"type:uuid;not null" json:"createdBy"`
    UpdatedBy   uuid.UUID      `gorm:"type:uuid;not null" json:"updatedBy"`
    CreatedAt   time.Time      `json:"createdAt"`
    UpdatedAt   time.Time      `json:"updatedAt"`

    // Relations
    Workspace Workspace `gorm:"foreignKey:WorkspaceID" json:"workspace,omitempty"`
    Parent    *Page     `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
    Children  []Page    `gorm:"foreignKey:ParentID" json:"children,omitempty"`
    Creator   User      `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
    Updater   User      `gorm:"foreignKey:UpdatedBy" json:"updater,omitempty"`
}
