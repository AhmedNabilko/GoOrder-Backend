package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	driverDto "github.com/robaa12/goorder-backend/internal/modules/driver/dto"
	"github.com/robaa12/goorder-backend/internal/modules/driver/models"
	"github.com/robaa12/goorder-backend/internal/modules/driver/repository"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	userRepo "github.com/robaa12/goorder-backend/internal/modules/user/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/hash"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// PublicDriverHandler handles public driver registration
type PublicDriverHandler struct {
	userRepo   *userRepo.UserRepository
	driverRepo repository.DriverRepository
}

// NewPublicDriverHandler creates a new PublicDriverHandler
func NewPublicDriverHandler(userRepo *userRepo.UserRepository, driverRepo repository.DriverRepository) *PublicDriverHandler {
	return &PublicDriverHandler{userRepo: userRepo, driverRepo: driverRepo}
}

// Register godoc
// @Summary Register a driver (public)
// @Description Register a new driver account. By default this endpoint does not send verification codes — it creates an active driver account immediately.
// @ID           driver-register
// @Tags         driver
// @Accept       json
// @Produce      json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body driverDto.RegisterRequest true "Driver registration details"
// @Success 201 {object} responses.Response{data=driverDto.RegisterResponse} "Driver registered successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 409 {object} responses.ErrorResponse "Email or phone already exists"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/drivers/register [post]
func (h *PublicDriverHandler) Register(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	var req driverDto.RegisterRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	// Check uniqueness
	exists, err := h.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return responses.I18nError(c, apperrors.InternalServerError("Failed to check email existence", err), lang)
	}
	if exists && req.Email != "" {
		return responses.I18nError(c, apperrors.ErrEmailAlreadyExists, lang)
	}

	exists, err = h.userRepo.ExistsByPhone(req.Phone)
	if err != nil {
		return responses.I18nError(c, apperrors.InternalServerError("Failed to check phone existence", err), lang)
	}
	if exists && req.Phone != "" {
		return responses.I18nError(c, apperrors.ErrPhoneAlreadyExists, lang)
	}

	// Hash password
	hashed, err := hash.HashPassword(req.Password)
	if err != nil {
		return responses.I18nError(c, apperrors.InternalServerError("Failed to hash password", err), lang)
	}

	// Create user as driver (active)
	user := &userModels.User{
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: hashed,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         userModels.RoleDriver,
		Status:       userModels.StatusActive,
		Provider:     userModels.ProviderLocal,
		Language:     req.Language,
	}

	if user.Language == "" {
		user.Language = "en"
	}

	// Ensure ID is generated consistently (optional) — Create will set ID but set here to use it for profile creation
	user.ID = uuid.New()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	if err := h.userRepo.Create(user); err != nil {
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create user", err), lang)
	}

	// Create an initial driver profile so the driver can be managed later.
	// Do NOT require profile completeness here. We set availability to "offline" by default.
	profile := &models.DriverProfile{
		UserID:             user.ID,
		AvailabilityStatus: models.StatusOffline,
	}
	// Upsert will create the profile
	if err := h.driverRepo.Upsert(c.Context(), profile); err != nil {
		// Return internal error if profile creation fails
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create driver profile", err), lang)
	}

	return responses.Created(c, i18n.T(lang, "driver.register_success"), &driverDto.RegisterResponse{
		Message: "Driver registered successfully",
		User:    user.ToPublic(),
	})
}
