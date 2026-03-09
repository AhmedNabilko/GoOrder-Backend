package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/user/dto"
	"github.com/robaa12/goorder-backend/internal/modules/user/service"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	result, err := h.userService.GetProfile(userID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get profile", err), lang)
	}

	return responses.OK(c, "Profile retrieved successfully", result)
}

func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	var req dto.UpdateProfileRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.UpdateProfile(userID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to update profile", err), lang)
	}

	return responses.OK(c, "Profile updated successfully", result)
}

func (h *UserHandler) UploadAvatar(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	header, err := c.FormFile("avatar")
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Avatar file is required", err), lang)
	}

	file, err := header.Open()
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid avatar file", err), lang)
	}
	defer func() {
		_ = file.Close()
	}()

	avatarURL, err := h.userService.UploadAvatar(userID, file, header)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to upload avatar", err), lang)
	}

	return responses.OK(c, "Avatar uploaded successfully", fiber.Map{"avatar": avatarURL})
}

func (h *UserHandler) DeleteAvatar(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	if err := h.userService.DeleteAvatar(userID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to delete avatar", err), lang)
	}

	return responses.OK(c, "Avatar deleted successfully", nil)
}

func (h *UserHandler) CreateAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	var req dto.CreateAddressRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.CreateAddress(userID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to create address", err), lang)
	}

	return responses.Created(c, "Address created successfully", result)
}

func (h *UserHandler) GetAddresses(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	result, err := h.userService.GetAddresses(userID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get addresses", err), lang)
	}

	return responses.OK(c, "Addresses retrieved successfully", result)
}

func (h *UserHandler) GetAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	addressID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid address ID", err), lang)
	}

	result, err := h.userService.GetAddress(userID, addressID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to get address", err), lang)
	}

	return responses.OK(c, "Address retrieved successfully", result)
}

func (h *UserHandler) UpdateAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	addressID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid address ID", err), lang)
	}

	var req dto.UpdateAddressRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.UpdateAddress(userID, addressID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to update address", err), lang)
	}

	return responses.OK(c, "Address updated successfully", result)
}

func (h *UserHandler) DeleteAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	addressID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid address ID", err), lang)
	}

	if err := h.userService.DeleteAddress(userID, addressID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to delete address", err), lang)
	}

	return responses.OK(c, "Address deleted successfully", nil)
}

func (h *UserHandler) SetDefaultAddress(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	addressID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid address ID", err), lang)
	}

	if err := h.userService.SetDefaultAddress(userID, addressID); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to set default address", err), lang)
	}

	return responses.OK(c, "Default address set successfully", nil)
}

// UpgradeUserRole godoc
// @Summary      Upgrade a user's role (admin only)
// @Description  Upgrades a customer to driver or store_owner. Returns fresh tokens for the upgraded user.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path     string                  true  "User ID"
// @Param        request body dto.UpgradeRoleRequest   true  "New role"
// @Success      200  {object} responses.Response{data=dto.RoleUpgradeResponse}
// @Failure      400  {object} responses.Response
// @Failure      401  {object} responses.Response
// @Failure      403  {object} responses.Response
// @Failure      404  {object} responses.Response
// @Failure      500  {object} responses.Response
// @Router       /api/v1/users/{id}/role [patch]
func (h *UserHandler) UpgradeUserRole(c *fiber.Ctx) error {
	lang := getLang(c)

	targetUserID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid user ID", err), lang)
	}

	var req dto.UpgradeRoleRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.userService.UpgradeUserRole(targetUserID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to upgrade user role", err), lang)
	}

	return responses.OK(c, "User role upgraded successfully", result)
}

func getLang(c *fiber.Ctx) string {
	return contextutil.GetLang(c)
}

func getUserIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	return contextutil.GetUserID(c)
}
