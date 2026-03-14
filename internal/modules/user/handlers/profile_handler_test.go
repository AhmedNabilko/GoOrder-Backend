package handlers

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"

	"github.com/robaa12/goorder-backend/internal/modules/user/dto"
)

// TestProfileResponse_DriverProfilePresent verifies that when a user has
// the driver role, the serialised ProfileResponse includes the driver_profile
// block with all expected fields.
func TestProfileResponse_DriverProfilePresent(t *testing.T) {
	cityID := uuid.New()
	commission := 15.5
	vehicleType := "motorcycle"
	plate := "ABC-1234"

	resp := dto.ProfileResponse{
		PublicUser: &usermodels.PublicUser{
			ID:            uuid.New(),
			Email:         "driver@example.com",
			FirstName:     "John",
			LastName:      "Doe",
			Role:          usermodels.RoleDriver,
			Status:        usermodels.StatusActive,
			EmailVerified: true,
			Language:      "en",
			CreatedAt:     time.Now(),
		},
		DriverProfile: &dto.DriverProfileInfo{
			AssignedCityID:      &cityID,
			MaxConcurrentOrders: 3,
			AvailabilityStatus:  "online",
			PlatformCommission:  &commission,
			VehicleType:         &vehicleType,
			LicensePlate:        &plate,
		},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal ProfileResponse: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	dp, ok := raw["driver_profile"]
	if !ok {
		t.Fatal("expected driver_profile key in response, got none")
	}

	dpMap, ok := dp.(map[string]interface{})
	if !ok {
		t.Fatal("driver_profile should be an object")
	}

	// Verify all expected fields exist
	for _, field := range []string{
		"assigned_city_id",
		"max_concurrent_orders",
		"availability_status",
		"platform_commission",
		"vehicle_type",
		"license_plate",
	} {
		if _, exists := dpMap[field]; !exists {
			t.Errorf("driver_profile missing field %q", field)
		}
	}

	if dpMap["availability_status"] != "online" {
		t.Errorf("availability_status = %v, want %q", dpMap["availability_status"], "online")
	}
	if int(dpMap["max_concurrent_orders"].(float64)) != 3 {
		t.Errorf("max_concurrent_orders = %v, want 3", dpMap["max_concurrent_orders"])
	}
}

// TestProfileResponse_DriverProfileAbsent verifies that non-driver users do
// not have a driver_profile key in the serialised JSON.
func TestProfileResponse_DriverProfileAbsent(t *testing.T) {
	resp := dto.ProfileResponse{
		PublicUser: &usermodels.PublicUser{
			ID:            uuid.New(),
			Email:         "customer@example.com",
			FirstName:     "Jane",
			LastName:      "Doe",
			Role:          usermodels.RoleCustomer,
			Status:        usermodels.StatusActive,
			EmailVerified: true,
			Language:      "en",
			CreatedAt:     time.Now(),
		},
		DriverProfile: nil,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal ProfileResponse: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if _, ok := raw["driver_profile"]; ok {
		t.Error("driver_profile should be omitted for non-driver users")
	}

	// Core user fields should still be present
	if raw["role"] != "customer" {
		t.Errorf("role = %v, want %q", raw["role"], "customer")
	}
	if raw["email"] != "customer@example.com" {
		t.Errorf("email = %v, want %q", raw["email"], "customer@example.com")
	}
}

// TestProfileResponse_DriverWithoutProfile verifies that a driver user who
// has no driver profile record yet gets a response without the driver_profile key.
func TestProfileResponse_DriverWithoutProfile(t *testing.T) {
	resp := dto.ProfileResponse{
		PublicUser: &usermodels.PublicUser{
			ID:            uuid.New(),
			Email:         "newdriver@example.com",
			FirstName:     "New",
			LastName:      "Driver",
			Role:          usermodels.RoleDriver,
			Status:        usermodels.StatusActive,
			EmailVerified: true,
			Language:      "en",
			CreatedAt:     time.Now(),
		},
		DriverProfile: nil,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal ProfileResponse: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if _, ok := raw["driver_profile"]; ok {
		t.Error("driver_profile should be omitted when profile record does not exist")
	}

	if raw["role"] != "driver" {
		t.Errorf("role = %v, want %q", raw["role"], "driver")
	}
}
