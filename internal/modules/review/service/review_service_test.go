package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	reviewmodels "github.com/robaa12/goorder-backend/internal/modules/review/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	storeRepo "github.com/robaa12/goorder-backend/internal/modules/store/repository"
	"gorm.io/gorm"
)

type mockReviewRepository struct {
	createFn                    func(ctx context.Context, r *reviewmodels.Review) error
	getByReviewableIDFn         func(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int, sortBy, sortDir string) ([]reviewmodels.Review, int64, error)
	existsByUserAndReviewableFn func(ctx context.Context, userID uuid.UUID, reviewableID uuid.UUID, reviewableType string) (bool, error)
}

func (m *mockReviewRepository) Create(ctx context.Context, r *reviewmodels.Review) error {
	if m.createFn != nil {
		return m.createFn(ctx, r)
	}
	return nil
}

func (m *mockReviewRepository) GetByReviewableID(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int, sortBy, sortDir string) ([]reviewmodels.Review, int64, error) {
	if m.getByReviewableIDFn != nil {
		return m.getByReviewableIDFn(ctx, reviewableID, reviewableType, page, pageSize, sortBy, sortDir)
	}
	return nil, 0, errors.New("not implemented")
}

func (m *mockReviewRepository) GetByID(ctx context.Context, id uuid.UUID) (*reviewmodels.Review, error) {
	return nil, errors.New("not implemented")
}

func (m *mockReviewRepository) ExistsByUserAndReviewable(ctx context.Context, userID uuid.UUID, reviewableID uuid.UUID, reviewableType string) (bool, error) {
	if m.existsByUserAndReviewableFn != nil {
		return m.existsByUserAndReviewableFn(ctx, userID, reviewableID, reviewableType)
	}
	return false, nil
}

func (m *mockReviewRepository) Update(ctx context.Context, r *reviewmodels.Review) error {
	return nil
}

func (m *mockReviewRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockReviewRepository) RecalculateRating(ctx context.Context, reviewableID uuid.UUID, reviewableType string) (float64, int, error) {
	return 4.5, 3, nil
}

type mockStoreRepository struct {
	updateRatingFn func(ctx context.Context, id uuid.UUID, rating float64, totalReviews int) error
}

func (m *mockStoreRepository) Create(ctx context.Context, store *storemodels.Store, translations []storemodels.StoreTranslation, categoryIDs []uuid.UUID) error {
	return nil
}
func (m *mockStoreRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, store *storemodels.Store, translations []storemodels.StoreTranslation, categoryIDs []uuid.UUID) error {
	return nil
}
func (m *mockStoreRepository) GetByID(ctx context.Context, id uuid.UUID) (*storemodels.Store, error) {
	return nil, errors.New("not implemented")
}
func (m *mockStoreRepository) GetByOwnerID(ctx context.Context, ownerID uuid.UUID) (*storemodels.Store, error) {
	return nil, errors.New("not implemented")
}
func (m *mockStoreRepository) List(ctx context.Context, filter storeRepo.StoreFilter) ([]storemodels.Store, int64, error) {
	return nil, 0, nil
}
func (m *mockStoreRepository) SearchByLocation(ctx context.Context, lat, lng, radiusKM float64, filter storeRepo.StoreFilter) ([]storemodels.Store, int64, error) {
	return nil, 0, nil
}
func (m *mockStoreRepository) Update(ctx context.Context, store *storemodels.Store) error {
	return nil
}
func (m *mockStoreRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status storemodels.StoreStatus, reason *string) error {
	return nil
}
func (m *mockStoreRepository) ToggleOpen(ctx context.Context, id uuid.UUID, isOpen bool) error {
	return nil
}
func (m *mockStoreRepository) UpdateImage(ctx context.Context, id uuid.UUID, imageType string, imageURL string) error {
	return nil
}
func (m *mockStoreRepository) UpdateRating(ctx context.Context, id uuid.UUID, rating float64, totalReviews int) error {
	if m.updateRatingFn != nil {
		return m.updateRatingFn(ctx, id, rating, totalReviews)
	}
	return nil
}
func (m *mockStoreRepository) UpdateTotalOrders(ctx context.Context, id uuid.UUID, totalOrders int) error {
	return nil
}
func (m *mockStoreRepository) UpdateTotalOrdersWithTx(ctx context.Context, tx *gorm.DB, id uuid.UUID, totalOrders int) error {
	return nil
}
func (m *mockStoreRepository) IncrementTotalOrders(ctx context.Context, id uuid.UUID, delta int) error {
	return nil
}
func (m *mockStoreRepository) IncrementTotalOrdersWithTx(ctx context.Context, tx *gorm.DB, id uuid.UUID, delta int) error {
	return nil
}
func (m *mockStoreRepository) UpsertTranslations(ctx context.Context, translations []storemodels.StoreTranslation) error {
	return nil
}
func (m *mockStoreRepository) ReplaceCategories(ctx context.Context, storeID uuid.UUID, categoryIDs []uuid.UUID) error {
	return nil
}
func (m *mockStoreRepository) CreateGalleryImage(ctx context.Context, image *storemodels.StoreGalleryImage) error {
	return nil
}
func (m *mockStoreRepository) DeleteGalleryImage(ctx context.Context, id uuid.UUID, storeID uuid.UUID) error {
	return nil
}
func (m *mockStoreRepository) ListGalleryImages(ctx context.Context, storeID uuid.UUID) ([]storemodels.StoreGalleryImage, error) {
	return nil, nil
}
func (m *mockStoreRepository) CountGalleryImages(ctx context.Context, storeID uuid.UUID) (int64, error) {
	return 0, nil
}
func (m *mockStoreRepository) UpdateGalleryImageSortOrder(ctx context.Context, id uuid.UUID, storeID uuid.UUID, sortOrder int) error {
	return nil
}
func (m *mockStoreRepository) CreateSocialLink(ctx context.Context, link *storemodels.StoreSocialLink) error {
	return nil
}
func (m *mockStoreRepository) UpdateSocialLink(ctx context.Context, id uuid.UUID, storeID uuid.UUID, linkType storemodels.SocialLinkType, value string, customName *string) error {
	return nil
}
func (m *mockStoreRepository) DeleteSocialLink(ctx context.Context, id uuid.UUID, storeID uuid.UUID) error {
	return nil
}
func (m *mockStoreRepository) ListSocialLinks(ctx context.Context, storeID uuid.UUID) ([]storemodels.StoreSocialLink, error) {
	return nil, nil
}
func (m *mockStoreRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}
func (m *mockStoreRepository) GetTranslations(ctx context.Context, storeID uuid.UUID) ([]storemodels.StoreTranslation, error) {
	return nil, nil
}
func (m *mockStoreRepository) OwnerHasStore(ctx context.Context, ownerID uuid.UUID) (bool, error) {
	return false, nil
}
func (m *mockStoreRepository) GetDB() *gorm.DB {
	return nil
}

func TestReviewServiceCreateReview_SetsStoreType(t *testing.T) {
	storeID := uuid.New()
	userID := uuid.New()

	svc := &ReviewService{
		repo: &mockReviewRepository{
			existsByUserAndReviewableFn: func(ctx context.Context, uid uuid.UUID, rid uuid.UUID, rt string) (bool, error) {
				return false, nil // No existing review
			},
		},
		storeRepo: &mockStoreRepository{},
	}

	review, err := svc.CreateReview(context.Background(), storeID, userID, 5, "Great")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if review.ReviewableType != "store" {
		t.Fatalf("expected reviewable type store, got %q", review.ReviewableType)
	}
	if review.ReviewableID != storeID || review.UserID != userID {
		t.Fatalf("expected IDs to be set on created review")
	}
}

func TestReviewServiceListMallReviews_ReturnsPointers(t *testing.T) {
	mallID := uuid.New()
	svc := &ReviewService{
		repo: &mockReviewRepository{
			getByReviewableIDFn: func(ctx context.Context, reviewableID uuid.UUID, reviewableType string, page, pageSize int, sortBy, sortDir string) ([]reviewmodels.Review, int64, error) {
				if reviewableType != "mall" {
					t.Fatalf("expected type mall, got %q", reviewableType)
				}
				return []reviewmodels.Review{{Rating: 4, Comment: "Nice"}, {Rating: 5, Comment: "Excellent"}}, 2, nil
			},
		},
		storeRepo: &mockStoreRepository{},
	}

	items, total, err := svc.ListMallReviews(context.Background(), mallID, 1, 10, "", "")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if total != 2 {
		t.Fatalf("expected total 2, got %d", total)
	}
	if len(items) != 2 || items[0] == nil || items[1] == nil {
		t.Fatalf("expected pointer slice with 2 items")
	}
	if items[0].Comment != "Nice" || items[1].Comment != "Excellent" {
		t.Fatalf("unexpected comments in response")
	}
}

func TestReviewServiceCreateReview_DuplicateReviewRejected(t *testing.T) {
	storeID := uuid.New()
	userID := uuid.New()

	svc := &ReviewService{
		repo: &mockReviewRepository{
			existsByUserAndReviewableFn: func(ctx context.Context, uid uuid.UUID, rid uuid.UUID, rt string) (bool, error) {
				return true, nil // Review already exists
			},
		},
		storeRepo: &mockStoreRepository{},
	}

	review, err := svc.CreateReview(context.Background(), storeID, userID, 5, "Great")
	if err == nil {
		t.Fatalf("expected error for duplicate review, got nil")
	}
	if review != nil {
		t.Fatalf("expected nil review when duplicate exists")
	}
	// Check that a Conflict error is returned
	if err.Error() != "You have already reviewed this store" {
		t.Fatalf("expected conflict error, got: %v", err)
	}
}
