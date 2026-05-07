package services

import (
	"context"
	"mime/multipart"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
)

// AdminStoreService defines operations allowed for store admins
type AdminStoreService interface {
	AdminUpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminUpdateStoreRequest, lang string) (*dto.StoreResponse, error)
	AdminAddStoreGalleryImage(ctx context.Context, storeID uuid.UUID, file *multipart.FileHeader, lang string) (*dto.GalleryImageResponse, error)
	AdminDeleteStoreGalleryImage(ctx context.Context, storeID uuid.UUID, imageID uuid.UUID, lang string) error
	CreateAdminStore(ctx context.Context, req *dto.AdminStoreCreateRequest, lang string) (*dto.AdminStoreResponse, error)
	AdminGetStoreByID(ctx context.Context, id uuid.UUID, lang string) (*dto.StoreResponse, error)
	ApproveStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminApproveRequest, lang string) (*dto.StoreResponse, error)
	RejectStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminRejectRequest, lang string) (*dto.StoreResponse, error)
	SuspendStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminSuspendRequest, lang string) (*dto.StoreResponse, error)
	RestoreStore(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreResponse, error)
	GetAllStores(ctx context.Context, filter repository.StoreFilter) ([]dto.StoreResponse, int64, error)
	ToggleFeatured(ctx context.Context, storeID uuid.UUID, isFeatured bool, lang string) (*dto.StoreResponse, error)
	AdminToggleOpen(ctx context.Context, storeID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error)
	GetStoreStatusReason(ctx context.Context, storeID uuid.UUID) (*dto.StoreStatusReasonResponse, error)
}

// OwnerStoreService defines operations allowed for store owners
type OwnerStoreService interface {
	CreateStore(ctx context.Context, req *dto.CreateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error)
	UpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.UpdateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error)
	GetMyStore(ctx context.Context, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error)
	ToggleOpen(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error)
	AdminToggleOpen(ctx context.Context, storeID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error)
	AddStoreGalleryImage(ctx context.Context, storeID uuid.UUID, file *multipart.FileHeader, ownerID uuid.UUID, lang string) (*dto.GalleryImageResponse, error)
	DeleteStoreGalleryImage(ctx context.Context, storeID uuid.UUID, imageID uuid.UUID, ownerID uuid.UUID, lang string) error
	UpdateGalleryImageSortOrder(ctx context.Context, storeID uuid.UUID, imageID uuid.UUID, sortOrder int, ownerID uuid.UUID, lang string) error
	CreateSocialLink(ctx context.Context, storeID uuid.UUID, linkType models.SocialLinkType, value string, customName *string, ownerID uuid.UUID, lang string) (*dto.SocialLinkResponse, error)
	UpdateSocialLink(ctx context.Context, storeID uuid.UUID, linkID uuid.UUID, linkType models.SocialLinkType, value string, customName *string, ownerID uuid.UUID, lang string) error
	DeleteSocialLink(ctx context.Context, storeID uuid.UUID, linkID uuid.UUID, ownerID uuid.UUID, lang string) error
	DeleteStore(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID) error
	GetMyStoreStatusReason(ctx context.Context, ownerID uuid.UUID) (*dto.StoreStatusReasonResponse, error)
}

// PublicStoreService defines operations allowed for public users
type PublicStoreService interface {
	GetStoreByID(ctx context.Context, id uuid.UUID, lang string, userLat, userLng *float64, userID uuid.UUID) (*dto.StoreResponse, error)
	ListStores(ctx context.Context, req *dto.StoreSearchRequest) (*dto.StoreListResponse, error)
	GetCategories(ctx context.Context, lang string) ([]dto.StoreCategoryResponse, error)
}
