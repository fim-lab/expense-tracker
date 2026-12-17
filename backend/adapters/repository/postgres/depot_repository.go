package postgres

import (
	"database/sql"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type DepotRepository struct {
	db *sql.DB
}

const depotColumns = `id, user_id, wallet_id, budget_id, name, monthly_contribution_in_cents, expected_growth_basis_points, counts_towards_retirement, color`

func NewDepotRepository(db *sql.DB) *DepotRepository {
	return &DepotRepository{db: db}
}

func (r *DepotRepository) SaveDepot(d domain.Depot) error {
	query := `INSERT INTO depots (user_id, wallet_id, budget_id, name, monthly_contribution_in_cents, expected_growth_basis_points, counts_towards_retirement, color) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(query, d.UserID, d.WalletID, d.BudgetID, d.Name, d.MonthlyContributionInCents, d.ExpectedGrowthBasisPoints, d.CountsTowardsRetirement, d.Color)
	return err
}

func (r *DepotRepository) GetDepotByID(id int) (domain.Depot, error) {
	var d domain.Depot
	query := `SELECT ` + depotColumns + ` FROM depots WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&d.ID, &d.UserID, &d.WalletID, &d.BudgetID, &d.Name, &d.MonthlyContributionInCents, &d.ExpectedGrowthBasisPoints, &d.CountsTowardsRetirement, &d.Color)
	return d, err
}

func (r *DepotRepository) UpdateDepot(d domain.Depot) error {
	query := `UPDATE depots SET wallet_id = $1, budget_id = $2, name = $3, monthly_contribution_in_cents = $4, expected_growth_basis_points = $5, counts_towards_retirement = $6, color = $7 WHERE id = $8`
	_, err := r.db.Exec(query, d.WalletID, d.BudgetID, d.Name, d.MonthlyContributionInCents, d.ExpectedGrowthBasisPoints, d.CountsTowardsRetirement, d.Color, d.ID)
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
		if err := rows.Scan(&d.ID, &d.UserID, &d.WalletID, &d.BudgetID, &d.Name, &d.MonthlyContributionInCents, &d.ExpectedGrowthBasisPoints, &d.CountsTowardsRetirement, &d.Color); err != nil {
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
