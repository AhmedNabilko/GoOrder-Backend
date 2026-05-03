package models

// AnalyticsScope describes the boundary of an analytics request.
//
// scope_type is "platform" (admin, all stores) or "store" (a single store).
// scope_id is the store identifier when scope_type is "store".
// access_role is the role that initiated the request ("admin" or "store_owner").
type AnalyticsScope struct {
	ScopeType  string  `json:"scope_type"`
	ScopeID    *string `json:"scope_id,omitempty"`
	AccessRole string  `json:"access_role"`
}
