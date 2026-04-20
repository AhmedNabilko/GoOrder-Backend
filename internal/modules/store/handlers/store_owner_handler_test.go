package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type MockOwnerStoreService struct {
	mock.Mock
}

func (m *MockOwnerStoreService) CreateStore(ctx context.Context, req *dto.CreateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
	args := m.Called(ctx, req, ownerID, lang)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.StoreResponse), args.Error(1)
}

func (m *MockOwnerStoreService) UpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.UpdateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
	args := m.Called(ctx, storeID, req, ownerID, lang)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.StoreResponse), args.Error(1)
}

func (m *MockOwnerStoreService) GetMyStore(ctx context.Context, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
	args := m.Called(ctx, ownerID, lang)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.StoreResponse), args.Error(1)
}

func (m *MockOwnerStoreService) ToggleOpen(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error) {
	args := m.Called(ctx, storeID, ownerID, isOpen, lang)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.StoreResponse), args.Error(1)
}

func (m *MockOwnerStoreService) AddStoreGalleryImage(ctx context.Context, storeID uuid.UUID, file *multipart.FileHeader, ownerID uuid.UUID, lang string) (*dto.GalleryImageResponse, error) {
	args := m.Called(ctx, storeID, file, ownerID, lang)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.GalleryImageResponse), args.Error(1)
}

func (m *MockOwnerStoreService) DeleteStoreGalleryImage(ctx context.Context, storeID uuid.UUID, imageID uuid.UUID, ownerID uuid.UUID, lang string) error {
	args := m.Called(ctx, storeID, imageID, ownerID, lang)
	return args.Error(0)
}

func (m *MockOwnerStoreService) UpdateGalleryImageSortOrder(ctx context.Context, storeID uuid.UUID, imageID uuid.UUID, sortOrder int, ownerID uuid.UUID, lang string) error {
	args := m.Called(ctx, storeID, imageID, sortOrder, ownerID, lang)
	return args.Error(0)
}

func (m *MockOwnerStoreService) AdminToggleOpen(ctx context.Context, storeID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error) {
	args := m.Called(ctx, storeID, isOpen, lang)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.StoreResponse), args.Error(1)
}

func (m *MockOwnerStoreService) CreateSocialLink(ctx context.Context, storeID uuid.UUID, linkType models.SocialLinkType, value string, customName *string, ownerID uuid.UUID, lang string) (*dto.SocialLinkResponse, error) {
	args := m.Called(ctx, storeID, linkType, value, customName, ownerID, lang)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.SocialLinkResponse), args.Error(1)
}

func (m *MockOwnerStoreService) UpdateSocialLink(ctx context.Context, storeID uuid.UUID, linkID uuid.UUID, linkType models.SocialLinkType, value string, customName *string, ownerID uuid.UUID, lang string) error {
	args := m.Called(ctx, storeID, linkID, linkType, value, customName, ownerID, lang)
	return args.Error(0)
}

func (m *MockOwnerStoreService) DeleteSocialLink(ctx context.Context, storeID uuid.UUID, linkID uuid.UUID, ownerID uuid.UUID, lang string) error {
	args := m.Called(ctx, storeID, linkID, ownerID, lang)
	return args.Error(0)
}

func (m *MockOwnerStoreService) DeleteStore(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID) error {
	args := m.Called(ctx, storeID, ownerID)
	return args.Error(0)
}

func (m *MockOwnerStoreService) GetMyStoreStatusReason(ctx context.Context, ownerID uuid.UUID) (*dto.StoreStatusReasonResponse, error) {
	args := m.Called(ctx, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.StoreStatusReasonResponse), args.Error(1)
}

type StoreOwnerHandlerTestSuite struct {
	suite.Suite
	app         *fiber.App
	mockService *MockOwnerStoreService
	handler     *StoreOwnerHandler
}

func (suite *StoreOwnerHandlerTestSuite) SetupTest() {
	suite.app = fiber.New()
	suite.mockService = new(MockOwnerStoreService)
	suite.handler = &StoreOwnerHandler{
		storeService: suite.mockService,
	}

	// Mock authentication middleware
	mockAuthMiddleware := func(c *fiber.Ctx) error {
		// Extract user ID from Authorization header for testing
		authHeader := c.Get("Authorization")
		if authHeader == "Bearer mock-token" {
			// For testing, we'll use a fixed UUID for the mock user
			userID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
			c.Locals("userID", userID)
		}
		return c.Next()
	}

	// Setup routes with mock auth middleware
	storeOwner := suite.app.Group("/api/v1/stores", mockAuthMiddleware)
	storeOwner.Post("/social-links", suite.handler.CreateSocialLink)
	storeOwner.Put("/social-links/:link_id", suite.handler.UpdateSocialLink)
	storeOwner.Delete("/social-links/:link_id", suite.handler.DeleteSocialLink)
}

func (suite *StoreOwnerHandlerTestSuite) TestCreateSocialLink_Success() {
	storeID := uuid.New()
	ownerID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000") // Matches mock middleware
	linkID := uuid.New()

	// Mock store response for GetMyStore
	mockStore := &dto.StoreResponse{
		ID: storeID,
	}
	suite.mockService.On("GetMyStore", mock.Anything, ownerID, "en").Return(mockStore, nil)

	request := dto.CreateSocialLinkRequest{
		Type:       "facebook",
		Value:      "https://facebook.com/test",
		CustomName: nil,
	}

	expectedResponse := &dto.SocialLinkResponse{
		ID:         linkID,
		Type:       "facebook",
		Value:      "https://facebook.com/test",
		CustomName: nil,
	}

	suite.mockService.On("CreateSocialLink", mock.Anything, storeID, models.SocialLinkTypeFacebook, "https://facebook.com/test", (*string)(nil), ownerID, "en").Return(expectedResponse, nil)

	reqBody, _ := json.Marshal(request)
	req := httptest.NewRequest("POST", "/api/v1/stores/social-links", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer mock-token")
	req.Header.Set("Accept-Language", "en")

	resp, err := suite.app.Test(req, -1)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), 201, resp.StatusCode)

	var response map[string]interface{}
	assert.NoError(suite.T(), json.NewDecoder(resp.Body).Decode(&response))
	assert.Equal(suite.T(), true, response["success"])
	assert.Equal(suite.T(), "Social link created successfully", response["message"])
	suite.mockService.AssertExpectations(suite.T())
}

func (suite *StoreOwnerHandlerTestSuite) TestCreateSocialLink_CustomType_Success() {
	storeID := uuid.New()
	ownerID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000") // Matches mock middleware
	linkID := uuid.New()
	customName := "My Custom Link"

	// Mock store response for GetMyStore
	mockStore := &dto.StoreResponse{
		ID: storeID,
	}
	suite.mockService.On("GetMyStore", mock.Anything, ownerID, "en").Return(mockStore, nil)

	request := dto.CreateSocialLinkRequest{
		Type:       "custom",
		Value:      "https://example.com",
		CustomName: &customName,
	}

	expectedResponse := &dto.SocialLinkResponse{
		ID:         linkID,
		Type:       "custom",
		Value:      "https://example.com",
		CustomName: &customName,
	}

	suite.mockService.On("CreateSocialLink", mock.Anything, storeID, models.SocialLinkTypeCustom, "https://example.com", &customName, ownerID, "en").Return(expectedResponse, nil)

	reqBody, _ := json.Marshal(request)
	req := httptest.NewRequest("POST", "/api/v1/stores/social-links", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer mock-token")
	req.Header.Set("Accept-Language", "en")

	resp, err := suite.app.Test(req, -1)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), 201, resp.StatusCode)

	var response map[string]interface{}
	assert.NoError(suite.T(), json.NewDecoder(resp.Body).Decode(&response))
	assert.Equal(suite.T(), true, response["success"])
	assert.Equal(suite.T(), "Social link created successfully", response["message"])
	suite.mockService.AssertExpectations(suite.T())
}

func (suite *StoreOwnerHandlerTestSuite) TestCreateSocialLink_InvalidJSON() {
	ownerID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000") // Matches mock middleware

	// Mock store response for GetMyStore
	mockStore := &dto.StoreResponse{
		ID: uuid.New(),
	}
	suite.mockService.On("GetMyStore", mock.Anything, ownerID, "en").Return(mockStore, nil)

	req := httptest.NewRequest("POST", "/api/v1/stores/social-links", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer mock-token")
	req.Header.Set("Accept-Language", "en")

	resp, err := suite.app.Test(req, -1)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), 400, resp.StatusCode)

	var response map[string]interface{}
	assert.NoError(suite.T(), json.NewDecoder(resp.Body).Decode(&response))
	assert.Equal(suite.T(), false, response["success"])
}

// func (suite *StoreOwnerHandlerTestSuite) TestCreateSocialLink_ValidationError() {
// 	storeID := uuid.New()
// 	ownerID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000") // Matches mock middleware

// 	// Mock store response for GetMyStore
// 	mockStore := &dto.StoreResponse{
// 		ID: storeID,
// 	}
// 	suite.mockService.On("GetMyStore", mock.Anything, ownerID, "en").Return(mockStore, nil)

// 	request := dto.CreateSocialLinkRequest{
// 		Type:  "invalid", // Invalid type should fail validation
// 		Value: "https://example.com",
// 	}

// 	reqBody, _ := json.Marshal(request)
// 	req := httptest.NewRequest("POST", "/api/v1/stores/social-links", bytes.NewReader(reqBody))
// 	req.Header.Set("Content-Type", "application/json")
// 	req.Header.Set("Authorization", "Bearer mock-token")
// 	req.Header.Set("Accept-Language", "en")

// 	resp, err := suite.app.Test(req, -1)
// 	assert.NoError(suite.T(), err)
// 	assert.Equal(suite.T(), 422, resp.StatusCode)

// 	var response map[string]interface{}
// 	json.NewDecoder(resp.Body).Decode(&response)
// 	assert.Equal(suite.T(), false, response["success"])
// }

func (suite *StoreOwnerHandlerTestSuite) TestUpdateSocialLink_Success() {
	storeID := uuid.New()
	linkID := uuid.New()
	ownerID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000") // Matches mock middleware

	// Mock store response for GetMyStore
	mockStore := &dto.StoreResponse{
		ID: storeID,
	}
	suite.mockService.On("GetMyStore", mock.Anything, ownerID, "en").Return(mockStore, nil)

	request := dto.UpdateSocialLinkRequest{
		Type:  "instagram",
		Value: "https://instagram.com/updated",
	}

	suite.mockService.On("UpdateSocialLink", mock.Anything, storeID, linkID, models.SocialLinkTypeInstagram, "https://instagram.com/updated", (*string)(nil), ownerID, "en").Return(nil)

	reqBody, _ := json.Marshal(request)
	req := httptest.NewRequest("PUT", "/api/v1/stores/social-links/"+linkID.String(), bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer mock-token")
	req.Header.Set("Accept-Language", "en")

	resp, err := suite.app.Test(req, -1)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), 200, resp.StatusCode)

	var response map[string]interface{}
	assert.NoError(suite.T(), json.NewDecoder(resp.Body).Decode(&response))
	assert.Equal(suite.T(), true, response["success"])
	suite.mockService.AssertExpectations(suite.T())
}

func (suite *StoreOwnerHandlerTestSuite) TestDeleteSocialLink_Success() {
	storeID := uuid.New()
	linkID := uuid.New()
	ownerID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000") // Matches mock middleware

	// Mock store response for GetMyStore
	mockStore := &dto.StoreResponse{
		ID: storeID,
	}
	suite.mockService.On("GetMyStore", mock.Anything, ownerID, "en").Return(mockStore, nil)

	suite.mockService.On("DeleteSocialLink", mock.Anything, storeID, linkID, ownerID, "en").Return(nil)

	req := httptest.NewRequest("DELETE", "/api/v1/stores/social-links/"+linkID.String(), nil)
	req.Header.Set("Authorization", "Bearer mock-token")
	req.Header.Set("Accept-Language", "en")

	resp, err := suite.app.Test(req, -1)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), 200, resp.StatusCode)

	var response map[string]interface{}
	assert.NoError(suite.T(), json.NewDecoder(resp.Body).Decode(&response))
	assert.Equal(suite.T(), true, response["success"])
	suite.mockService.AssertExpectations(suite.T())
}

func (suite *StoreOwnerHandlerTestSuite) TestCreateSocialLink_InvalidStoreID() {
	ownerID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000") // Matches mock middleware

	// Mock GetMyStore to return an error (store not found)
	suite.mockService.On("GetMyStore", mock.Anything, ownerID, "en").Return(nil, apperrors.ErrStoreNotFound)

	req := httptest.NewRequest("POST", "/api/v1/stores/social-links", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer mock-token")
	req.Header.Set("Accept-Language", "en")

	resp, err := suite.app.Test(req, -1)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), 404, resp.StatusCode)

	var response map[string]interface{}
	assert.NoError(suite.T(), json.NewDecoder(resp.Body).Decode(&response))
	assert.Equal(suite.T(), false, response["success"])
}

func TestStoreOwnerHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(StoreOwnerHandlerTestSuite))
}
