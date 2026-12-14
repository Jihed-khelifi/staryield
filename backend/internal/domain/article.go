package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SiteArticle stores plain text only. Public responses project one locale.
type SiteArticle struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Slug      string         `json:"slug"`
	Category  string         `json:"category"`
	Author    string         `json:"author"`
	CoverURL  string         `json:"cover_url"`
	CoverAlt  L10n           `gorm:"type:jsonb" json:"cover_alt"`
	PublishAt *time.Time     `json:"publish_at"`
	Title     L10n           `gorm:"type:jsonb" json:"title"`
	Summary   L10n           `gorm:"type:jsonb" json:"summary"`
	Body      L10n           `gorm:"type:jsonb" json:"body,omitempty"`
	Published bool           `json:"published"`
	Version   int            `json:"version"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-"`
}
