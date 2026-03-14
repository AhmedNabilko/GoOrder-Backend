# Feature Specification: Admin Driver Assignment & Management

**Feature Branch**: `002-admin-driver-assignment`  
**Created**: 2026-03-15  
**Status**: Draft  
**Input**: User description: "i want to enable only admins to assign users with role drivers to a spacific city and so he can pick orders from this city later, and admin can set the max order he can pick at the same time, and driver can change his status if online or offline, also the platform commision, etc(important fields)"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Admin Configures Driver Settings (Priority: P1)

As an admin, I want to assign a driver to a specific city and set their operational limits so that they can receive orders appropriately.

**Why this priority**: It is the foundation of driver management, establishing where drivers operate and their capacity, which is essential for order dispatching.

**Independent Test**: Can be fully tested by an admin setting a driver's city and max concurrent orders, and verifying the driver profile reflects these changes.

**Acceptance Scenarios**:

1. **Given** an active driver, **When** the admin assigns the driver to a specific city (e.g., "Cairo") and sets max orders to 3, **Then** the driver's profile is updated with the city and capacity limit.
2. **Given** a driver already assigned to a city, **When** the admin updates their city to a new one, **Then** the driver's profile reflects the new city assignment.
3. **Given** a non-admin user, **When** they attempt to change a driver's city or max orders, **Then** the system rejects the operation due to permission denial.

---

### User Story 2 - Driver Toggles Availability Status (Priority: P2)

As a driver, I want to change my status between online and offline so that the system knows when I am available to pick up orders.

**Why this priority**: Drivers need control over their working hours to avoid receiving dispatch requests when they are not working.

**Independent Test**: Can be tested by a driver logging in, toggling their status to "online", and verifying the system marks them as available.

**Acceptance Scenarios**:

1. **Given** an offline driver, **When** they toggle their status to "online", **Then** the system marks the driver as available for new orders in their assigned city.
2. **Given** an online driver handling their maximum concurrent orders, **When** they attempt to stay online, **Then** they remain online but the system will not dispatch new orders until an ongoing order is completed.
3. **Given** an online driver, **When** they toggle their status to "offline", **Then** they are marked as unavailable and receive no new orders.

---

### User Story 3 - Admin Configures Platform Commission (Priority: P3)

As an admin, I want to set the platform commission rate for a driver so that the platform can accurately calculate earnings per order.

**Why this priority**: Ensures correct financial calculations for driver payouts and platform revenue.

**Independent Test**: Can be tested by an admin setting a commission rate for a specific driver and checking the saved rate.

**Acceptance Scenarios**:

1. **Given** a driver profile, **When** the admin sets the platform commission to a specific percentage, **Then** the commission rate is successfully saved to the driver's profile.

### Edge Cases

- What happens when an admin attempts to assign a driver to a city that does not exist in the system?
- How does system handle a driver changing status to "offline" while they still have active, uncompleted orders? (They should still be responsible for active orders, but not receive new ones).
- If an admin reduces a driver's max concurrent order limit below their current active orders, the update succeeds. The driver will finish their current orders but won't receive new ones until their active count drops below the new limit.

### Dependencies and Assumptions

- **Assumption**: The list of predefined cities is managed elsewhere in the system and is already available for admins to select from.
- **Assumption**: Order dispatch logic exists and will be updated to respect the new constraint of matching order city with the driver's assigned city.
- **Dependency**: A driver must be registered in the system before an admin can assign them to a city.

## Clarifications

### Session 2026-03-15
- Q: How should the system behave if an admin reduces a driver's Max Concurrent Orders limit to a number below the orders they are currently handling? → A: Allow change, block new orders until the driver completes enough orders to fall under the new limit.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST restrict driver configuration (assigned city, max concurrent orders, commission rate) to users with the Admin role.
- **FR-002**: System MUST allow Admins to assign a Driver to a single predefined City.
- **FR-003**: System MUST allow Admins to set a numerical limit for "Max Concurrent Orders" a Driver can handle simultaneously.
- **FR-004**: System MUST allow Admins to set a Platform Commission for individual Drivers as a strict percentage rate (e.g., 10%) of the total order amount.
- **FR-005**: System MUST allow Drivers to toggle their availability status (Online / Offline).
- **FR-006**: System MUST only dispatch or allow drivers to pick orders from their assigned City.
- **FR-007**: System MUST NOT allow a driver to receive new orders if their current active orders are equal to or greater than their Max Concurrent Orders limit.
- **FR-008**: System MUST capture other essential driver data, specifically vehicle type and license plate.

### Key Entities

- **Driver Profile / Preferences**: Extends or relates to User entity (role: driver). Contains attributes: `AssignedCityID`, `MaxConcurrentOrders`, `AvailabilityStatus` (Online/Offline), `PlatformCommission` (percentage rate), `VehicleType`, and `LicensePlate`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Admins can successfully update a driver's city, max orders, and commission in under 30 seconds.
- **SC-002**: Drivers can toggle their online/offline status instantly (under 1 second response time).
- **SC-003**: 100% of dispatched orders to a driver match their assigned city.
- **SC-004**: 0% of drivers are assigned a new order when their active order count is at their defined maximum limit.
