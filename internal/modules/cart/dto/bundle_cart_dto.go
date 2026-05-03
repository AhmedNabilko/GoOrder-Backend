package dto

type AddBundleToCartRequest struct {
	StoreID     string `json:"store_id" validate:"required,uuid4"`
	BundleID    string `json:"bundle_id" validate:"required,uuid4"`
	Quantity    int    `json:"quantity" validate:"required,min=1"`
}

type BundleCartItem struct {
	MenuItemID string `json:"menu_item_id"`
	VariantID  string `json:"variant_id"`
	ValueID    string `json:"value_id"`
	ItemName   string `json:"item_name"`
	Quantity   int    `json:"quantity"`
}

type BundleSelectionSnapshot struct {
	BasePrice float64            `json:"base_price"`
	UnitPrice float64            `json:"unit_price"`
	BundleID  string             `json:"bundle_id"`
	Items     []BundleCartItem   `json:"items"`
}
