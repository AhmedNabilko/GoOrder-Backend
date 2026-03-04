package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/auth/dto"
	"github.com/robaa12/goorder-backend/internal/modules/auth/service"
)

// OAuthHandler handles HTTP requests for OAuth2 flows
type OAuthHandler struct {
	oauthService *service.OAuthService
}

// NewOAuthHandler creates a new OAuth handler
func NewOAuthHandler(oauthService *service.OAuthService) *OAuthHandler {
	return &OAuthHandler{oauthService: oauthService}
}

// GoogleAuth godoc
// @Summary Initiate Google OAuth2 login
// @Description Redirects the client to the Google authorization page
// @Tags oauth
// @Produce json
// @Success 302 "Redirect to Google"
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/oauth/google [get]
func (h *OAuthHandler) GoogleAuth(c *fiber.Ctx) error {
	return h.initiateOAuth(c, "google")
}

// GoogleCallback godoc
// @Summary Handle Google OAuth2 callback
// @Description Exchanges the authorization code for tokens and returns JWT tokens
// @Tags oauth
// @Produce json
// @Param code query string true "Authorization code from Google"
// @Param state query string true "State token for CSRF protection"
// @Success 200 {object} responses.Response{data=dto.AuthResponse}
// @Failure 400 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/oauth/google/callback [get]
func (h *OAuthHandler) GoogleCallback(c *fiber.Ctx) error {
	return h.handleCallback(c, "google")
}

// FacebookAuth godoc
// @Summary Initiate Facebook OAuth2 login
// @Description Redirects the client to the Facebook authorization page
// @Tags oauth
// @Produce json
// @Success 302 "Redirect to Facebook"
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/oauth/facebook [get]
func (h *OAuthHandler) FacebookAuth(c *fiber.Ctx) error {
	return h.initiateOAuth(c, "facebook")
}

// FacebookCallback godoc
// @Summary Handle Facebook OAuth2 callback
// @Description Exchanges the authorization code for tokens and returns JWT tokens
// @Tags oauth
// @Produce json
// @Param code query string true "Authorization code from Facebook"
// @Param state query string true "State token for CSRF protection"
// @Success 200 {object} responses.Response{data=dto.AuthResponse}
// @Failure 400 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/oauth/facebook/callback [get]
func (h *OAuthHandler) FacebookCallback(c *fiber.Ctx) error {
	return h.handleCallback(c, "facebook")
}

// LinkProvider godoc
// @Summary Link an OAuth provider to the current account
// @Description Links a Google or Facebook account to an already-authenticated user
// @Tags oauth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.OAuthLinkRequest true "Provider and authorization code"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 409 {object} responses.Response
// @Failure 422 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/auth/oauth/link [post]
func (h *OAuthHandler) LinkProvider(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	var req dto.OAuthLinkRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	if err := h.oauthService.LinkProvider(userID, &req); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to link OAuth provider", err), lang)
	}

	return responses.OK(c, "OAuth provider linked successfully", nil)
}

// --- shared helpers ---

func (h *OAuthHandler) initiateOAuth(c *fiber.Ctx, provider string) error {
	lang := getLang(c)
	authURL, _, err := h.oauthService.GetAuthorizationURL(provider)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to initiate OAuth flow", err), lang)
	}
	return c.Redirect(authURL, fiber.StatusTemporaryRedirect)
}

func (h *OAuthHandler) handleCallback(c *fiber.Ctx, provider string) error {
	lang := getLang(c)
	// The provider sends ?error= when the user denies access or something goes wrong.
	if errParam := c.Query("error"); errParam != "" {
		errDesc := c.Query("error_description")
		if errDesc == "" {
			errDesc = errParam
		}
		return responses.I18nError(c, errors.BadRequest("OAuth authorization denied: "+errDesc, nil), lang)
	}

	var req dto.OAuthCallbackRequest
	if err := c.QueryParser(&req); err != nil {
		return responses.I18nError(c, errors.BadRequest("Invalid callback parameters", err), lang)
	}
	if req.Code == "" || req.State == "" {
		return responses.I18nError(c, errors.BadRequest("Missing code or state parameter", nil), lang)
	}

	result, err := h.oauthService.HandleCallback(provider, req.Code, req.State)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("OAuth callback failed", err), lang)
	}

	return responses.OK(c, "OAuth login successful", result)
}
