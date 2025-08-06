package handlers

import (
	"vivin-api/internal/organization/handlers/dto"
	"vivin-api/internal/organization/repositories"
	"vivin-api/internal/organization/services"
	"vivin-api/pkg/models"
	"vivin-api/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrganizationHandler struct {
	orgService service.OrganizationService
}

func NewOrganizationHandler(orgService service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{orgService: orgService}
}

func InitOrganizationHandler(db *gorm.DB) *OrganizationHandler {
	orgRepo := repository.NewOrganizationRepository(db)
	orgService := service.NewOrganizationService(orgRepo)
	return NewOrganizationHandler(orgService)
}

func (h *OrganizationHandler) Create(c *fiber.Ctx) error {
	req := c.Locals("payload").(*dto.CreateOrganizationRequest)
	userID := c.Locals("user_id").(string)

	userIDParsed, err := uuid.Parse(userID)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid user ID")
	}

	org := &models.Organization{
		Name:        req.Name,
		Description: req.Description,
		Location:    req.Location,
		Website:     req.Website,
		Email:       req.Email,
		OwnerID:     userIDParsed,
	}

	if err := h.orgService.Create(c.Context(), org); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.Success(c, org)
}

func (h *OrganizationHandler) GetAll(c *fiber.Ctx) error {
	orgs, err := h.orgService.GetAll(c.Context())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.Success(c, orgs)
}

func (h *OrganizationHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	idParsed, err := uuid.Parse(id)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid organization ID")
	}

	org, err := h.orgService.GetByID(c.Context(), idParsed)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}

	return response.Success(c, org)
}

func (h *OrganizationHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	idParsed, err := uuid.Parse(id)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid organization ID")
	}

	req := c.Locals("payload").(*dto.UpdateOrganizationRequest)
	org, err := h.orgService.GetByID(c.Context(), idParsed)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}

	if req.Name != "" {
		org.Name = req.Name
	}
	if req.Description != "" {
		org.Description = req.Description
	}
	if req.Location != "" {
		org.Location = req.Location
	}
	if req.Website != "" {
		org.Website = req.Website
	}
	if req.Email != "" {
		org.Email = req.Email
	}

	if err := h.orgService.Update(c.Context(), org); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.Success(c, org)
}

func (h *OrganizationHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	idParsed, err := uuid.Parse(id)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid organization ID")
	}

	if err := h.orgService.Delete(c.Context(), idParsed); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.Success(c, nil)
}

func (h *OrganizationHandler) AddUser(c *fiber.Ctx) error {
	orgID := c.Params("id")
	userID := c.Params("userId")

	orgIDParsed, err := uuid.Parse(orgID)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid organization ID")
	}

	userIDParsed, err := uuid.Parse(userID)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid user ID")
	}

	if err := h.orgService.AddUser(c.Context(), orgIDParsed, userIDParsed); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.Success(c, nil)
}

func (h *OrganizationHandler) RemoveUser(c *fiber.Ctx) error {
	orgID := c.Params("id")
	userID := c.Params("userId")

	orgIDParsed, err := uuid.Parse(orgID)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid organization ID")
	}

	userIDParsed, err := uuid.Parse(userID)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid user ID")
	}

	if err := h.orgService.RemoveUser(c.Context(), orgIDParsed, userIDParsed); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.Success(c, nil)
}

func (h *OrganizationHandler) Verify(c *fiber.Ctx) error {
	orgID := c.Params("id")
	orgIDParsed, err := uuid.Parse(orgID)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid organization ID")
	}

	if err := h.orgService.Verify(c.Context(), orgIDParsed); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.Success(c, nil)
}