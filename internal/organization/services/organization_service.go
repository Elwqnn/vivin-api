package service

import (
	"context"
	"errors"
	"vivin-api/internal/organization/repositories"
	"vivin-api/pkg/models"

	"github.com/google/uuid"
)

type OrganizationService interface {
	Create(ctx context.Context, org *models.Organization) error
	GetAll(ctx context.Context) ([]models.Organization, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Organization, error)
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]models.Organization, error)
	Update(ctx context.Context, org *models.Organization) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddUser(ctx context.Context, orgID uuid.UUID, userID uuid.UUID) error
	RemoveUser(ctx context.Context, orgID uuid.UUID, userID uuid.UUID) error
	Verify(ctx context.Context, id uuid.UUID) error
}

type organizationService struct {
	orgRepo repository.OrganizationRepository
}

func NewOrganizationService(orgRepo repository.OrganizationRepository) OrganizationService {
	return &organizationService{orgRepo: orgRepo}
}

func (s *organizationService) Create(ctx context.Context, org *models.Organization) error {
	return s.orgRepo.Create(ctx, org)
}

func (s *organizationService) GetAll(ctx context.Context) ([]models.Organization, error) {
	return s.orgRepo.FindAll(ctx)
}

func (s *organizationService) GetByID(ctx context.Context, id uuid.UUID) (*models.Organization, error) {
	return s.orgRepo.FindByID(ctx, id)
}

func (s *organizationService) GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]models.Organization, error) {
	return s.orgRepo.FindByOwnerID(ctx, ownerID)
}

func (s *organizationService) Update(ctx context.Context, org *models.Organization) error {
	if _, err := s.GetByID(ctx, org.ID); err != nil {
		return errors.New("organization not found")
	}
	return s.orgRepo.Update(ctx, org)
}

func (s *organizationService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.orgRepo.Delete(ctx, id)
}

func (s *organizationService) AddUser(ctx context.Context, orgID uuid.UUID, userID uuid.UUID) error {
	return s.orgRepo.AddUser(ctx, orgID, userID)
}

func (s *organizationService) RemoveUser(ctx context.Context, orgID uuid.UUID, userID uuid.UUID) error {
	return s.orgRepo.RemoveUser(ctx, orgID, userID)
}

func (s *organizationService) Verify(ctx context.Context, id uuid.UUID) error {
	return s.orgRepo.Verify(ctx, id)
}