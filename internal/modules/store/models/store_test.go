package models

import (
	"testing"

	"github.com/google/uuid"
	commonmodels "github.com/robaa12/goorder-backend/internal/common/models"
	categorymodels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type StoreTestSuite struct {
	suite.Suite
}

func (suite *StoreTestSuite) TestTableName() {
	store := Store{}
	assert.Equal(suite.T(), "stores", store.TableName())
}

func (suite *StoreTestSuite) TestStoreStatusConstants() {
	assert.Equal(suite.T(), StoreStatus("pending"), StatusPending)
	assert.Equal(suite.T(), StoreStatus("approved"), StatusApproved)
	assert.Equal(suite.T(), StoreStatus("rejected"), StatusRejected)
	assert.Equal(suite.T(), StoreStatus("suspended"), StatusSuspended)
}

func (suite *StoreTestSuite) TestStoreUITypeConstants() {
	assert.Equal(suite.T(), StoreUIType("normal"), StoreUITypeNormal)
	assert.Equal(suite.T(), StoreUIType("quick"), StoreUITypeQuick)
}

func (suite *StoreTestSuite) TestIsApproved() {
	tests := []struct {
		name     string
		status   StoreStatus
		expected bool
	}{
		{"approved status", StatusApproved, true},
		{"pending status", StatusPending, false},
		{"rejected status", StatusRejected, false},
		{"suspended status", StatusSuspended, false},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			store := &Store{Status: tt.status}
			assert.Equal(t, tt.expected, store.IsApproved())
		})
	}
}

func (suite *StoreTestSuite) TestIsPending() {
	tests := []struct {
		name     string
		status   StoreStatus
		expected bool
	}{
		{"pending status", StatusPending, true},
		{"approved status", StatusApproved, false},
		{"rejected status", StatusRejected, false},
		{"suspended status", StatusSuspended, false},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			store := &Store{Status: tt.status}
			assert.Equal(t, tt.expected, store.IsPending())
		})
	}
}

func (suite *StoreTestSuite) TestStoreModelFields() {
	ownerID := uuid.New()
	categoryID := uuid.New()
	cityID := uuid.New()

	store := Store{
		OwnerID:     ownerID,
		Categories:  []categorymodels.Category{{BaseModel: commonmodels.BaseModel{ID: categoryID}}},
		CityID:      cityID,
		Status:      StatusApproved,
		Phone:       "+201001234567",
		Address:     "123 Test Street",
		Country:     "Egypt",
		IsOpen:      true,
		StoreUIType: StoreUITypeNormal,
	}

	assert.Equal(suite.T(), ownerID, store.OwnerID)
	assert.Len(suite.T(), store.Categories, 1)
	assert.Equal(suite.T(), categoryID, store.Categories[0].ID)
	assert.Equal(suite.T(), cityID, store.CityID)
	assert.Equal(suite.T(), StatusApproved, store.Status)
	assert.Equal(suite.T(), "+201001234567", store.Phone)
	assert.Equal(suite.T(), "123 Test Street", store.Address)
	assert.Equal(suite.T(), "Egypt", store.Country)
	assert.True(suite.T(), store.IsOpen)
	assert.Equal(suite.T(), StoreUITypeNormal, store.StoreUIType)
}

func TestStoreTestSuite(t *testing.T) {
	suite.Run(t, new(StoreTestSuite))
}
