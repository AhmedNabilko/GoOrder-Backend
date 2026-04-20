package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	bannermodels "github.com/robaa12/goorder-backend/internal/modules/banners/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newMockRepo(t *testing.T) (*GORMBannerRepository, sqlmock.Sqlmock, func()) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	dialector := postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true})
	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}

	cleanup := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
		_ = sqlDB.Close()
	}

	return &GORMBannerRepository{db: db}, mock, cleanup
}

func TestList_AppliesCityAndStatusFilters(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	cityID := uuid.New()
	isActive := true
	now := time.Now()
	bannerID := uuid.New()

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "banners" WHERE city_id = $1 AND is_active = $2 AND "banners"."deleted_at" IS NULL`)).
		WithArgs(cityID, isActive).
		WillReturnRows(countRows)

	dataRows := sqlmock.NewRows([]string{"id", "city_id", "is_active", "display_order", "created_at", "updated_at"}).
		AddRow(bannerID, cityID, true, 1, now, now)
	mock.ExpectQuery(`SELECT \* FROM "banners"`).WillReturnRows(dataRows)

	translationRows := sqlmock.NewRows([]string{"id", "banner_id", "field", "lang", "value", "created_at", "updated_at"})
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "banner_translations" WHERE "banner_translations"."banner_id" = $1 AND "banner_translations"."deleted_at" IS NULL`)).
		WithArgs(bannerID).
		WillReturnRows(translationRows)

	items, total, err := repo.List(context.Background(), ListFilter{
		CityID:   &cityID,
		IsActive: &isActive,
		Page:     2,
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 {
		t.Fatalf("total = %d, want 1", total)
	}
	if len(items) != 1 {
		t.Fatalf("len(items) = %d, want 1", len(items))
	}
	if items[0].CityID != cityID {
		t.Fatalf("city_id = %s, want %s", items[0].CityID, cityID)
	}
}

func TestListByCityActive_ReturnsOnlyActiveInExpectedOrder(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	cityID := uuid.New()
	now := time.Now()
	firstID := uuid.New()
	secondID := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "city_id", "is_active", "display_order", "created_at", "updated_at"}).
		AddRow(firstID, cityID, true, 1, now, now).
		AddRow(secondID, cityID, true, nil, now.Add(-time.Minute), now.Add(-time.Minute))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "banners" WHERE city_id = $1 AND is_active = $2 AND "banners"."deleted_at" IS NULL ORDER BY display_order ASC NULLS LAST,created_at DESC`)).
		WithArgs(cityID, true).
		WillReturnRows(rows)

	translationRows := sqlmock.NewRows([]string{"id", "banner_id", "field", "lang", "value", "created_at", "updated_at"})
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "banner_translations" WHERE "banner_translations"."banner_id" IN ($1,$2) AND "banner_translations"."deleted_at" IS NULL`)).
		WithArgs(firstID, secondID).
		WillReturnRows(translationRows)

	items, err := repo.ListByCityActive(context.Background(), cityID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].ID != firstID {
		t.Fatalf("first id = %s, want %s", items[0].ID, firstID)
	}
	if items[1].ID != secondID {
		t.Fatalf("second id = %s, want %s", items[1].ID, secondID)
	}
	if !items[0].IsActive || !items[1].IsActive {
		t.Fatal("expected all returned banners to be active")
	}
}

func TestUpsertTranslations_UpsertsRowsByUniqueKey(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	bannerID := uuid.New()
	rows := []bannermodels.BannerTranslation{
		{BannerID: bannerID, Field: "heading", Lang: "en", Value: "Weekend offers"},
		{BannerID: bannerID, Field: "cta_action_text", Lang: "ar", Value: "تسوق الآن"},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "banner_translations"`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(uuid.New(), time.Now(), time.Now()).
			AddRow(uuid.New(), time.Now(), time.Now()))
	mock.ExpectCommit()

	if err := repo.UpsertTranslations(context.Background(), rows); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

var _ BannerRepository = (*GORMBannerRepository)(nil)
var _ = bannermodels.Banner{}
