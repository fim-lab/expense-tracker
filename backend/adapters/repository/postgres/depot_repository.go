package postgres

import (
	"database/sql"
	"fmt"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type DepotRepository struct {
	db *sql.DB
}

const depotColumns = `id, user_id, wallet_id, budget_id, name, monthly_contribution_in_cents, expected_growth_basis_points, counts_towards_retirement, tax_rate_basis_points, tax_on_full_value, color, sort_order`

func NewDepotRepository(db *sql.DB) *DepotRepository {
	return &DepotRepository{db: db}
}

func (r *DepotRepository) SaveDepot(d domain.Depot) error {
	query := `INSERT INTO depots (user_id, wallet_id, budget_id, name, monthly_contribution_in_cents, expected_growth_basis_points, counts_towards_retirement, tax_rate_basis_points, tax_on_full_value, color, sort_order) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.db.Exec(query, d.UserID, d.WalletID, d.BudgetID, d.Name, d.MonthlyContributionInCents, d.ExpectedGrowthBasisPoints, d.CountsTowardsRetirement, d.TaxRateBasisPoints, d.TaxOnFullValue, d.Color, d.SortOrder)
	return err
}

// SetDepotOrder writes all positions in one SQL transaction.
func (r *DepotRepository) SetDepotOrder(ids []int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := tx.Exec("UPDATE depots SET sort_order = $1 WHERE id = $2", i, id); err != nil {
			return fmt.Errorf("failed to set the order of depot %d: %w", id, err)
		}
	}
	return tx.Commit()
}

func (r *DepotRepository) GetDepotByID(id int) (domain.Depot, error) {
	var d domain.Depot
	query := `SELECT ` + depotColumns + ` FROM depots WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&d.ID, &d.UserID, &d.WalletID, &d.BudgetID, &d.Name, &d.MonthlyContributionInCents, &d.ExpectedGrowthBasisPoints, &d.CountsTowardsRetirement, &d.TaxRateBasisPoints, &d.TaxOnFullValue, &d.Color, &d.SortOrder)
	return d, err
}

func (r *DepotRepository) UpdateDepot(d domain.Depot) error {
	query := `UPDATE depots SET wallet_id = $1, budget_id = $2, name = $3, monthly_contribution_in_cents = $4, expected_growth_basis_points = $5, counts_towards_retirement = $6, tax_rate_basis_points = $7, tax_on_full_value = $8, color = $9 WHERE id = $10`
	_, err := r.db.Exec(query, d.WalletID, d.BudgetID, d.Name, d.MonthlyContributionInCents, d.ExpectedGrowthBasisPoints, d.CountsTowardsRetirement, d.TaxRateBasisPoints, d.TaxOnFullValue, d.Color, d.ID)
	return err
}

func (r *DepotRepository) FindDepotsByUser(userID int) ([]domain.Depot, error) {
	query := `SELECT ` + depotColumns + ` FROM depots WHERE user_id = $1`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var depots []domain.Depot
	for rows.Next() {
		var d domain.Depot
		if err := rows.Scan(&d.ID, &d.UserID, &d.WalletID, &d.BudgetID, &d.Name, &d.MonthlyContributionInCents, &d.ExpectedGrowthBasisPoints, &d.CountsTowardsRetirement, &d.TaxRateBasisPoints, &d.TaxOnFullValue, &d.Color, &d.SortOrder); err != nil {
			return nil, err
		}
		depots = append(depots, d)
	}
	return depots, rows.Err()
}

func (r *DepotRepository) DeleteDepot(id int) error {
	_, err := r.db.Exec("DELETE FROM depots WHERE id = $1", id)
	return err
}

func (r *DepotRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec("DELETE FROM depots WHERE user_id = $1", userID)
	return err
}
