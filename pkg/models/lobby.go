package models

import (
	"github.com/google/uuid"
)

type Lobby struct {
	BaseModel
	TournamentID uuid.UUID   `json:"tournament_id" validate:"required" gorm:"not null;index"`
	Players      []User      `json:"players" gorm:"many2many:lobby_players"`
	Status       LobbyStatus `json:"status" validate:"required" gorm:"not null;index;default:'WAITING'"`
	MaxPlayers   int         `json:"max_players" validate:"required,max=40" gorm:"not null"`
	TeamSize     int         `json:"team_size" validate:"required" gorm:"not null"`
}

// LobbyStatus represents the current state of a lobby
type LobbyStatus string

const (
	LobbyStatusWaiting LobbyStatus = "WAITING" // waiting for players to join
	LobbyStatusReady   LobbyStatus = "READY"   // ready to start
	LobbyStatusInPlay  LobbyStatus = "IN_PLAY" // currently playing
	LobbyStatusDone    LobbyStatus = "DONE"    // completed
)
