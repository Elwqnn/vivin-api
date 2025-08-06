package models

import (
	"time"

	"github.com/google/uuid"
)

type Tournament struct {
	BaseModel
	Name        string           `json:"name" gorm:"not null;index"`
	Description string           `json:"description" gorm:"not null"`
	StartDate   time.Time        `json:"start_date" gorm:"not null;index"`
	EndDate     time.Time        `json:"end_date" gorm:"not null"`
	Location    Location         `json:"location" gorm:"embedded"`
	EntryFee    float64          `json:"entry_fee" gorm:"not null"`
	PrizePool   float64          `json:"prize_pool" gorm:"not null"`
	MaxPlayers  int              `json:"max_players" gorm:"not null"`
	MinPlayers  int              `json:"min_players" gorm:"not null"`
	Status      TournamentStatus `json:"status" gorm:"not null;index;default:'DRAFT'"`
	Format      TournamentFormat `json:"format" gorm:"not null;default:'PLACEMENT_BASED'"`
	GameMode    GameMode         `json:"game_mode" gorm:"not null"`
	RuleSet     string           `json:"rule_set"`

	// Prize Distribution
	FirstPlacePrice  float64 `json:"first_place_price"`
	SecondPlacePrice float64 `json:"second_place_price"`
	ThirdPlacePrice  float64 `json:"third_place_price"`

	// Relations
	OrganizationID uuid.UUID    `json:"organization_id" gorm:"not null;index"`
	Organization   Organization `json:"organization" gorm:"foreignKey:OrganizationID"`
	Moderators     []User       `json:"moderators" gorm:"many2many:tournament_moderators;"`
	Players        []User       `json:"players" gorm:"many2many:tournament_players;"`
	Lobbies        []Lobby      `json:"lobbies" gorm:"foreignKey:TournamentID"`

	// Schedule
	CheckInStart time.Time `json:"check_in_start" gorm:"not null"`
	CheckInEnd   time.Time `json:"check_in_end" gorm:"not null"`

	// Communication
	DiscordChannelID string `json:"discord_channel_id"`
	DiscordEventID   string `json:"discord_event_id"`
	StreamURL        string `json:"stream_url"`
}

// TournamentStatus represents the current state of a tournament
type TournamentStatus string

const (
	StatusDraft     TournamentStatus = "DRAFT"     // early state, not yet open for registration
	StatusOpen      TournamentStatus = "OPEN"      // open for registration
	StatusInPlay    TournamentStatus = "IN_PLAY"   // currently ongoing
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
