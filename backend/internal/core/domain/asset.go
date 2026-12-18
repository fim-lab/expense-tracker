package domain

import "time"

// AssetType says what kind of thing an asset is; the UI shows it as an icon.
type AssetType string

const (
	AssetTypeRealEstate AssetType = "REAL_ESTATE"
	AssetTypeVehicle    AssetType = "VEHICLE"
	AssetTypeOther      AssetType = "OTHER"
)

func (t AssetType) Valid() bool {
	switch t {
	case AssetTypeRealEstate, AssetTypeVehicle, AssetTypeOther:
		return true
	}
	return false
}

// An Asset is something the user owns outside wallets, depots and pensions,
// such as a flat or a car. It is known only by the value the user puts on
// it (ValueInCents as of ValuationDate), is never projected, moves no money
// and is tied to no wallet; its value counts towards total wealth.
type Asset struct {
	ID          int       `json:"id"`
	UserID      int       `json:"userId"`
	Description string    `json:"description"`
	Type        AssetType `json:"type"`
	// ValueInCents is the value as of ValuationDate.
	ValueInCents  int       `json:"valueInCents"`
	ValuationDate time.Time `json:"valuationDate"`
	// SortOrder places the asset among the user's assets, lowest first; ties
	// keep the order of creation.
	SortOrder int `json:"sortOrder"`
}

// Normalize pins ValuationDate to 12:00 UTC (it is a DATE column) and
// defaults a missing type to OTHER. Call it before Validate.
func (a *Asset) Normalize() {
	if !a.ValuationDate.IsZero() {
		d := a.ValuationDate.UTC()
		a.ValuationDate = CalendarDate(d.Year(), d.Month(), d.Day())
	}
	if a.Type == "" {
		a.Type = AssetTypeOther
	}
}

func (a Asset) Validate() error {
	if a.Description == "" {
		return ErrMissingAssetDescription
	}
	if !a.Type.Valid() {
		return ErrInvalidAssetType
	}
	if a.ValueInCents < 0 {
		return ErrInvalidAssetValue
	}
	if a.ValuationDate.IsZero() {
		return ErrMissingAssetValuationDate
	}
	return nil
}
