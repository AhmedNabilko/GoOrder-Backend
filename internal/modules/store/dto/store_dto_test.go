package dto

import (
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type StoreDTOTestSuite struct {
	suite.Suite
	validate *validator.Validate
}

func (suite *StoreDTOTestSuite) SetupTest() {
	suite.validate = validator.New()
}

func (suite *StoreDTOTestSuite) TestCreateSocialLinkRequest_Validation() {
	tests := []struct {
		name        string
		request     CreateSocialLinkRequest
		expectError bool
		errorFields []string
	}{
		{
			name: "valid facebook link",
			request: CreateSocialLinkRequest{
				Type:  "facebook",
				Value: "https://facebook.com/test",
			},
			expectError: false,
		},
		{
			name: "valid instagram link",
			request: CreateSocialLinkRequest{
				Type:  "instagram",
				Value: "https://instagram.com/test",
			},
			expectError: false,
		},
		{
			name: "valid custom link with custom name",
			request: CreateSocialLinkRequest{
				Type:       "custom",
				Value:      "https://example.com",
				CustomName: stringPtr("My Custom Link"),
			},
			expectError: false,
		},
		{
			name: "missing type",
			request: CreateSocialLinkRequest{
				Value: "https://example.com",
			},
			expectError: true,
			errorFields: []string{"Type"},
		},
		{
			name: "invalid type",
			request: CreateSocialLinkRequest{
				Type:  "invalid",
				Value: "https://example.com",
			},
			expectError: true,
			errorFields: []string{"Type"},
		},
		{
			name: "missing value",
			request: CreateSocialLinkRequest{
				Type: "facebook",
			},
			expectError: true,
			errorFields: []string{"Value"},
		},
		{
			name: "empty value",
			request: CreateSocialLinkRequest{
				Type:  "facebook",
				Value: "",
			},
			expectError: true,
			errorFields: []string{"Value"},
		},
		{
			name: "value too long",
			request: CreateSocialLinkRequest{
				Type:  "facebook",
				Value: string(make([]byte, 501)), // 501 characters
			},
			expectError: true,
			errorFields: []string{"Value"},
		},
		{
			name: "custom name too long",
			request: CreateSocialLinkRequest{
				Type:       "custom",
				Value:      "https://example.com",
				CustomName: stringPtr(string(make([]byte, 101))), // 101 characters
			},
			expectError: true,
			errorFields: []string{"CustomName"},
		},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			err := suite.validate.Struct(tt.request)
			if tt.expectError {
				assert.Error(t, err)
				if err != nil {
					validationErrors := err.(validator.ValidationErrors)
					for _, field := range tt.errorFields {
						found := false
						for _, validationErr := range validationErrors {
							if validationErr.Field() == field {
								found = true
								break
							}
						}
						assert.True(t, found, "Expected validation error for field: %s", field)
					}
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func (suite *StoreDTOTestSuite) TestUpdateSocialLinkRequest_Validation() {
	tests := []struct {
		name        string
		request     UpdateSocialLinkRequest
		expectError bool
		errorFields []string
	}{
		{
			name: "valid update",
			request: UpdateSocialLinkRequest{
				Type:  "instagram",
				Value: "https://instagram.com/updated",
			},
			expectError: false,
		},
		{
			name: "valid custom update with name",
			request: UpdateSocialLinkRequest{
				Type:       "custom",
				Value:      "https://new-example.com",
				CustomName: stringPtr("Updated Custom Link"),
			},
			expectError: false,
		},
		{
			name: "missing type",
			request: UpdateSocialLinkRequest{
				Value: "https://example.com",
			},
			expectError: true,
			errorFields: []string{"Type"},
		},
		{
			name: "missing value",
			request: UpdateSocialLinkRequest{
				Type: "facebook",
			},
			expectError: true,
			errorFields: []string{"Value"},
		},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			err := suite.validate.Struct(tt.request)
			if tt.expectError {
				assert.Error(t, err)
				if err != nil {
					validationErrors := err.(validator.ValidationErrors)
					for _, field := range tt.errorFields {
						found := false
						for _, validationErr := range validationErrors {
							if validationErr.Field() == field {
								found = true
								break
							}
						}
						assert.True(t, found, "Expected validation error for field: %s", field)
					}
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func (suite *StoreDTOTestSuite) TestSocialLinkResponse_Structure() {
	response := SocialLinkResponse{
		ID:         [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		Type:       "facebook",
		Value:      "https://facebook.com/test",
		CustomName: stringPtr("My Facebook"),
	}

	assert.NotEqual(suite.T(), [16]byte{}, response.ID)
	assert.Equal(suite.T(), "facebook", response.Type)
	assert.Equal(suite.T(), "https://facebook.com/test", response.Value)
	assert.NotNil(suite.T(), response.CustomName)
	assert.Equal(suite.T(), "My Facebook", *response.CustomName)
}

func (suite *StoreDTOTestSuite) TestCreateStoreRequest_Validation() {
	tests := []struct {
		name        string
		request     CreateStoreRequest
		expectError bool
	}{
		{
			name: "valid request",
			request: CreateStoreRequest{
				Categories: []uuid.UUID{{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}},
				Translations: []TranslationInput{
					{Lang: "en", Name: "Test Store", Description: "A test store description"},
				},
				Phone:                        "+201001234567",
				CityID:                       [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
				Address:                      "123 Test Street",
				Country:                      "Egypt",
				DeliveryFee:                  15.00,
				MinimumOrder:                 50.00,
				EstimatedDeliveryTimeMinutes: 30,
			},
			expectError: false,
		},
		{
			name: "missing required fields",
			request: CreateStoreRequest{
				Translations: []TranslationInput{
					{Lang: "en", Name: "Test Store", Description: "A test store description"},
				},
			},
			expectError: true,
		},
		{
			name: "invalid phone number",
			request: CreateStoreRequest{
				Categories: []uuid.UUID{{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}},
				Translations: []TranslationInput{
					{Lang: "en", Name: "Test Store", Description: "A test store description"},
				},
				Phone:                        "invalid-phone",
				CityID:                       [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
				Address:                      "123 Test Street",
				Country:                      "Egypt",
				DeliveryFee:                  15.00,
				MinimumOrder:                 50.00,
				EstimatedDeliveryTimeMinutes: 30,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			err := suite.validate.Struct(tt.request)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Helper function
func stringPtr(s string) *string {
	return &s
}

func TestStoreDTOTestSuite(t *testing.T) {
	suite.Run(t, new(StoreDTOTestSuite))
}
