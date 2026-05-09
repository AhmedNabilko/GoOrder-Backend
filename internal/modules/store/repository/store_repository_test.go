package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type StoreRepositoryTestSuite struct {
	suite.Suite
	mock sqlmock.Sqlmock
	db   *gorm.DB
	repo StoreRepository
}

func (suite *StoreRepositoryTestSuite) SetupTest() {
	sqlDB, mock, err := sqlmock.New()
	suite.Require().NoError(err)

	dialector := postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	})

	db, err := gorm.Open(dialector, &gorm.Config{})
	suite.Require().NoError(err)

	suite.mock = mock
	suite.db = db
	suite.repo = NewStoreRepository(db)
}

func (suite *StoreRepositoryTestSuite) TearDownTest() {
	suite.mock.ExpectClose()
	sqlDB, _ := suite.db.DB()
	sqlDB.Close()
}

func (suite *StoreRepositoryTestSuite) TestCreateSocialLink() {
	ctx := context.Background()
	link := &models.StoreSocialLink{
		StoreID:    uuid.New(),
		Type:       models.SocialLinkTypeFacebook,
		Value:      "https://facebook.com/test",
		CustomName: nil,
	}

	suite.mock.ExpectBegin()
	suite.mock.ExpectQuery(`INSERT INTO "store_social_links" \("deleted_at","store_id","type","value","custom_name","id"\) VALUES \(\$1,\$2,\$3,\$4,\$5,\$6\) RETURNING "id","created_at","updated_at"`).
		WithArgs(nil, link.StoreID, link.Type, link.Value, link.CustomName, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(uuid.New(), time.Now(), time.Now()))
	suite.mock.ExpectCommit()

	err := suite.repo.CreateSocialLink(ctx, link)
	assert.NoError(suite.T(), err)
}

func (suite *StoreRepositoryTestSuite) TestUpdateSocialLink() {
	ctx := context.Background()
	linkID := uuid.New()
	storeID := uuid.New()
	linkType := models.SocialLinkTypeInstagram
	value := "https://instagram.com/test"
	customName := stringPtr("My Instagram")

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec(`UPDATE "store_social_links" SET "custom_name"=\$1,"type"=\$2,"value"=\$3,"updated_at"=\$4 WHERE \(id = \$5 AND store_id = \$6\) AND "store_social_links"."deleted_at" IS NULL`).
		WithArgs(customName, linkType, value, sqlmock.AnyArg(), linkID, storeID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	suite.mock.ExpectCommit()

	err := suite.repo.UpdateSocialLink(ctx, linkID, storeID, linkType, value, customName)
	assert.NoError(suite.T(), err)
}

func (suite *StoreRepositoryTestSuite) TestDeleteSocialLink() {
	ctx := context.Background()
	linkID := uuid.New()
	storeID := uuid.New()

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec(`UPDATE "store_social_links" SET "deleted_at"=\$1 WHERE \(id = \$2 AND store_id = \$3\) AND "store_social_links"."deleted_at" IS NULL`).
		WithArgs(sqlmock.AnyArg(), linkID, storeID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	suite.mock.ExpectCommit()

	err := suite.repo.DeleteSocialLink(ctx, linkID, storeID)
	assert.NoError(suite.T(), err)
}

func (suite *StoreRepositoryTestSuite) TestListSocialLinks() {
	ctx := context.Background()
	storeID := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "store_id", "type", "value", "custom_name", "created_at", "updated_at"}).
		AddRow(uuid.New(), storeID, "facebook", "https://fb.com/test", nil, time.Now(), time.Now()).
		AddRow(uuid.New(), storeID, "instagram", "https://ig.com/test", stringPtr("My IG"), time.Now(), time.Now())

	suite.mock.ExpectQuery(`SELECT \* FROM "store_social_links" WHERE store_id = \$1 AND "store_social_links"."deleted_at" IS NULL ORDER BY created_at ASC`).
		WithArgs(storeID).
		WillReturnRows(rows)

	links, err := suite.repo.ListSocialLinks(ctx, storeID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), links, 2)
	assert.Equal(suite.T(), models.SocialLinkTypeFacebook, links[0].Type)
	assert.Equal(suite.T(), models.SocialLinkTypeInstagram, links[1].Type)
	assert.Nil(suite.T(), links[0].CustomName)
	assert.NotNil(suite.T(), links[1].CustomName)
	assert.Equal(suite.T(), "My IG", *links[1].CustomName)
}

func (suite *StoreRepositoryTestSuite) TestGetByID_NotFound() {
	ctx := context.Background()
	storeID := uuid.New()

	suite.mock.ExpectQuery(`SELECT \* FROM "stores" WHERE id = \$1 AND "stores"."deleted_at" IS NULL ORDER BY "stores"."id" LIMIT \$2`).
		WithArgs(storeID, 1).
		WillReturnRows(sqlmock.NewRows([]string{}))

	store, err := suite.repo.GetByID(ctx, storeID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), store)
	assert.True(suite.T(), errors.Is(err, gorm.ErrRecordNotFound))
}

func (suite *StoreRepositoryTestSuite) TestUpdateStatus() {
	ctx := context.Background()
	storeID := uuid.New()
	status := models.StatusSuspended
	reason := stringPtr("Violation of terms")

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec(`UPDATE "stores" SET "rejection_reason"=\$1,"status"=\$2,"updated_at"=\$3 WHERE id = \$4 AND "stores"."deleted_at" IS NULL`).
		WithArgs(reason, status, sqlmock.AnyArg(), storeID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	suite.mock.ExpectCommit()

	err := suite.repo.UpdateStatus(ctx, storeID, status, reason)
	assert.NoError(suite.T(), err)
}

func (suite *StoreRepositoryTestSuite) TestToggleOpen() {
	ctx := context.Background()
	storeID := uuid.New()
	isOpen := true

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec(`UPDATE "stores" SET "is_open"=\$1,"updated_at"=\$2 WHERE id = \$3`).
		WithArgs(isOpen, sqlmock.AnyArg(), storeID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	suite.mock.ExpectCommit()

	err := suite.repo.ToggleOpen(ctx, storeID, isOpen)
	assert.NoError(suite.T(), err)
}

func (suite *StoreRepositoryTestSuite) TestUpdate_PersistsHasDeliveryFalse() {
	ctx := context.Background()
	storeID := uuid.New()

	store := &models.Store{
		BaseModel:             commonModels.BaseModel{ID: storeID},
		HasDelivery:           false,
		DeliveryFee:           nil,
		MinimumOrder:          nil,
		EstimatedDeliveryTime: nil,
	}

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec(`UPDATE "stores" SET .*"has_delivery"=\$[0-9]+.* WHERE id = \$[0-9]+ AND "stores"."deleted_at" IS NULL`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	suite.mock.ExpectCommit()

	err := suite.repo.Update(ctx, store)
	assert.NoError(suite.T(), err)
}

// Helper function
func stringPtr(s string) *string {
	return &s
}

func TestStoreRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(StoreRepositoryTestSuite))
}
