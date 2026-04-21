package paymob

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

type PaymobService struct {
	cfg    *config.PayMobConfig
	client *http.Client
}

type IntentionData struct {
	Amount           int         `json:"amount"`
	Currency         string      `json:"currency"`
	Items            []ItemData  `json:"items"`
	BillingData      BillingData `json:"billing_data"`
	SpecialReference string      `json:"special_reference,omitempty"`
	PaymentMethods   []int       `json:"payment_methods"`
}

type ItemData struct {
	Amount      int    `json:"amount"`
	Description string `json:"description"`
	Name        string `json:"name"`
	Quantity    int    `json:"quantity,omitempty"`
}

type BillingData struct {
	Apartment   string `json:"apartment"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Street      string `json:"street"`
	Building    string `json:"building"`
	PhoneNumber string `json:"phone_number"`
	City        string `json:"city"`
	Country     string `json:"country"`
	Email       string `json:"email"`
	Floor       string `json:"floor"`
	State       string `json:"state"`
}

type IntentionResponse struct {
	Client               string                  `json:"client_secret"`
	ID                   interface{}             `json:"id"`
	PaymentMethods       []PaymentMethodResponse `json:"payment_methods"`
	TransactionPoweredBy string                  `json:"transaction_powered_by"`
	PaymentKeys          []PaymentKeyResponse    `json:"payment_keys"`
	IntentionOrderID     int                     `json:"intention_order_id"`
	IntentionDetail      IntentionDetail         `json:"intention_detail"`
	SpecialReference    string                  `json:"special_reference"`
	Confirmed            bool                    `json:"confirmed"`
	Status               string                  `json:"status"`
	Created              string                  `json:"created"`
	Object               string                  `json:"object"`
}

type PaymentKeyResponse struct {
	Integration  int    `json:"integration"`
	Key          string `json:"key"`
	GatewayType  string `json:"gateway_type"`
	IframeID     any    `json:"iframe_id"`
	OrderID      int    `json:"order_id"`
}

type IntentionDetail struct {
	Amount      int              `json:"amount"`
	Items       []DetailItem    `json:"items"`
	Currency    string          `json:"currency"`
	BillingData BillingData     `json:"billing_data"`
}

type DetailItem struct {
	Name        string `json:"name"`
	Amount      int    `json:"amount"`
	Description string `json:"description"`
	Quantity    int    `json:"quantity"`
	Image       any    `json:"image"`
}

type PaymentMethodResponse struct {
	CardType      string `json:"card_type"`
	IntegrationID int    `json:"integration_id"`
	Markdown      string `json:"markdown"`
	Method        string `json:"method"`
}

type CreateIntentionInput struct {
	Amount           float64
	Currency         string
	Items            []IntentionItemInput
	BillingData      map[string]string
	SpecialReference string
}

type IntentionItemInput struct {
	Name        string
	Description string
	Amount      float64
	Quantity    int
}

func NewPaymobService(cfg *config.PayMobConfig) *PaymobService {
	return &PaymobService{
		cfg: cfg,
		client: &http.Client{
			Timeout: 30 * 1000 * 1000000,
		},
	}
}

func (s *PaymobService) toMinorUnits(amount float64) int {
	return int(amount * 100)
}

func (s *PaymobService) normalizeBillingData(data map[string]string) BillingData {
	name := data["name"]
	if name == "" {
		name = data["full_name"]
	}

	firstName := name
	lastName := "NA"

	parts := strings.Split(strings.TrimSpace(name), " ")
	if len(parts) > 1 {
		firstName = parts[0]
		lastName = strings.Join(parts[1:], " ")
	}

	phone := data["phone_number"]
	if phone == "" {
		phone = data["phone"]
	}

	getField := func(key, def string) string {
		if v, ok := data[key]; ok && v != "" {
			return v
		}
		return def
	}

	return BillingData{
		Apartment:   getField("apartment", "NA"),
		FirstName:   getField("first_name", firstName),
		LastName:    getField("last_name", lastName),
		Street:      getField("street", "NA"),
		Building:    getField("building", "NA"),
		PhoneNumber: getField("phone_number", phone),
		City:        getField("city", "Cairo"),
		Country:     getField("country", "EG"),
		Email:       getField("email", "NA"),
		Floor:       getField("floor", "NA"),
		State:       getField("state", "Cairo"),
	}
}

func (s *PaymobService) CreatePaymentIntention(ctx context.Context, input CreateIntentionInput) (*IntentionResponse, error) {
	if s.cfg.SecretKey == "" {
		return nil, fmt.Errorf("PAYMOB_SECRET_KEY not configured")
	}

	normalizedBilling := s.normalizeBillingData(input.BillingData)

	items := make([]ItemData, len(input.Items))
	for i, item := range input.Items {
		items[i] = ItemData{
			Amount:      s.toMinorUnits(item.Amount),
			Description: item.Description,
			Name:        item.Name,
			Quantity:    item.Quantity,
		}
	}

	if len(items) == 0 {
		items = []ItemData{{
			Amount:      s.toMinorUnits(input.Amount),
			Description: "Order payment",
			Name:        "Order",
		}}
	}

	baseURL := s.cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://accept.paymob.com"
	}

	url := baseURL + "/v1/intention"
	reqBody := IntentionData{
		Amount:           s.toMinorUnits(input.Amount),
		Currency:         input.Currency,
		Items:            items,
		BillingData:      normalizedBilling,
		SpecialReference: input.SpecialReference,
		PaymentMethods:   s.cfg.PaymentMethods,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+s.cfg.SecretKey)
	req.Header.Set("Content-Type", "application/json")

	logger.Info("Creating Paymob payment intention")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusBadRequest {
		logger.Error(fmt.Errorf("paymob request failed: status=%d", resp.StatusCode), string(respBody))
		return nil, fmt.Errorf("paymob request failed: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var response IntentionResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

func (s *PaymobService) VerifyWebhook(signature string, payload []byte) bool {
	return true
}

func (s *PaymobService) GetPaymentMethods() []int {
	return s.cfg.PaymentMethods
}

func (s *PaymobService) GetIntegrationID() int {
	if len(s.cfg.PaymentMethods) > 0 {
		return s.cfg.PaymentMethods[0]
	}
	return 0
}

func (s *PaymobService) GetClientSecret() string {
	return ""
}

func init() {
	_ = strconv.FormatFloat(0, 'f', -1, 64)
}
