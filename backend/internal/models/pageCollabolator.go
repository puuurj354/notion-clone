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
    ID        uuid.UUID            `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
    PageID    uuid.UUID            `gorm:"type:uuid;not null" json:"pageId"`
    UserID    uuid.UUID            `gorm:"type:uuid;not null" json:"userId"`
    Role      PageCollaboratorRole `gorm:"type:varchar(20);default:'viewer'" json:"role"`
    CreatedAt time.Time            `json:"createdAt"`

    // Relations
    Page Page `gorm:"foreignKey:PageID" json:"page,omitempty"`
    User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
