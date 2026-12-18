package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func TestAssetService(t *testing.T) {
	newSvc := func() *assetService {
		repos := memory.NewCleanRepositories()
		return NewAssetService(repos.AssetRepository()).(*assetService)
	}
	date := time.Date(2026, 12, 18, 23, 30, 0, 0, time.FixedZone("CET", 3600))
	valid := domain.Asset{Description: "  Flat  ", Type: domain.AssetTypeRealEstate, ValueInCents: 30_000_000, ValuationDate: date}

	t.Run("create trims, pins the date and appends", func(t *testing.T) {
		svc := newSvc()
		first, err := svc.CreateAsset(1, valid)
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		if first.Description != "Flat" {
			t.Errorf("description = %q, want Flat", first.Description)
		}
		if want := domain.CalendarDate(2026, 12, 18); !first.ValuationDate.Equal(want) {
			t.Errorf("date = %v, want %v", first.ValuationDate, want)
		}
		second, _ := svc.CreateAsset(1, domain.Asset{Description: "Car", ValueInCents: 1, ValuationDate: date})
		if second.Type != domain.AssetTypeOther {
			t.Errorf("type = %q, want OTHER as default", second.Type)
		}
		if second.SortOrder <= first.SortOrder {
			t.Errorf("new asset should go last: %d <= %d", second.SortOrder, first.SortOrder)
		}
	})

	t.Run("validation", func(t *testing.T) {
		svc := newSvc()
		cases := map[error]domain.Asset{
			domain.ErrMissingAssetDescription:   {Description: " ", ValueInCents: 1, ValuationDate: date},
			domain.ErrInvalidAssetType:          {Description: "x", Type: "BOAT", ValueInCents: 1, ValuationDate: date},
			domain.ErrInvalidAssetValue:         {Description: "x", ValueInCents: -1, ValuationDate: date},
			domain.ErrMissingAssetValuationDate: {Description: "x", ValueInCents: 1},
		}
		for want, a := range cases {
			if _, err := svc.CreateAsset(1, a); !errors.Is(err, want) {
				t.Errorf("got %v, want %v", err, want)
			}
		}
	})

	t.Run("ownership", func(t *testing.T) {
		svc := newSvc()
		a, _ := svc.CreateAsset(1, valid)
		if _, err := svc.GetAsset(2, a.ID); !errors.Is(err, domain.ErrAssetNotFound) {
			t.Errorf("get: %v", err)
		}
		a.Description = "Stolen"
		if _, err := svc.UpdateAsset(2, a); !errors.Is(err, domain.ErrAssetNotFound) {
			t.Errorf("update: %v", err)
		}
		if err := svc.DeleteAsset(2, a.ID); !errors.Is(err, domain.ErrAssetNotFound) {
			t.Errorf("delete: %v", err)
		}
		if err := svc.ReorderAssets(2, []int{a.ID}); !errors.Is(err, domain.ErrAssetNotFound) {
			t.Errorf("reorder: %v", err)
		}
		list, _ := svc.GetAssets(2)
		if len(list) != 0 {
			t.Errorf("user 2 sees %d assets", len(list))
		}
	})

	t.Run("reorder and update keep the order", func(t *testing.T) {
		svc := newSvc()
		var ids []int
		for _, d := range []string{"A", "B", "C"} {
			a, _ := svc.CreateAsset(1, domain.Asset{Description: d, ValueInCents: 1, ValuationDate: date})
			ids = append(ids, a.ID)
		}
		if err := svc.ReorderAssets(1, []int{ids[2], ids[0], ids[1]}); err != nil {
			t.Fatalf("reorder: %v", err)
		}
		// Updating does not move the asset, whatever SortOrder the client sends.
		b, _ := svc.GetAsset(1, ids[1])
		b.ValueInCents = 99
		b.SortOrder = -5
		if _, err := svc.UpdateAsset(1, b); err != nil {
			t.Fatalf("update: %v", err)
		}
		list, _ := svc.GetAssets(1)
		got := ""
		for _, a := range list {
			got += a.Description
		}
		if got != "CAB" {
			t.Errorf("order = %s, want CAB", got)
		}
	})

	t.Run("delete", func(t *testing.T) {
		svc := newSvc()
		a, _ := svc.CreateAsset(1, valid)
		if err := svc.DeleteAsset(1, a.ID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := svc.GetAsset(1, a.ID); !errors.Is(err, domain.ErrAssetNotFound) {
			t.Errorf("still there: %v", err)
		}
	})
}
