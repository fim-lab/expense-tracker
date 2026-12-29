package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type PensionRepository struct {
	db *sql.DB
}

func NewPensionRepository(db *sql.DB) *PensionRepository {
	return &PensionRepository{db: db}
}

const pensionColumns = `id, user_id, name, balance_in_cents, balance_date, monthly_contribution_in_cents, expected_growth_basis_points, type, guaranteed_monthly_in_cents, projected_monthly_in_cents`

func scanPension(row interface{ Scan(...any) error }) (domain.Pension, error) {
	var p domain.Pension
	var date time.Time
	if err := row.Scan(&p.ID, &p.UserID, &p.Name, &p.BalanceInCents, &date, &p.MonthlyContributionInCents, &p.ExpectedGrowthBasisPoints, &p.Type, &p.GuaranteedMonthlyInCents, &p.ProjectedMonthlyInCents); err != nil {
		return domain.Pension{}, err
	}
	p.BalanceDate = domain.CalendarDate(date.Year(), date.Month(), date.Day())
	return p, nil
}

// balance_date is a DATE: write it as a plain date so no time zone can shift
// the day.
func pensionDateParam(t time.Time) string {
	return t.UTC().Format("2006-01-02")
}

func (r *PensionRepository) SavePension(p domain.Pension) (int, error) {
	query := `
		INSERT INTO pensions (user_id, name, balance_in_cents, balance_date, monthly_contribution_in_cents, expected_growth_basis_points, type, guaranteed_monthly_in_cents, projected_monthly_in_cents)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	var id int
	err := r.db.QueryRow(query, p.UserID, p.Name, p.BalanceInCents, pensionDateParam(p.BalanceDate), p.MonthlyContributionInCents, p.ExpectedGrowthBasisPoints, p.Type, p.GuaranteedMonthlyInCents, p.ProjectedMonthlyInCents).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error saving pension: %w", err)
	}
	return id, nil
}

func (r *PensionRepository) GetPensionByID(id int) (domain.Pension, error) {
	p, err := scanPension(r.db.QueryRow(`SELECT `+pensionColumns+` FROM pensions WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return domain.Pension{}, domain.ErrPensionNotFound
	}
	if err != nil {
		return domain.Pension{}, fmt.Errorf("error getting pension by ID: %w", err)
	}
	return p, nil
}

func (r *PensionRepository) FindPensionsByUser(userID int) ([]domain.Pension, error) {
	rows, err := r.db.Query(`SELECT `+pensionColumns+` FROM pensions WHERE user_id = $1 ORDER BY name ASC, id ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("error finding pensions by user: %w", err)
	}
	defer rows.Close()

	var pensions []domain.Pension
	for rows.Next() {
		p, err := scanPension(rows)
		if err != nil {
			return nil, fmt.Errorf("error scanning pension row: %w", err)
		}
		pensions = append(pensions, p)
	}
	return pensions, rows.Err()
}

func (r *PensionRepository) UpdatePension(p domain.Pension) error {
	query := `
		UPDATE pensions
		SET name = $1, balance_in_cents = $2, balance_date = $3, monthly_contribution_in_cents = $4, expected_growth_basis_points = $5, type = $8, guaranteed_monthly_in_cents = $9, projected_monthly_in_cents = $10
		WHERE id = $6 AND user_id = $7
	`
	res, err := r.db.Exec(query, p.Name, p.BalanceInCents, pensionDateParam(p.BalanceDate), p.MonthlyContributionInCents, p.ExpectedGrowthBasisPoints, p.ID, p.UserID, p.Type, p.GuaranteedMonthlyInCents, p.ProjectedMonthlyInCents)
	if err != nil {
		return fmt.Errorf("error updating pension: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for update: %w", err)
	} else if n == 0 {
		return domain.ErrPensionNotFound
	}
	return nil
}

func (r *PensionRepository) DeletePension(id int) error {
	res, err := r.db.Exec(`DELETE FROM pensions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("error deleting pension: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for delete: %w", err)
	} else if n == 0 {
		return domain.ErrPensionNotFound
	}
	return nil
}

func (r *PensionRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec(`DELETE FROM pensions WHERE user_id = $1`, userID)
	return err
}
