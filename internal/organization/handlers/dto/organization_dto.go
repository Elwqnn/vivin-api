package dto

import (
	"vivin-api/pkg/models"
)

type CreateOrganizationRequest struct {
    Name        string `json:"name" validate:"required,min=3,max=100"`
    Description string `json:"description" validate:"required,min=10,max=500"`
    Location    string `json:"location" validate:"required"`
    Website     string `json:"website" validate:"omitempty,url"`
    Email       string `json:"email" validate:"required,email"`
}

type UpdateOrganizationRequest struct {
    Name        string `json:"name,omitempty" validate:"omitempty,min=3,max=100"`
    Description string `json:"description,omitempty" validate:"omitempty,min=10,max=500"`
    Location    string `json:"location,omitempty"`
    Website     string `json:"website,omitempty" validate:"omitempty,url"`
    Email       string `json:"email,omitempty" validate:"omitempty,email"`
}

type OrganizationResponse struct {
    Organization models.Organization `json:"organization"`
}