package models

import (
	"time"
)

type Video struct {
	ID          uint         `gorm:"primary_key" json:"id"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	YouTubeID   string       `gorm:"index;not null" json:"youtube_id"`
	URL         string       `gorm:"not null" json:"url"`
	Title       string       `json:"title"`
	Channel     string       `json:"channel"`
	Duration    int64        `json:"duration"`
	HasCaptions bool         `json:"has_captions"`
	Transcripts []Transcript `gorm:"constraint:OnDelete:CASCADE" json:"transcripts"`
}
