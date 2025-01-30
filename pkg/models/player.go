package models

import (
	"github.com/google/uuid"
)

type Player struct {
	BaseModel
	UserID uuid.UUID `json:"user_id" gorm:"unique;not null;index"`
	User   User      `json:"-" gorm:"foreignKey:UserID"`

	// Game Account Details
	GameUsername string `json:"game_username" gorm:"unique;index"`
	Region       string `json:"region" gorm:"index"`

	// Game Statistics
	PeakElo        int      `json:"peak_elo"`
	CurrentElo     int      `json:"current_elo" gorm:"not null;index"`
	MainCharacters []string `json:"main_characters" gorm:"type:text[]"`
	TotalWins      int      `json:"total_wins" gorm:"not null;default:0"`
	TotalMatches   int      `json:"total_matches" gorm:"not null;default:0"`
	WinRate        float64  `json:"win_rate" gorm:"not null;default:0.0"`
}
