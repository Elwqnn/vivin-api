package models

import (
	"github.com/google/uuid"
)

type Organization struct {
	BaseModel
	Name        string       `json:"name" gorm:"unique;not null;index"`
	Description string       `json:"description" gorm:"not null"`
	Location    string       `json:"location"`
	Website     string       `json:"website"`
	Email       string       `json:"email" gorm:"unique;not null"`
	OwnerID     uuid.UUID    `json:"owner_id" gorm:"not null;index"`
	Owner       User         `json:"owner" gorm:"foreignKey:OwnerID"`
	Verified    bool         `json:"verified" gorm:"default:false"`
	Users       []User       `json:"users" gorm:"many2many:organization_users;"`
	Tournaments []Tournament `json:"tournaments" gorm:"foreignKey:OrganizationID"`
}
