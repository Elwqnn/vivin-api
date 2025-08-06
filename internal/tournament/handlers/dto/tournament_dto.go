package dto

import (
	"time"
	"vivin-api/pkg/models"
)

type CreateTournamentRequest struct {
	Name        string    `json:"name" validate:"required,min=3,max=100"`
	Description string    `json:"description" validate:"required,min=10,max=500"`
	StartDate   time.Time `json:"start_date" validate:"required,gt=now"`
	EndDate     time.Time `json:"end_date" validate:"required,gtfield=StartDate"`
	Location    Location  `json:"location" validate:"required"`
	EntryFee    float64   `json:"entry_fee" validate:"required,gte=0"`
	PrizePool   float64   `json:"prize_pool" validate:"required,gte=0"`
	MaxPlayers  int       `json:"max_players" validate:"required,gt=0"`
	MinPlayers  int       `json:"min_players" validate:"required,gt=0,ltefield=MaxPlayers"`
	Format      string    `json:"format" validate:"required,oneof=PLACEMENT_BASED RISK_REWARD"`
	GameMode    string    `json:"game_mode" validate:"required,oneof=DUO SQUAD"`
	RuleSet     string    `json:"rule_set" validate:"required"`

	// Prize Distribution
	FirstPlacePrice  float64 `json:"first_place_price" validate:"required_if=PrizePool|gt:0"`
	SecondPlacePrice float64 `json:"second_place_price" validate:"required_if=PrizePool|gt:0"`
	ThirdPlacePrice  float64 `json:"third_place_price" validate:"required_if=PrizePool|gt:0"`

	// Schedule
	CheckInStart time.Time `json:"check_in_start" validate:"required,ltfield=StartDate"`
	CheckInEnd   time.Time `json:"check_in_end" validate:"required,gtfield=CheckInStart,ltefield=StartDate"`

	// Optional fields
	DiscordChannelID string `json:"discord_channel_id" validate:"omitempty"`
	DiscordEventID   string `json:"discord_event_id" validate:"omitempty"`
	StreamURL        string `json:"stream_url" validate:"omitempty,url"`
}

type UpdateTournamentRequest struct {
	Name        string    `json:"name,omitempty" validate:"omitempty,min=3,max=100"`
	Description string    `json:"description,omitempty" validate:"omitempty,min=10,max=500"`
	StartDate   time.Time `json:"start_date,omitempty" validate:"omitempty,gt=now"`
	EndDate     time.Time `json:"end_date,omitempty" validate:"omitempty,gtfield=StartDate"`
	Location    Location  `json:"location,omitempty"`
	EntryFee    *float64  `json:"entry_fee,omitempty" validate:"omitempty,gte=0"`
	PrizePool   *float64  `json:"prize_pool,omitempty" validate:"omitempty,gte=0"`
	MaxPlayers  *int      `json:"max_players,omitempty" validate:"omitempty,gt=0"`
	MinPlayers  *int      `json:"min_players,omitempty" validate:"omitempty,gt=0"`
	Status      string    `json:"status,omitempty" validate:"omitempty,oneof=DRAFT OPEN IN_PLAY PAUSED COMPLETED CANCELLED"`
	RuleSet     string    `json:"rule_set,omitempty"`

	// Prize Distribution
	FirstPlacePrice  *float64 `json:"first_place_price,omitempty"`
	SecondPlacePrice *float64 `json:"second_place_price,omitempty"`
	ThirdPlacePrice  *float64 `json:"third_place_price,omitempty"`

	// Schedule
	CheckInStart *time.Time `json:"check_in_start,omitempty" validate:"omitempty,ltfield=StartDate"`
	CheckInEnd   *time.Time `json:"check_in_end,omitempty" validate:"omitempty,gtfield=CheckInStart,ltefield=StartDate"`

	// Optional fields
	DiscordChannelID string `json:"discord_channel_id,omitempty"`
	DiscordEventID   string `json:"discord_event_id,omitempty"`
	StreamURL        string `json:"stream_url,omitempty" validate:"omitempty,url"`
}

type Location struct {
	Online  bool   `json:"online" validate:"required"`
	Country string `json:"country,omitempty" validate:"required_if=Online false"`
	City    string `json:"city,omitempty" validate:"required_if=Online false"`
}

type TournamentResponse struct {
	Tournament models.Tournament `json:"tournament"`
}

type TournamentListResponse struct {
	Tournaments []models.Tournament `json:"tournaments"`
	Total       int64               `json:"total"`
	Page        int                 `json:"page"`
	Size        int                 `json:"size"`
}
