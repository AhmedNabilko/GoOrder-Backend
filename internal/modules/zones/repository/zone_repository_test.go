package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/zones/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type ZoneRepositoryTestSuite struct {
	suite.Suite
	mock sqlmock.Sqlmock
	db   *gorm.DB
	repo ZoneRepository
}

func (s *ZoneRepositoryTestSuite) SetupTest() {
	sqlDB, mock, err := sqlmock.New()
	s.Require().NoError(err)

	dialector := postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	})

	db, err := gorm.Open(dialector, &gorm.Config{})
	s.Require().NoError(err)

	s.mock = mock
	s.db = db
	s.repo = NewZoneRepository(db)
}

func (s *ZoneRepositoryTestSuite) TearDownTest() {
	s.mock.ExpectClose()
	sqlDB, _ := s.db.DB()
	sqlDB.Close()
}

func (s *ZoneRepositoryTestSuite) TestCreateZone_Success() {
	ctx := context.Background()
	z := &models.Zone{
		Name:   "Central",
		CityID: uuid.New(),
	}

	s.mock.ExpectBegin()
	s.mock.ExpectQuery(`INSERT INTO "zones"`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(uuid.New(), time.Now(), time.Now()))
	s.mock.ExpectCommit()

	err := s.repo.Create(ctx, z)
	assert.NoError(s.T(), err)
}

func (s *ZoneRepositoryTestSuite) TestCreateZone_Error() {
	ctx := context.Background()
	z := &models.Zone{Name: "X", CityID: uuid.New()}

	s.mock.ExpectBegin()
	s.mock.ExpectQuery(`INSERT INTO "zones"`).WillReturnError(errors.New("insert failed"))
	s.mock.ExpectRollback()

	err := s.repo.Create(ctx, z)
	assert.Error(s.T(), err)
}

func (s *ZoneRepositoryTestSuite) TestGetByID_Success() {
	ctx := context.Background()
	zid := uuid.New()
	cid := uuid.New()

	zoneRows := sqlmock.NewRows([]string{"id", "name", "city_id", "latitude", "longitude", "created_at", "updated_at"}).
		AddRow(zid, "Central", cid, nil, nil, time.Now(), time.Now())

	// GORM issues the id and a LIMIT argument when using First(), so accept any args.
	s.mock.ExpectQuery(`SELECT .* FROM "zones"`).WillReturnRows(zoneRows)

	cityRows := sqlmock.NewRows([]string{"id", "country_code", "country_name", "currency_code", "latitude", "longitude", "created_at", "updated_at"}).
		AddRow(cid, "EG", "Egypt", "EGP", 0.0, 0.0, time.Now(), time.Now())

	s.mock.ExpectQuery(`SELECT .* FROM "cities"`).WillReturnRows(cityRows)

	got, err := s.repo.GetByID(ctx, zid)
	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), got)
	assert.Equal(s.T(), "Central", got.Name)
	assert.NotNil(s.T(), got.City)
	assert.Equal(s.T(), cid, got.City.ID)
}

func (s *ZoneRepositoryTestSuite) TestGetByID_NotFound() {
	ctx := context.Background()
	zid := uuid.New()

	s.mock.ExpectQuery(`SELECT .* FROM "zones"`).WillReturnRows(sqlmock.NewRows([]string{}))

	got, err := s.repo.GetByID(ctx, zid)
	assert.Error(s.T(), err)
	assert.Nil(s.T(), got)
	assert.True(s.T(), errors.Is(err, gorm.ErrRecordNotFound))
}

func (s *ZoneRepositoryTestSuite) TestList_Success() {
	ctx := context.Background()
	cid := uuid.New()

	// count
	s.mock.ExpectQuery(`SELECT count\(.*\) FROM "zones"`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	// rows
	rows := sqlmock.NewRows([]string{"id", "name", "city_id", "latitude", "longitude", "created_at", "updated_at"}).
		AddRow(uuid.New(), "Central", cid, nil, nil, time.Now(), time.Now()).
		AddRow(uuid.New(), "West", cid, nil, nil, time.Now(), time.Now())

	s.mock.ExpectQuery(`SELECT .* FROM "zones"`).WillReturnRows(rows)

	// preload cities
	cityRows := sqlmock.NewRows([]string{"id", "country_code", "country_name", "currency_code", "latitude", "longitude", "created_at", "updated_at"}).
		AddRow(cid, "EG", "Egypt", "EGP", 0.0, 0.0, time.Now(), time.Now())

	s.mock.ExpectQuery(`SELECT .* FROM "cities"`).WillReturnRows(cityRows)

	res, total, err := s.repo.List(ctx, ListFilter{Page: 1, Limit: 10})
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), int64(2), total)
	assert.Len(s.T(), res, 2)
}

func (s *ZoneRepositoryTestSuite) TestList_SearchFilter() {
	ctx := context.Background()

	s.mock.ExpectQuery(`SELECT count\(.*\) FROM "zones" WHERE .*name LIKE`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	cid := uuid.New()
	rows := sqlmock.NewRows([]string{"id", "name", "city_id", "latitude", "longitude", "created_at", "updated_at"}).
		AddRow(uuid.New(), "Cent", cid, nil, nil, time.Now(), time.Now())
	s.mock.ExpectQuery(`SELECT .* FROM "zones" WHERE .*name LIKE`).WillReturnRows(rows)

	s.mock.ExpectQuery(`SELECT .* FROM "cities"`).WillReturnRows(sqlmock.NewRows([]string{"id", "country_code", "country_name", "currency_code", "latitude", "longitude", "created_at", "updated_at"}).AddRow(cid, "EG", "Egypt", "EGP", 0.0, 0.0, time.Now(), time.Now()))

	res, total, err := s.repo.List(ctx, ListFilter{Search: "Cent", Page: 1, Limit: 10})
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), int64(1), total)
	assert.Len(s.T(), res, 1)
}

func (s *ZoneRepositoryTestSuite) TestUpdate_Success() {
	ctx := context.Background()
	z := &models.Zone{Name: "New"}
	z.ID = uuid.New()

	s.mock.ExpectBegin()
	s.mock.ExpectExec(`UPDATE .*zones`).WillReturnResult(sqlmock.NewResult(1, 1))
	s.mock.ExpectCommit()

	err := s.repo.Update(ctx, z)
	assert.NoError(s.T(), err)
}

func (s *ZoneRepositoryTestSuite) TestUpdate_Error() {
	ctx := context.Background()
	z := &models.Zone{Name: "New"}
	z.ID = uuid.New()

	s.mock.ExpectBegin()
	s.mock.ExpectExec(`UPDATE .*zones`).WillReturnError(errors.New("update failed"))
	s.mock.ExpectRollback()

	err := s.repo.Update(ctx, z)
	assert.Error(s.T(), err)
}

func TestZoneRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(ZoneRepositoryTestSuite))
}
