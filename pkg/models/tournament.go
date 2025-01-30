package models

import (
	"time"

	"github.com/google/uuid"
)

type Tournament struct {
	BaseModel
	Name        string           `json:"name" validate:"required,min=3,max=100" gorm:"not null;index"`
	Description string           `json:"description" validate:"required,min=10,max=500" gorm:"not null"`
	StartDate   time.Time        `json:"start_date" validate:"required" gorm:"not null;index"`
	EndDate     time.Time        `json:"end_date" validate:"required" gorm:"not null"`
	Location    Location         `json:"location" validate:"required" gorm:"not null"`
	EntryFee    float64          `json:"entry_fee" validate:"required" gorm:"not null"`
	PrizePool   float64          `json:"prize_pool" validate:"required,gte=0" gorm:"not null"`
	MaxPlayers  int              `json:"max_players" validate:"required" gorm:"not null"`
	MinPlayers  int              `json:"min_players" validate:"required" gorm:"not null"`
	Status      TournamentStatus `json:"status" validate:"required" gorm:"not null;index"`

	// Game Settings
	Format   TournamentFormat `json:"format" validate:"required,oneof=PLACEMENT_BASED RISK_REWARD" gorm:"not null;default:'PLACEMENT_BASED'"`
	GameMode GameMode         `json:"game_mode" validate:"required,oneof=DUO SQUAD" gorm:"not null"`
	RuleSet  string           `json:"rule_set"` // Description of the rules and settings more in detail

	// Prize Distribution (in percentages)
	FirstPlacePrice  float64 `json:"first_place_price" validate:"required_if=PrizePool|gt:0"`
	SecondPlacePrice float64 `json:"second_place_price" validate:"required_if=PrizePool|gt:0"`
	ThirdPlacePrice  float64 `json:"third_place_price" validate:"required_if=PrizePool|gt:0"`

	// Organization
	OrganizationID uuid.UUID    `json:"organization_id" gorm:"not null;index"`
	Organization   Organization `json:"organization" gorm:"foreignKey:OrganizationID"`
	Moderators     []User       `json:"moderators"`
	Players        []User       `json:"players"`

	// Lobbies
	Lobbies []Lobby `json:"lobbies" gorm:"foreignKey:TournamentID"`

	// Schedule
	CheckInStart time.Time `json:"check_in_start" validate:"required" gorm:"not null"`
	CheckInEnd   time.Time `json:"check_in_end" validate:"required" gorm:"not null"`

	// Communication
	DiscordChannelID string `json:"discord_channel_id"`
	DiscordEventID   string `json:"discord_event_id"`

	// Metadata
	StreamURL string `json:"stream_url"`
	Tags      []Tag  `json:"tags" gorm:"many2many:tournament_tags"`
}

// TournamentStatus represents the current state of a tournament
type TournamentStatus string

const (
	StatusDraft     TournamentStatus = "DRAFT"     // early state, not yet open for registration
	StatusOpen      TournamentStatus = "OPEN"      // open for registration
	StatusInPlay    TournamentStatus = "IN_PLAY"   // currently o`
	StatusPaused    TournamentStatus = "PAUSED"    // temporarily paused
	StatusCompleted TournamentStatus = "COMPLETED" // completed
	StatusCancelled TournamentStatus = "CANCELLED" // cancelled
)

// TournamentFormat represents the tournament format
type TournamentFormat string

const (
	FormatPlacementBased TournamentFormat = "PLACEMENT_BASED"
	FormatRiskReward     TournamentFormat = "RISK_REWARD"
)

// GameMode represents the game mode for a tournament
type GameMode string

const (
	ModeDuo   GameMode = "DUO"
	ModeSquad GameMode = "SQUAD"
)

type Location struct {
	Online  bool   `json:"online" validate:"required" gorm:"not null"`
	Country string `json:"country,omitempty"`
	City    string `json:"city,omitempty"`
}

type Tag struct {
	BaseModel
	Name string `json:"name" validate:"required" gorm:"not null"`
}
