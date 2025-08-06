package repository

import (
	"context"
	"fmt"
	"vivin-api/pkg/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrganizationRepository interface {
	Create(ctx context.Context, org *models.Organization) error
	FindAll(ctx context.Context) ([]models.Organization, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Organization, error)
	FindByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]models.Organization, error)
	Update(ctx context.Context, org *models.Organization) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddUser(ctx context.Context, orgID uuid.UUID, userID uuid.UUID) error
	RemoveUser(ctx context.Context, orgID uuid.UUID, userID uuid.UUID) error
	Verify(ctx context.Context, id uuid.UUID) error
}

type organizationRepository struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) OrganizationRepository {
	return &organizationRepository{db: db}
}

// Implement all interface methods here...
func (r *organizationRepository) Create(ctx context.Context, org *models.Organization) error {
	return r.db.WithContext(ctx).Create(org).Error
}

func (r *organizationRepository) FindAll(ctx context.Context) ([]models.Organization, error) {
	var orgs []models.Organization
	err := r.db.WithContext(ctx).Preload("Owner").Find(&orgs).Error
	return orgs, err
}

func (r *organizationRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Organization, error) {
	var org models.Organization
	err := r.db.WithContext(ctx).
		Preload("Owner").
		Preload("Users").
		Preload("Tournaments").
		Where("id = ?", id).
		First(&org).Error
	return &org, err
}

func (r *organizationRepository) FindByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]models.Organization, error) {
	var orgs []models.Organization
	err := r.db.WithContext(ctx).
		Preload("Owner").
		Preload("Users").
		Preload("Tournaments").
		Where("owner_id = ?", ownerID).
		Find(&orgs).Error
	return orgs, err
}

func (r *organizationRepository) Update(ctx context.Context, org *models.Organization) error {
	return r.db.WithContext(ctx).Save(org).Error
}

func (r *organizationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Organization{}).Error
}

func (r *organizationRepository) AddUser(ctx context.Context, orgID uuid.UUID, userID uuid.UUID) error {
	var org models.Organization
	if err := r.db.WithContext(ctx).First(&org, orgID).Error; err != nil {
		return fmt.Errorf("organization not found: %w", err)
	}

	var user models.User
	if err := r.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	return r.db.WithContext(ctx).
		Model(&org).
		Association("Users").
		Append(&user)
}

func (r *organizationRepository) RemoveUser(ctx context.Context, orgID uuid.UUID, userID uuid.UUID) error {
	var org models.Organization
	if err := r.db.WithContext(ctx).First(&org, orgID).Error; err != nil {
		return fmt.Errorf("organization not found: %w", err)
	}

	var user models.User
	if err := r.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	return r.db.WithContext(ctx).
		Model(&org).
		Association("Users").
		Delete(&user)
}

func (r *organizationRepository) Verify(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.Organization{}).
		Where("id = ?", id).
		Update("verified", true).Error
}
