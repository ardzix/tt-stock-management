package company_invitation

import (
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CompanyInvitationHandler struct {
	service *CompanyInvitationService
}

func NewCompanyInvitationHandler() *CompanyInvitationHandler {
	return &CompanyInvitationHandler{
		service: NewCompanyInvitationService(),
	}
}

// CreateInvitation godoc
// @Summary Create company invitation
// @Description Invite a user to join your company by email
// @Tags Company Invitations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateInvitationRequest true "Invitation details"
// @Success 201 {object} helper.Response{data=InvitationResponse}
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /v1/invitations [post]
func (h *CompanyInvitationHandler) CreateInvitation(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(model.User)
	companyID, err := helper.GetCompanyIDFromFiberContext(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Company ID not found in context",
		})
	}

	var req CreateInvitationRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Invalid request body",
		})
	}

	validate := validator.New()
	if err := validate.Struct(&req); err != nil {
		errorBag := helper.GetErrorValidation(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: helper.FormatValidationError(err),
			Error:   errorBag,
		})
	}

	invitation, err := h.service.CreateInvitation(ctx.Context(), &req, user.ID, companyID)
	if err != nil {
		if err.Error() == "you don't have access to this company" {
			return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
				Code:    fiber.StatusForbidden,
				Success: false,
				Message: err.Error(),
			})
		}

		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(helper.Response{
		Code:    fiber.StatusCreated,
		Success: true,
		Message: "Invitation created successfully",
		Data:    invitation,
	})
}

// GetMyInvitations godoc
// @Summary Get my invitations
// @Description Get all pending invitations for the authenticated user
// @Tags Company Invitations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} helper.Response{data=InvitationsListResponse}
// @Failure 401 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /v1/invitations/my [get]
func (h *CompanyInvitationHandler) GetMyInvitations(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(model.User)

	invitations, err := h.service.GetMyInvitations(ctx.Context(), user.Email)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Failed to get invitations",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Invitations retrieved successfully",
		Data:    invitations,
	})
}

// GetCompanyInvitations godoc
// @Summary Get company invitations
// @Description Get all invitations for the current company
// @Tags Company Invitations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by status (PENDING, ACCEPTED, EXPIRED, CANCELLED)"
// @Success 200 {object} helper.Response{data=InvitationsListResponse}
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /v1/invitations [get]
func (h *CompanyInvitationHandler) GetCompanyInvitations(ctx *fiber.Ctx) error {
	companyID, err := helper.GetCompanyIDFromFiberContext(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Company ID not found in context",
		})
	}

	status := ctx.Query("status", "")

	invitations, err := h.service.GetCompanyInvitations(ctx.Context(), companyID, status)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(helper.Response{
			Code:    fiber.StatusInternalServerError,
			Success: false,
			Message: "Failed to get invitations",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Invitations retrieved successfully",
		Data:    invitations,
	})
}

// AcceptInvitation godoc
// @Summary Accept invitation
// @Description Accept a company invitation using the invitation token
// @Tags Company Invitations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body AcceptInvitationRequest true "Invitation token"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /v1/invitations/accept [post]
func (h *CompanyInvitationHandler) AcceptInvitation(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(model.User)

	var req AcceptInvitationRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Invalid request body",
		})
	}

	validate := validator.New()
	if err := validate.Struct(&req); err != nil {
		errorBag := helper.GetErrorValidation(err)
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: helper.FormatValidationError(err),
			Error:   errorBag,
		})
	}

	if err := h.service.AcceptInvitation(ctx.Context(), req.Token, user.ID); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Invitation accepted successfully. You can now switch to this company.",
	})
}

// CancelInvitation godoc
// @Summary Cancel invitation
// @Description Cancel a pending company invitation
// @Tags Company Invitations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Invitation ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 401 {object} helper.Response
// @Failure 403 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /v1/invitations/{id}/cancel [post]
func (h *CompanyInvitationHandler) CancelInvitation(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(model.User)
	companyID, err := helper.GetCompanyIDFromFiberContext(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Company ID not found in context",
		})
	}

	invitationID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: "Invalid invitation ID",
		})
	}

	if err := h.service.CancelInvitation(ctx.Context(), invitationID, user.ID, companyID); err != nil {
		if err.Error() == "you don't have access to this company" ||
			err.Error() == "invitation does not belong to your company" {
			return ctx.Status(fiber.StatusForbidden).JSON(helper.Response{
				Code:    fiber.StatusForbidden,
				Success: false,
				Message: err.Error(),
			})
		}

		return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
			Code:    fiber.StatusBadRequest,
			Success: false,
			Message: err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(helper.Response{
		Code:    fiber.StatusOK,
		Success: true,
		Message: "Invitation cancelled successfully",
	})
}

