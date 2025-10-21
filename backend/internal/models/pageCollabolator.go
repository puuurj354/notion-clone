package models

import (
	"time"

	"github.com/google/uuid"
)

type PageCollaboratorRole string

const (
    PageOwner  PageCollaboratorRole = "owner"
    PageEditor PageCollaboratorRole = "editor"
    PageViewer PageCollaboratorRole = "viewer"
)

type PageCollaborator struct {
    ID        uuid.UUID            `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    PageID    uuid.UUID            `gorm:"type:uuid;not null"`
    UserID    uuid.UUID            `gorm:"type:uuid;not null"`
    Role      PageCollaboratorRole `gorm:"type:varchar(20);default:'viewer'"`
    CreatedAt time.Time

    // Relations
    Page Page `gorm:"foreignKey:PageID"`
    User User `gorm:"foreignKey:UserID"`
}
