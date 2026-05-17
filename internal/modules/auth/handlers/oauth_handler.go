package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/auth/dto"
	"github.com/robaa12/goorder-backend/internal/modules/auth/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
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
// @Description Redirects the client to Google's authorization page for OAuth2 login. Returns a 302 redirect with the Google consent screen URL.
// @ID           google-auth
// @Tags oauth
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 302 "Redirect to Google consent screen"
// @Failure 500 {object} responses.ErrorResponse "Failed to initiate OAuth flow"
// @Router /api/v1/auth/oauth/google [get]
func (h *OAuthHandler) GoogleAuth(c *fiber.Ctx) error {
	return h.initiateOAuth(c, "google")
}

// GoogleCallback godoc
// @Summary Handle Google OAuth2 callback
// @Description Exchanges the authorization code from Google for user information and creates or updates the user account. Returns JWT access and refresh tokens along with the user profile.
// @ID           google-callback
// @Tags oauth
// @Produce json
// @Param code query string true "Authorization code from Google"
// @Param state query string true "State token for CSRF protection"
// @Success 200 {object} responses.Response{data=dto.AuthResponse} "OAuth login successful"
// @Failure 400 {object} responses.ErrorResponse "Invalid or missing code/state parameters"
// @Failure 500 {object} responses.ErrorResponse "OAuth callback processing failed"
// @Router /api/v1/auth/oauth/google/callback [get]
func (h *OAuthHandler) GoogleCallback(c *fiber.Ctx) error {
	return h.handleCallback(c, "google")
}

// FacebookAuth godoc
// @Summary Initiate Facebook OAuth2 login
// @Description Redirects the client to Facebook's authorization page for OAuth2 login. Returns a 302 redirect with the Facebook consent screen URL.
// @ID           facebook-auth
// @Tags oauth
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 302 "Redirect to Facebook consent screen"
// @Failure 500 {object} responses.ErrorResponse "Failed to initiate OAuth flow"
// @Router /api/v1/auth/oauth/facebook [get]
func (h *OAuthHandler) FacebookAuth(c *fiber.Ctx) error {
	return h.initiateOAuth(c, "facebook")
}

// FacebookCallback godoc
// @Summary Handle Facebook OAuth2 callback
// @Description Exchanges the authorization code from Facebook for user information and creates or updates the user account. Returns JWT access and refresh tokens along with the user profile.
// @ID           facebook-callback
// @Tags oauth
// @Produce json
// @Param code query string true "Authorization code from Facebook"
// @Param state query string true "State token for CSRF protection"
// @Success 200 {object} responses.Response{data=dto.AuthResponse} "OAuth login successful"
// @Failure 400 {object} responses.ErrorResponse "Invalid or missing code/state parameters"
// @Failure 500 {object} responses.ErrorResponse "OAuth callback processing failed"
// @Router /api/v1/auth/oauth/facebook/callback [get]
func (h *OAuthHandler) FacebookCallback(c *fiber.Ctx) error {
	return h.handleCallback(c, "facebook")
}

// AppleAuth godoc
// @Summary Initiate Apple OAuth2 login
// @Description Redirects the client to Apple's authorization page for OAuth2 login. Returns a 302 redirect with the Apple consent screen URL.
// @ID           apple-auth
// @Tags oauth
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 302 "Redirect to Apple consent screen"
// @Failure 500 {object} responses.ErrorResponse "Failed to initiate OAuth flow"
// @Router /api/v1/auth/oauth/apple [get]
func (h *OAuthHandler) AppleAuth(c *fiber.Ctx) error {
	return h.initiateOAuth(c, "apple")
}

// AppleCallback godoc
// @Summary Handle Apple OAuth2 callback
// @Description Handles Apple's form_post callback containing the authorization code, id_token, and optionally user info (first login only). Exchanges the code for tokens and creates or updates the user account. Returns JWT access and refresh tokens along with the user profile.
// @ID           apple-callback
// @Tags oauth
// @Accept application/x-www-form-urlencoded
// @Produce json
// @Param code formData string true "Authorization code from Apple"
// @Param id_token formData string false "ID token from Apple"
// @Param state formData string true "State token for CSRF protection"
// @Param user formData string false "JSON string with user info (first login only)"
// @Success 200 {object} responses.Response{data=dto.AuthResponse} "OAuth login successful"
// @Failure 400 {object} responses.ErrorResponse "Invalid or missing code/state parameters"
// @Failure 500 {object} responses.ErrorResponse "OAuth callback processing failed"
// @Router /api/v1/auth/oauth/apple/callback [post]
func (h *OAuthHandler) AppleCallback(c *fiber.Ctx) error {
	lang := getLang(c)

	if errParam := c.FormValue("error"); errParam != "" {
		errDesc := c.FormValue("error_description")
		if errDesc == "" {
			errDesc = errParam
		}
		return responses.I18nError(c, errors.BadRequest("Apple authorization denied: "+errDesc, nil), lang)
	}

	code := c.FormValue("code")
	state := c.FormValue("state")
	idToken := c.FormValue("id_token")
	userJSON := c.FormValue("user")

	if code == "" || state == "" {
		return responses.I18nError(c, errors.BadRequest("Missing code or state parameter", nil), lang)
	}

	meta := extractSessionMetadata(c)
	result, err := h.oauthService.HandleAppleCallback(code, idToken, userJSON, state, meta)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Apple callback failed", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.oauth_login_success"), result)
}

// AppleMobileVerify godoc
// @Summary Verify Apple ID Token from Mobile App
// @Description Validates an Apple authorization code obtained natively via ASAuthorizationAppleIDButton on iOS and signs the user in or registers them.
// @ID           apple-mobile-verify
// @Tags oauth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.AppleVerifyRequest true "Apple authorization code and optional id_token"
// @Success 200 {object} responses.Response{data=dto.AuthResponse} "OAuth login successful"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body or authorization code"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/oauth/apple/verify [post]
func (h *OAuthHandler) AppleMobileVerify(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.AppleVerifyRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	meta := extractSessionMetadata(c)
	result, err := h.oauthService.HandleAppleMobileVerify(req.Code, req.IDToken, "", meta)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Apple mobile verification failed", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.oauth_login_success"), result)
}

// LinkProvider godoc
// @Summary Link an OAuth provider to the current account
// @Description Links a Google or Facebook account to an already-authenticated user. Allows users to add OAuth login methods to their existing email/password account. The authorization code comes from the OAuth provider's login flow.
// @ID           link-oauth-provider
// @Tags oauth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.OAuthLinkRequest true "Provider and authorization code"
// @Success 200 {object} responses.EmptyResponse "OAuth provider linked successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 409 {object} responses.ErrorResponse "Provider already linked"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/oauth/link [post]
func (h *OAuthHandler) LinkProvider(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.ErrTokenInvalid, lang)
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

	return responses.OK(c, i18n.T(lang, "auth.oauth_provider_linked"), nil)
}

// VerifyGoogleMobile godoc
// @Summary Verify Google ID Token from Mobile App
// @Description Validates a Google ID token obtained natively on a mobile device and signs the user in or registers them.
// @ID           google-mobile-verify
// @Tags oauth
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.GoogleVerifyRequest true "Google ID token"
// @Success 200 {object} responses.Response{data=dto.AuthResponse} "OAuth login successful"
// @Failure 400 {object} responses.ErrorResponse "Invalid request body or token"
// @Failure 401 {object} responses.ErrorResponse "Token validation failed"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/auth/oauth/google/verify [post]
func (h *OAuthHandler) VerifyGoogleMobile(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.GoogleVerifyRequest

	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	meta := extractSessionMetadata(c)
	result, err := h.oauthService.VerifyGoogleMobile(c.Context(), &req, meta)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Google mobile verification failed", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.oauth_login_success"), result)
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

	meta := extractSessionMetadata(c)
	result, err := h.oauthService.HandleCallback(provider, req.Code, req.State, meta)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("OAuth callback failed", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "auth.oauth_login_success"), result)
}
