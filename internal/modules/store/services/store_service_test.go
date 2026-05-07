package services

import (
	"context"
	"testing"

	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

type MockStoreRepository struct {
	mock.Mock
}

func (m *MockStoreRepository) Create(ctx context.Context, store *models.Store, translations []models.StoreTranslation, optionalCategoryIDs []uuid.UUID) error {
	args := m.Called(ctx, store, translations, optionalCategoryIDs)
	return args.Error(0)
}

func (m *MockStoreRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, store *models.Store, translations []models.StoreTranslation, optionalCategoryIDs []uuid.UUID) error {
	args := m.Called(ctx, tx, store, translations, optionalCategoryIDs)
	return args.Error(0)
}

func (m *MockStoreRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Store, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Store), args.Error(1)
}

func (m *MockStoreRepository) GetByOwnerID(ctx context.Context, ownerID uuid.UUID) (*models.Store, error) {
	args := m.Called(ctx, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Store), args.Error(1)
}

func (m *MockStoreRepository) List(ctx context.Context, filter repository.StoreFilter) ([]models.Store, int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]models.Store), args.Get(1).(int64), args.Error(2)
}

func (m *MockStoreRepository) SearchByLocation(ctx context.Context, lat, lng, radiusKM float64, filter repository.StoreFilter) ([]models.Store, int64, error) {
	args := m.Called(ctx, lat, lng, radiusKM, filter)
	return args.Get(0).([]models.Store), args.Get(1).(int64), args.Error(2)
}

func (m *MockStoreRepository) Update(ctx context.Context, store *models.Store) error {
	args := m.Called(ctx, store)
	return args.Error(0)
}

func (m *MockStoreRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.StoreStatus, reason *string) error {
	args := m.Called(ctx, id, status, reason)
	return args.Error(0)
}

func (m *MockStoreRepository) ToggleOpen(ctx context.Context, id uuid.UUID, isOpen bool) error {
	args := m.Called(ctx, id, isOpen)
	return args.Error(0)
}

func (m *MockStoreRepository) UpdateImage(ctx context.Context, id uuid.UUID, imageType string, imageURL string) error {
	args := m.Called(ctx, id, imageType, imageURL)
	return args.Error(0)
}

func (m *MockStoreRepository) UpdateRating(ctx context.Context, id uuid.UUID, rating float64, totalReviews int) error {
	args := m.Called(ctx, id, rating, totalReviews)
	return args.Error(0)
}
func (m *MockStoreRepository) UpdateTotalOrders(ctx context.Context, id uuid.UUID, totalOrders int) error {
	args := m.Called(ctx, id, totalOrders)
	return args.Error(0)
}
func (m *MockStoreRepository) UpdateTotalOrdersWithTx(ctx context.Context, tx *gorm.DB, id uuid.UUID, totalOrders int) error {
	args := m.Called(ctx, tx, id, totalOrders)
	return args.Error(0)
}
func (m *MockStoreRepository) IncrementTotalOrders(ctx context.Context, id uuid.UUID, delta int) error {
	args := m.Called(ctx, id, delta)
	return args.Error(0)
}
func (m *MockStoreRepository) IncrementTotalOrdersWithTx(ctx context.Context, tx *gorm.DB, id uuid.UUID, delta int) error {
	args := m.Called(ctx, tx, id, delta)
	return args.Error(0)
}

func (m *MockStoreRepository) UpsertTranslations(ctx context.Context, translations []models.StoreTranslation) error {
	args := m.Called(ctx, translations)
	return args.Error(0)
}

func (m *MockStoreRepository) ReplaceCategories(ctx context.Context, storeID uuid.UUID, categoryIDs []uuid.UUID) error {
	args := m.Called(ctx, storeID, categoryIDs)
	return args.Error(0)
}

func (m *MockStoreRepository) CreateGalleryImage(ctx context.Context, image *models.StoreGalleryImage) error {
	args := m.Called(ctx, image)
	return args.Error(0)
}

func (m *MockStoreRepository) DeleteGalleryImage(ctx context.Context, id uuid.UUID, storeID uuid.UUID) error {
	args := m.Called(ctx, id, storeID)
	return args.Error(0)
}

func (m *MockStoreRepository) ListGalleryImages(ctx context.Context, storeID uuid.UUID) ([]models.StoreGalleryImage, error) {
	args := m.Called(ctx, storeID)
	return args.Get(0).([]models.StoreGalleryImage), args.Error(1)
}

func (m *MockStoreRepository) CountGalleryImages(ctx context.Context, storeID uuid.UUID) (int64, error) {
	args := m.Called(ctx, storeID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockStoreRepository) UpdateGalleryImageSortOrder(ctx context.Context, id uuid.UUID, storeID uuid.UUID, sortOrder int) error {
	args := m.Called(ctx, id, storeID, sortOrder)
	return args.Error(0)
}

func (m *MockStoreRepository) CreateSocialLink(ctx context.Context, link *models.StoreSocialLink) error {
	args := m.Called(ctx, link)
	return args.Error(0)
}

func (m *MockStoreRepository) UpdateSocialLink(ctx context.Context, id uuid.UUID, storeID uuid.UUID, linkType models.SocialLinkType, value string, customName *string) error {
	args := m.Called(ctx, id, storeID, linkType, value, customName)
	return args.Error(0)
}

func (m *MockStoreRepository) DeleteSocialLink(ctx context.Context, id uuid.UUID, storeID uuid.UUID) error {
	args := m.Called(ctx, id, storeID)
	return args.Error(0)
}

func (m *MockStoreRepository) ListSocialLinks(ctx context.Context, storeID uuid.UUID) ([]models.StoreSocialLink, error) {
	args := m.Called(ctx, storeID)
	return args.Get(0).([]models.StoreSocialLink), args.Error(1)
}

func (m *MockStoreRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockStoreRepository) GetTranslations(ctx context.Context, storeID uuid.UUID) ([]models.StoreTranslation, error) {
	args := m.Called(ctx, storeID)
	return args.Get(0).([]models.StoreTranslation), args.Error(1)
}

func (m *MockStoreRepository) OwnerHasStore(ctx context.Context, ownerID uuid.UUID) (bool, error) {
	args := m.Called(ctx, ownerID)
	return args.Get(0).(bool), args.Error(1)
}

func (m *MockStoreRepository) GetDB() *gorm.DB {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*gorm.DB)
}

type StoreServiceTestSuite struct {
	suite.Suite
	mockRepo *MockStoreRepository
	service  OwnerStoreService
	ctx      context.Context
	storeID  uuid.UUID
	ownerID  uuid.UUID
}

func (suite *StoreServiceTestSuite) SetupTest() {
	suite.mockRepo = new(MockStoreRepository)
	suite.service = &storeServiceBase{
		storeRepo: suite.mockRepo,
	}
	suite.ctx = context.Background()
	suite.storeID = uuid.New()
	suite.ownerID = uuid.New()
}

func (suite *StoreServiceTestSuite) TestCreateSocialLink_Success() {
	// Setup
	linkType := models.SocialLinkTypeFacebook
	value := "https://facebook.com/test"
	customName := (*string)(nil)

	store := &models.Store{
		BaseModel: commonModels.BaseModel{ID: suite.storeID},
		OwnerID:   suite.ownerID,
	}

	suite.mockRepo.On("GetByOwnerID", suite.ctx, suite.ownerID).Return(store, nil)
	suite.mockRepo.On("CreateSocialLink", suite.ctx, mock.MatchedBy(func(link *models.StoreSocialLink) bool {
		return link.StoreID == suite.storeID &&
			link.Type == linkType &&
			link.Value == value &&
			link.CustomName == customName
	})).Return(nil)

	// Execute
	result, err := suite.service.CreateSocialLink(suite.ctx, suite.storeID, linkType, value, customName, suite.ownerID, "en")

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), string(linkType), result.Type)
	assert.Equal(suite.T(), value, result.Value)
	assert.Equal(suite.T(), customName, result.CustomName)
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *StoreServiceTestSuite) TestCreateSocialLink_CustomType_RequiresCustomName() {
	// Setup
	linkType := models.SocialLinkTypeCustom
	value := "https://example.com"
	customName := (*string)(nil) // nil should fail

	store := &models.Store{
		BaseModel: commonModels.BaseModel{ID: suite.storeID},
		OwnerID:   suite.ownerID,
	}

	suite.mockRepo.On("GetByOwnerID", suite.ctx, suite.ownerID).Return(store, nil)

	// Execute
	result, err := suite.service.CreateSocialLink(suite.ctx, suite.storeID, linkType, value, customName, suite.ownerID, "en")

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "Custom name is required")
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *StoreServiceTestSuite) TestCreateSocialLink_CustomType_Success() {
	// Setup
	linkType := models.SocialLinkTypeCustom
	value := "https://example.com"
	customNameStr := "My Custom Link"
	customName := &customNameStr

	store := &models.Store{
		BaseModel: commonModels.BaseModel{ID: suite.storeID},
		OwnerID:   suite.ownerID,
	}

	suite.mockRepo.On("GetByOwnerID", suite.ctx, suite.ownerID).Return(store, nil)
	suite.mockRepo.On("CreateSocialLink", suite.ctx, mock.MatchedBy(func(link *models.StoreSocialLink) bool {
		return link.StoreID == suite.storeID &&
			link.Type == linkType &&
			link.Value == value &&
			link.CustomName != nil && *link.CustomName == customNameStr
	})).Return(nil)

	// Execute
	result, err := suite.service.CreateSocialLink(suite.ctx, suite.storeID, linkType, value, customName, suite.ownerID, "en")

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), string(linkType), result.Type)
	assert.Equal(suite.T(), value, result.Value)
	assert.NotNil(suite.T(), result.CustomName)
	assert.Equal(suite.T(), customNameStr, *result.CustomName)
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *StoreServiceTestSuite) TestCreateSocialLink_StoreNotFound() {
	linkType := models.SocialLinkTypeFacebook
	value := "https://facebook.com/test"

	suite.mockRepo.On("GetByOwnerID", suite.ctx, suite.ownerID).Return(nil, gorm.ErrRecordNotFound)

	// Execute
	result, err := suite.service.CreateSocialLink(suite.ctx, suite.storeID, linkType, value, nil, suite.ownerID, "en")

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *StoreServiceTestSuite) TestCreateSocialLink_Forbidden() {
	linkType := models.SocialLinkTypeFacebook
	value := "https://facebook.com/test"

	store := &models.Store{
		BaseModel: commonModels.BaseModel{ID: uuid.New()}, // Different store ID
		OwnerID:   suite.ownerID,
	}

	suite.mockRepo.On("GetByOwnerID", suite.ctx, suite.ownerID).Return(store, nil)

	// Execute
	result, err := suite.service.CreateSocialLink(suite.ctx, suite.storeID, linkType, value, nil, suite.ownerID, "en")

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "You do not own this store")
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *StoreServiceTestSuite) TestCreateSocialLink_InvalidType() {
	linkType := models.SocialLinkType("invalid")
	value := "https://example.com"

	store := &models.Store{
		BaseModel: commonModels.BaseModel{ID: suite.storeID},
		OwnerID:   suite.ownerID,
	}

	suite.mockRepo.On("GetByOwnerID", suite.ctx, suite.ownerID).Return(store, nil)

	// Execute
	result, err := suite.service.CreateSocialLink(suite.ctx, suite.storeID, linkType, value, nil, suite.ownerID, "en")

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "Invalid social link type")
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *StoreServiceTestSuite) TestCreateSocialLink_EmptyValue() {
	linkType := models.SocialLinkTypeFacebook
	value := "   " // Empty after trimming

	store := &models.Store{
		BaseModel: commonModels.BaseModel{ID: suite.storeID},
		OwnerID:   suite.ownerID,
	}

	suite.mockRepo.On("GetByOwnerID", suite.ctx, suite.ownerID).Return(store, nil)

	// Execute
	result, err := suite.service.CreateSocialLink(suite.ctx, suite.storeID, linkType, value, nil, suite.ownerID, "en")

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "Social link value cannot be empty")
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *StoreServiceTestSuite) TestUpdateSocialLink_Success() {
	linkID := uuid.New()
	linkType := models.SocialLinkTypeInstagram
	value := "https://instagram.com/updated"
	customName := (*string)(nil)

	store := &models.Store{
		BaseModel: commonModels.BaseModel{ID: suite.storeID},
		OwnerID:   suite.ownerID,
	}

	suite.mockRepo.On("GetByOwnerID", suite.ctx, suite.ownerID).Return(store, nil)
	suite.mockRepo.On("UpdateSocialLink", suite.ctx, linkID, suite.storeID, linkType, value, customName).Return(nil)

	// Execute
	err := suite.service.UpdateSocialLink(suite.ctx, suite.storeID, linkID, linkType, value, customName, suite.ownerID, "en")

	// Assert
	assert.NoError(suite.T(), err)
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *StoreServiceTestSuite) TestDeleteSocialLink_Success() {
	linkID := uuid.New()

	store := &models.Store{
		BaseModel: commonModels.BaseModel{ID: suite.storeID},
		OwnerID:   suite.ownerID,
	}

	suite.mockRepo.On("GetByOwnerID", suite.ctx, suite.ownerID).Return(store, nil)
	suite.mockRepo.On("DeleteSocialLink", suite.ctx, linkID, suite.storeID).Return(nil)

	// Execute
	err := suite.service.DeleteSocialLink(suite.ctx, suite.storeID, linkID, suite.ownerID, "en")

	// Assert
	assert.NoError(suite.T(), err)
	suite.mockRepo.AssertExpectations(suite.T())
}

func TestStoreServiceTestSuite(t *testing.T) {
	suite.Run(t, new(StoreServiceTestSuite))
}
