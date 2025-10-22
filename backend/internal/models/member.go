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
    ID           uuid.UUID            `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
    WorkspaceID  uuid.UUID            `gorm:"type:uuid;not null" json:"workspaceId"`
    UserID       uuid.UUID            `gorm:"type:uuid;not null" json:"userId"`
    Role         WorkspaceMemberRole  `gorm:"type:varchar(20);default:'viewer'" json:"role"`
    JoinedAt     time.Time            `json:"joinedAt"`

    // Relations
    Workspace    Workspace `gorm:"foreignKey:WorkspaceID" json:"workspace,omitempty"`
    User         User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
