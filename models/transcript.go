package models

import (
	"time"

	"gorm.io/datatypes"
)

type Transcript struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	VideoID   uint      `gorm:"index;not null" json:"video_id"`
	Lang      string    `gorm:"index" json:"lang"`
	Name      string    `json:"name"` // Display name like "English" / "Auto-generated"
	// Segments are stored as JSONB: [{"tStartMs":123,"segText":"Hello","durMs":456}, ...]
	Segments datatypes.JSON `gorm:"type:jsonb" json:"segments"`
}
