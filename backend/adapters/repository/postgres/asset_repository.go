package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type AssetRepository struct {
	db *sql.DB
}

func NewAssetRepository(db *sql.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

const assetColumns = `id, user_id, description, type, value_in_cents, valuation_date, sort_order`

func scanAsset(row interface{ Scan(...any) error }) (domain.Asset, error) {
	var a domain.Asset
	var date time.Time
	if err := row.Scan(&a.ID, &a.UserID, &a.Description, &a.Type, &a.ValueInCents, &date, &a.SortOrder); err != nil {
		return domain.Asset{}, err
	}
	a.ValuationDate = domain.CalendarDate(date.Year(), date.Month(), date.Day())
	return a, nil
}

// valuation_date is a DATE: write it as a plain date so no time zone can
// shift the day.
func assetDateParam(t time.Time) string {
	return t.UTC().Format("2006-01-02")
}

func (r *AssetRepository) SaveAsset(a domain.Asset) (int, error) {
	query := `
		INSERT INTO assets (user_id, description, type, value_in_cents, valuation_date, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	var id int
	err := r.db.QueryRow(query, a.UserID, a.Description, a.Type, a.ValueInCents, assetDateParam(a.ValuationDate), a.SortOrder).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error saving asset: %w", err)
	}
	return id, nil
}

func (r *AssetRepository) GetAssetByID(id int) (domain.Asset, error) {
	a, err := scanAsset(r.db.QueryRow(`SELECT `+assetColumns+` FROM assets WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return domain.Asset{}, domain.ErrAssetNotFound
	}
	if err != nil {
		return domain.Asset{}, fmt.Errorf("error getting asset by ID: %w", err)
	}
	return a, nil
}

func (r *AssetRepository) FindAssetsByUser(userID int) ([]domain.Asset, error) {
	rows, err := r.db.Query(`SELECT `+assetColumns+` FROM assets WHERE user_id = $1 ORDER BY sort_order ASC, id ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("error finding assets by user: %w", err)
	}
	defer rows.Close()

	var assets []domain.Asset
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, fmt.Errorf("error scanning asset row: %w", err)
		}
		assets = append(assets, a)
	}
	return assets, rows.Err()
}

func (r *AssetRepository) UpdateAsset(a domain.Asset) error {
	query := `
		UPDATE assets
		SET description = $1, type = $2, value_in_cents = $3, valuation_date = $4
		WHERE id = $5 AND user_id = $6
	`
	res, err := r.db.Exec(query, a.Description, a.Type, a.ValueInCents, assetDateParam(a.ValuationDate), a.ID, a.UserID)
	if err != nil {
		return fmt.Errorf("error updating asset: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for update: %w", err)
	} else if n == 0 {
		return domain.ErrAssetNotFound
	}
	return nil
}

func (r *AssetRepository) DeleteAsset(id int) error {
	res, err := r.db.Exec(`DELETE FROM assets WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("error deleting asset: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for delete: %w", err)
	} else if n == 0 {
		return domain.ErrAssetNotFound
	}
	return nil
}

// SetAssetOrder writes all positions in one SQL transaction.
func (r *AssetRepository) SetAssetOrder(ids []int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := tx.Exec("UPDATE assets SET sort_order = $1 WHERE id = $2", i, id); err != nil {
			return fmt.Errorf("failed to set the order of asset %d: %w", id, err)
		}
	}
	return tx.Commit()
}

func (r *AssetRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec(`DELETE FROM assets WHERE user_id = $1`, userID)
	return err
}
