package postgres

import (
	"database/sql"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetUserByUsername(username string) (domain.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE username = $1`
	u, err := scanUser(r.db.QueryRow(query, username))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, err
	}
	return u, nil
}

func (r *UserRepository) SaveUser(u domain.User) error {
	query := `INSERT INTO users (username, password_hash)
	          VALUES ($1, $2)`
	_, err := r.db.Exec(query, u.Username, u.PasswordHash)
	return err
}

func (r *UserRepository) GetUserByID(userID int) (domain.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE id = $1`
	u, err := scanUser(r.db.QueryRow(query, userID))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, err
	}
	return u, nil
}

func (r *UserRepository) UpdateRetirementPlan(userID int, year, targetMonthlyIncomeInCents, baristaMonthlyIncomeInCents *int) error {
	res, err := r.db.Exec(`UPDATE users SET retirement_year = $2, target_monthly_income_in_cents = $3, barista_monthly_income_in_cents = $4 WHERE id = $1`, userID, nullableInt(year), nullableInt(targetMonthlyIncomeInCents), nullableInt(baristaMonthlyIncomeInCents))
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

const userColumns = "id, username, password_hash, retirement_year, target_monthly_income_in_cents, barista_monthly_income_in_cents"

func scanUser(row rowScanner) (domain.User, error) {
	var u domain.User
	var retirementYear, targetIncome, baristaIncome sql.NullInt64
	if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &retirementYear, &targetIncome, &baristaIncome); err != nil {
		return domain.User{}, err
	}
	u.RetirementYear = intFromNullable(retirementYear)
	u.TargetMonthlyIncomeInCents = intFromNullable(targetIncome)
	u.BaristaMonthlyIncomeInCents = intFromNullable(baristaIncome)
	return u, nil
}
