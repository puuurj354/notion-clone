package models

import (
	"time"

	"github.com/google/uuid"
)

type WorkspaceMemberRole string

const (
    RoleOwner  WorkspaceMemberRole = "owner"
    RoleEditor WorkspaceMemberRole = "editor"
    RoleViewer WorkspaceMemberRole = "viewer"
)

type WorkspaceMember struct {
    ID           uuid.UUID            `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    WorkspaceID  uuid.UUID            `gorm:"type:uuid;not null"`
    UserID       uuid.UUID            `gorm:"type:uuid;not null"`
    Role         WorkspaceMemberRole  `gorm:"type:varchar(20);default:'viewer'"`
    JoinedAt     time.Time

    // Relations
    Workspace    Workspace `gorm:"foreignKey:WorkspaceID"`
    User         User      `gorm:"foreignKey:UserID"`
}
