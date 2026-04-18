package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/models"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/cache"
)

// ─── General Campaign Interface ───────────────────────────────────────────────

// CampaignService defines the shared contract implemented by both
// admin and store-owner campaign services.
type CampaignService interface {
	GetByID(ctx context.Context, id uuid.UUID, storeID *uuid.UUID, lang string) (*dto.CampaignResponse, error)
	Delete(ctx context.Context, id uuid.UUID, storeID *uuid.UUID) error
	ListFreeShipping(ctx context.Context, storeID *uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error)
	ListItemDiscount(ctx context.Context, storeID *uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error)
}

// ─── Shared Helpers ───────────────────────────────────────────────────────────

// BuildCampaignFromRequest constructs the Campaign model, EAV translations, and codes from the request.
// Exported so both sub-packages can reuse it without duplication.
func BuildCampaignFromRequest(req *dto.CreateCampaignRequest, storeID uuid.UUID) (*models.Campaign, []models.CampaignTranslation, []models.CampaignCode, error) {
	campaign := &models.Campaign{
		Status:                req.Status,
		StoreID:               storeID,
		DiscountValue:         req.DiscountValue,
		IsDiscountPercentage:  req.IsDiscountPercentage,
		ShippingDiscountValue: req.ShippingDiscountValue,
		IsShippingPercentage:  req.IsShippingPercentage,
		IsCodeBased:           req.IsCodeBased,
		GlobalLimit:           req.GlobalLimit,
		Priority:              req.Priority,
		IsStackable:           req.IsStackable,
		Color:                 req.Color,
		ImageURL:              req.ImageURL,
		Action:                req.Action,
		StartsAt:              req.StartsAt,
		EndsAt:                req.EndsAt,
	}

	translations, enName, err := InputToTranslationRows(req.Translations)
	if err != nil {
		return nil, nil, nil, err
	}
	codes := BuildCodes(req.Codes, enName, req.IsCodeBased, req.GlobalLimit)

	return campaign, translations, codes, nil
}

// InputToTranslationRows converts TranslationInput into EAV CampaignTranslation rows.
// Returns an error if the required English "name" field is missing.
func InputToTranslationRows(inputs []dto.TranslationInput) ([]models.CampaignTranslation, string, error) {
	var rows []models.CampaignTranslation
	var enName string

	for _, t := range inputs {
		for field, value := range t.Fields {
			if value == "" {
				continue
			}
			if t.Lang == "en" && field == "name" {
				enName = value
			}
			rows = append(rows, models.CampaignTranslation{
				Field: field,
				Lang:  t.Lang,
				Value: value,
			})
		}
	}

	if enName == "" {
		return nil, "", apperrors.BadRequest("Translations must include lang='en' with field 'name'", nil)
	}
	return rows, enName, nil
}

// BuildCodes converts CodeInput slice into CampaignCode models.
// If IsCodeBased is true and a code entry has no Code value, one is auto-generated from enName.
func BuildCodes(inputs []dto.CodeInput, enName string, isCodeBased bool, globalLimit int) []models.CampaignCode {
	if !isCodeBased {
		return nil
	}

	autoGenerate := func() string {
		base := strings.ToUpper(strings.ReplaceAll(enName, " ", ""))
		if len(base) > 10 {
			base = base[:10]
		}
		return fmt.Sprintf("%s%d", base, time.Now().UnixNano()%100000)
	}

	if len(inputs) == 0 {
		maxUses := globalLimit
		if maxUses == 0 {
			maxUses = 1000
		}
		return []models.CampaignCode{{Code: autoGenerate(), MaxUses: maxUses}}
	}

	codes := make([]models.CampaignCode, 0, len(inputs))
	for _, c := range inputs {
		codeStr := autoGenerate()
		if c.Code != nil && *c.Code != "" {
			codeStr = *c.Code
		}
		codes = append(codes, models.CampaignCode{Code: codeStr, MaxUses: c.MaxUses})
	}
	return codes
}

// BuildFilters converts ListCampaignFilters into the repository-compatible map + pagination values.
func BuildFilters(f dto.ListCampaignFilters) (filters map[string]interface{}, offset, limit int, lang string) {
	filters = make(map[string]interface{})

	if f.SearchName != nil {
		filters["name"] = *f.SearchName
	}
	if f.Status != nil {
		filters["status"] = *f.Status
	}
	if f.StartDate != nil {
		filters["start_date"] = *f.StartDate
	}
	if f.EndDate != nil {
		filters["end_date"] = *f.EndDate
	}
	if f.IsPercentage != nil {
		filters["is_percentage"] = *f.IsPercentage
	}
	if f.FreeShipping != nil {
		filters["free_shipping"] = *f.FreeShipping
	}
	if f.ItemDiscount != nil {
		filters["item_discount"] = *f.ItemDiscount
	}

	lang = f.Lang
	if lang == "" {
		lang = "en"
	}
	limit = f.Limit
	if limit <= 0 {
		limit = 20
	}
	page := f.Page
	if page <= 0 {
		page = 1
	}
	offset = (page - 1) * limit
	return
}

// GetCampaignByID is a shared internal helper that fetches, caches, and maps a campaign to a DTO.
func GetCampaignByID(ctx context.Context, repo repository.CampaignRepository, rc *cache.RedisClient, id uuid.UUID, storeID *uuid.UUID, lang string) (*dto.CampaignResponse, error) {
	if lang == "" {
		lang = "en"
	}
	storeScope := "global"
	if storeID != nil {
		storeScope = storeID.String()
	}
	cacheKey := fmt.Sprintf("campaign:full:%s:store:%s:lang:%s", id.String(), storeScope, lang)

	// Cache read
	if rc != nil {
		if raw, err := rc.Get(ctx, cacheKey); err == nil && raw != "" {
			var cached dto.CampaignResponse
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return &cached, nil
			}
		}
	}

	campaign, err := repo.GetByIDFull(ctx, id, storeID)
	if err != nil {
		return nil, apperrors.NotFound("Campaign not found", err)
	}

	resp := BuildResponse(campaign, lang)

	// Cache write (fire-and-forget)
	if rc != nil {
		if b, err := json.Marshal(resp); err == nil {
			_ = rc.Set(ctx, cacheKey, string(b), 5*time.Minute)
		}
	}

	return resp, nil
}

// ResolveTranslation picks the value of each field for the given lang,
// falling back to "en" if the requested lang has no value for a given field.
func ResolveTranslation(rows []models.CampaignTranslation, lang string) (name string, description *string) {
	resolve := func(targetLang string) {
		for _, r := range rows {
			if r.Lang != targetLang {
				continue
			}
			switch r.Field {
			case "name":
				if name == "" {
					name = r.Value
				}
			case "description":
				if description == nil {
					v := r.Value
					description = &v
				}
			}
		}
	}
	resolve(lang)
	if lang != "en" {
		resolve("en")
	}
	return
}

// BuildResponse assembles a CampaignResponse from a Campaign model for the given lang.
func BuildResponse(c *models.Campaign, lang string) *dto.CampaignResponse {
	name, description := ResolveTranslation(c.Translations, lang)

	resp := &dto.CampaignResponse{
		ID:                    c.ID.String(),
		StoreID:               c.StoreID.String(),
		Status:                c.Status,
		Name:                  name,
		Description:           description,
		DiscountValue:         c.DiscountValue,
		IsDiscountPercentage:  c.IsDiscountPercentage,
		ShippingDiscountValue: c.ShippingDiscountValue,
		IsShippingPercentage:  c.IsShippingPercentage,
		IsCodeBased:           c.IsCodeBased,
		GlobalLimit:           c.GlobalLimit,
		UsedCount:             c.UsedCount,
		Priority:              c.Priority,
		IsStackable:           c.IsStackable,
		Color:                 c.Color,
		ImageURL:              c.ImageURL,
		Action:                c.Action,
		StartsAt:              c.StartsAt,
		EndsAt:                c.EndsAt,
		CreatedAt:             c.CreatedAt,
		UpdatedAt:             c.UpdatedAt,
	}

	if c.OwnerID != nil {
		s := c.OwnerID.String()
		resp.OwnerID = &s
	}
	for _, item := range c.Items {
		resp.ItemIDs = append(resp.ItemIDs, item.MenuItemID.String())
	}
	for _, code := range c.Codes {
		resp.Codes = append(resp.Codes, dto.CampaignCodeResponse{
			Code:      code.Code,
			MaxUses:   code.MaxUses,
			UsedCount: code.UsedCount,
		})
	}

	return resp
}

// MapListToResponse maps a Campaign model slice into a paginated ListCampaignsResponse.
func MapListToResponse(campaigns []*models.Campaign, total int64, page, limit int, lang string) *dto.ListCampaignsResponse {
	data := make([]*dto.CampaignResponse, 0, len(campaigns))
	for _, c := range campaigns {
		data = append(data, BuildResponse(c, lang))
	}
	if page <= 0 {
		page = 1
	}
	return &dto.ListCampaignsResponse{
		Data:       data,
		TotalCount: total,
		Page:       page,
		Limit:      limit,
	}
}

// InvalidateCampaignCache deletes all cached variants of a campaign response.
// Called after any write operation (Update, Delete) to prevent stale reads.
func InvalidateCampaignCache(ctx context.Context, rc *cache.RedisClient, id uuid.UUID, storeID *uuid.UUID) {
	if rc == nil {
		return
	}
	storeScope := "global"
	if storeID != nil {
		storeScope = storeID.String()
	}
	for _, lang := range []string{"en", "ar"} {
		// Existing keys
		_ = rc.Del(ctx, fmt.Sprintf("campaign:full:%s:store:%s:lang:%s", id.String(), storeScope, lang))

		// Discovery keys
		if storeID != nil {
			_ = rc.Del(ctx, fmt.Sprintf("promotion:public:store:%s:lang:%s", storeID.String(), lang))
		}
		_ = rc.Del(ctx, fmt.Sprintf("promotion:public:campaign_detail:%s:lang:%s", id.String(), lang))
	}
}

// ApplyUpdateToModel patches only non-nil fields from UpdateCampaignRequest onto an existing Campaign model.
func ApplyUpdateToModel(campaign *models.Campaign, req *dto.UpdateCampaignRequest) {
	if req.Status != nil {
		campaign.Status = *req.Status
	}
	if req.DiscountValue != nil {
		campaign.DiscountValue = *req.DiscountValue
	}
	if req.IsDiscountPercentage != nil {
		campaign.IsDiscountPercentage = *req.IsDiscountPercentage
	}
	if req.ShippingDiscountValue != nil {
		campaign.ShippingDiscountValue = *req.ShippingDiscountValue
	}
	if req.IsShippingPercentage != nil {
		campaign.IsShippingPercentage = *req.IsShippingPercentage
	}
	if req.IsCodeBased != nil {
		campaign.IsCodeBased = *req.IsCodeBased
	}
	if req.GlobalLimit != nil {
		campaign.GlobalLimit = *req.GlobalLimit
	}
	if req.Priority != nil {
		campaign.Priority = *req.Priority
	}
	if req.IsStackable != nil {
		campaign.IsStackable = *req.IsStackable
	}
	if req.Color != nil {
		campaign.Color = req.Color
	}
	if req.ImageURL != nil {
		campaign.ImageURL = req.ImageURL
	}
	if req.Action != nil {
		campaign.Action = req.Action
	}
	if req.StartsAt != nil {
		campaign.StartsAt = *req.StartsAt
	}
	if req.EndsAt != nil {
		campaign.EndsAt = *req.EndsAt
	}
}
