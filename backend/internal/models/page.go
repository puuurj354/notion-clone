package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Page struct {
    ID          uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    WorkspaceID uuid.UUID      `gorm:"type:uuid;not null"`
    ParentID    *uuid.UUID     `gorm:"type:uuid"`
    Title       string         `gorm:"not null"`
    Content     datatypes.JSON `gorm:"type:jsonb"` // Simpan struktur Tiptap
    CreatedBy   uuid.UUID      `gorm:"type:uuid;not null"`
    UpdatedBy   uuid.UUID      `gorm:"type:uuid;not null"`
    CreatedAt   time.Time
    UpdatedAt   time.Time

    // Relations
    Workspace Workspace `gorm:"foreignKey:WorkspaceID"`
    Parent    *Page     `gorm:"foreignKey:ParentID"`
    Children  []Page    `gorm:"foreignKey:ParentID"`
    Creator   User      `gorm:"foreignKey:CreatedBy"`
    Updater   User      `gorm:"foreignKey:UpdatedBy"`
}
