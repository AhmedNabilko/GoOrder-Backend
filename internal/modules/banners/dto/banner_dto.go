package dto

import (
	"encoding/json"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
)

type TranslationInput struct {
	Lang          string  `json:"lang" validate:"required,oneof=en ar"`
	Heading       *string `json:"heading" validate:"omitempty,max=255"`
	Description   *string `json:"description" validate:"omitempty,max=2000"`
	CtaActionText *string `json:"cta_action_text" validate:"omitempty,max=255"`
}

type CreateBannerRequest struct {
	CityID       uuid.UUID          `json:"city_id" validate:"required,uuid"`
	StoreID      *uuid.UUID         `json:"store_id" validate:"omitempty,uuid"`
	Action       *string            `json:"action" validate:"omitempty,max=2048"`
	Heading      *string            `json:"heading" validate:"omitempty,max=255"`
	Description  *string            `json:"description" validate:"omitempty,max=2000"`
	Translations []TranslationInput `json:"translations" validate:"omitempty,min=1,dive"`
	OverlayColor *string            `json:"overlay_color" validate:"omitempty,max=32"`
	DisplayOrder *int               `json:"display_order" validate:"omitempty,min=0"`
	IsActive     *bool              `json:"is_active"`
	ImageURL     *string            `json:"image_url,omitempty"`
}

type UpdateBannerRequest struct {
	CityID       *uuid.UUID         `json:"city_id" validate:"omitempty,uuid"`
	StoreID      *uuid.UUID         `json:"store_id" validate:"omitempty,uuid"`
	Action       *string            `json:"action" validate:"omitempty,max=2048"`
	Heading      *string            `json:"heading" validate:"omitempty,max=255"`
	Description  *string            `json:"description" validate:"omitempty,max=2000"`
	Translations []TranslationInput `json:"translations" validate:"omitempty,dive"`
	OverlayColor *string            `json:"overlay_color" validate:"omitempty,max=32"`
	DisplayOrder *int               `json:"display_order" validate:"omitempty,min=0"`
	IsActive     *bool              `json:"is_active"`
	ImageURL     *string            `json:"image_url,omitempty"`

	ActionSet       bool `json:"-"`
	HeadingSet      bool `json:"-"`
	DescriptionSet  bool `json:"-"`
	OverlayColorSet bool `json:"-"`
	DisplayOrderSet bool `json:"-"`
	ImageURLSet     bool `json:"-"`
	TranslationsSet bool `json:"-"`
	StoreIDSet      bool `json:"-"`
}

type ListBannersQuery struct {
	CityID   *uuid.UUID
	StoreID  *uuid.UUID
	IsActive *bool
	Page     int
	Limit    int
	SortBy   string
	SortDir  string
}

type BannerResponse struct {
	ID            string                      `json:"id"`
	CityID        string                      `json:"city_id"`
	StoreID       *string                     `json:"store_id,omitempty"`
	CityName      *string                     `json:"city_name,omitempty"`
	ImageURL      *string                     `json:"image_url,omitempty"`
	Action        *string                     `json:"action,omitempty"`
	Heading       *string                     `json:"heading,omitempty"`
	Description   *string                     `json:"description,omitempty"`
	CtaActionText *string                     `json:"cta_action_text,omitempty"`
	Translations  []BannerTranslationResponse `json:"translations,omitempty"`
	OverlayColor  *string                     `json:"overlay_color,omitempty"`
	DisplayOrder  *int                        `json:"display_order,omitempty"`
	IsActive      bool                        `json:"is_active"`
	CreatedAt     time.Time                   `json:"created_at"`
	UpdatedAt     time.Time                   `json:"updated_at"`
	DeletedAt     *time.Time                  `json:"deleted_at,omitempty"`
}

type BannerTranslationResponse struct {
	Lang          string  `json:"lang"`
	Heading       *string `json:"heading,omitempty"`
	Description   *string `json:"description,omitempty"`
	CtaActionText *string `json:"cta_action_text,omitempty"`
}

func ParseCreateBannerRequest(c *fiber.Ctx) (*CreateBannerRequest, *apperrors.AppError) {
	cityID, err := uuid.Parse(strings.TrimSpace(c.FormValue("city_id")))
	if err != nil {
		return nil, apperrors.BadRequest("Invalid city_id", err)
	}

	req := &CreateBannerRequest{CityID: cityID}

	if v := strings.TrimSpace(c.FormValue("store_id")); v != "" {
		storeID, err := uuid.Parse(v)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid store_id", err)
		}
		req.StoreID = &storeID
	}

	setOptionalStrings(c, &req.Action, "action")
	setOptionalStrings(c, &req.Heading, "heading")
	setOptionalStrings(c, &req.Description, "description")
	setOptionalStrings(c, &req.OverlayColor, "overlay_color")

	if v := strings.TrimSpace(c.FormValue("translations")); v != "" {
		if err := json.Unmarshal([]byte(v), &req.Translations); err != nil {
			return nil, apperrors.NewAppError("banner.invalid_translations_json", "Invalid translations JSON", fiber.StatusBadRequest, err)
		}
	}

	if v := strings.TrimSpace(c.FormValue("display_order")); v != "" {
		n, parseErr := strconv.Atoi(v)
		if parseErr != nil {
			return nil, apperrors.BadRequest("Invalid display_order", parseErr)
		}
		req.DisplayOrder = &n
	}

	if v := strings.TrimSpace(c.FormValue("is_active")); v != "" {
		b, parseErr := strconv.ParseBool(v)
		if parseErr != nil {
			return nil, apperrors.BadRequest("Invalid is_active", parseErr)
		}
		req.IsActive = &b
	}

	return req, nil
}

func ParseUpdateBannerRequest(c *fiber.Ctx) (*UpdateBannerRequest, *apperrors.AppError) {
	req := &UpdateBannerRequest{}

	form, _ := c.MultipartForm()

	if v := strings.TrimSpace(c.FormValue("city_id")); v != "" {
		cityID, err := uuid.Parse(v)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid city_id", err)
		}
		req.CityID = &cityID
	}

	if hasFormValue(form, "store_id") {
		req.StoreIDSet = true
		v := strings.TrimSpace(c.FormValue("store_id"))
		if v == "" {
			req.StoreID = nil
		} else {
			storeID, err := uuid.Parse(v)
			if err != nil {
				return nil, apperrors.BadRequest("Invalid store_id", err)
			}
			req.StoreID = &storeID
		}
	}

	setOptionalStringPatch(form, c, &req.Action, &req.ActionSet, "action")
	setOptionalStringPatch(form, c, &req.Heading, &req.HeadingSet, "heading")
	setOptionalStringPatch(form, c, &req.Description, &req.DescriptionSet, "description")
	setOptionalStringPatch(form, c, &req.OverlayColor, &req.OverlayColorSet, "overlay_color")
	setOptionalStringPatch(form, c, &req.ImageURL, &req.ImageURLSet, "image_url")

	if hasFormValue(form, "translations") {
		req.TranslationsSet = true
		if v := strings.TrimSpace(c.FormValue("translations")); v != "" {
			if err := json.Unmarshal([]byte(v), &req.Translations); err != nil {
				return nil, apperrors.NewAppError("banner.invalid_translations_json", "Invalid translations JSON", fiber.StatusBadRequest, err)
			}
		}
	}

	if hasFormValue(form, "display_order") {
		req.DisplayOrderSet = true
		v := strings.TrimSpace(c.FormValue("display_order"))
		if v == "" {
			req.DisplayOrder = nil
		} else {
			n, parseErr := strconv.Atoi(v)
			if parseErr != nil {
				return nil, apperrors.BadRequest("Invalid display_order", parseErr)
			}
			req.DisplayOrder = &n
		}
	}

	if v := strings.TrimSpace(c.FormValue("is_active")); v != "" {
		b, parseErr := strconv.ParseBool(v)
		if parseErr != nil {
			return nil, apperrors.BadRequest("Invalid is_active", parseErr)
		}
		req.IsActive = &b
	}

	return req, nil
}

func ParseListBannersQuery(c *fiber.Ctx) (*ListBannersQuery, *apperrors.AppError) {
	query := &ListBannersQuery{Page: 1, Limit: 20}

	if cityIDValue := strings.TrimSpace(c.Query("city_id")); cityIDValue != "" {
		cityID, err := uuid.Parse(cityIDValue)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid city_id", err)
		}
		query.CityID = &cityID
	}

	if storeIDValue := strings.TrimSpace(c.Query("store_id")); storeIDValue != "" {
		storeID, err := uuid.Parse(storeIDValue)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid store_id", err)
		}
		query.StoreID = &storeID
	}

	if isActiveValue := strings.TrimSpace(c.Query("is_active")); isActiveValue != "" {
		isActive, err := strconv.ParseBool(isActiveValue)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid is_active", err)
		}
		query.IsActive = &isActive
	}

	if pageValue := strings.TrimSpace(c.Query("page")); pageValue != "" {
		page, err := strconv.Atoi(pageValue)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid page", err)
		}
		if page > 0 {
			query.Page = page
		}
	}

	if limitValue := strings.TrimSpace(c.Query("limit")); limitValue != "" {
		limit, err := strconv.Atoi(limitValue)
		if err != nil { return nil, apperrors.BadRequest("Invalid limit", err) }
		if limit > 0 { query.Limit = limit }
	}

	query.SortBy = strings.TrimSpace(c.Query("sort_by"))
	query.SortDir = strings.TrimSpace(c.Query("sort_dir"))

	return query, nil
}

func setOptionalStrings(c *fiber.Ctx, target **string, formKey string) {
	v := strings.TrimSpace(c.FormValue(formKey))
	if v == "" {
		return
	}
	*target = &v
}

func setOptionalStringPatch(form *multipart.Form, c *fiber.Ctx, target **string, targetSet *bool, formKey string) {
	if !hasFormValue(form, formKey) {
		return
	}

	*targetSet = true
	v := strings.TrimSpace(c.FormValue(formKey))
	if v == "" {
		*target = nil
		return
	}

	*target = &v
}

func hasFormValue(form *multipart.Form, key string) bool {
	if form == nil || form.Value == nil {
		return false
	}
	_, exists := form.Value[key]
	return exists
}
