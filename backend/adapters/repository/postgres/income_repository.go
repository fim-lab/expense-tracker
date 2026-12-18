package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

// IncomeRepository stores an income in incomes and its shares in
// income_shares; every write of an income replaces all of its shares inside
// one SQL transaction.
type IncomeRepository struct {
	db *sql.DB
}

func NewIncomeRepository(db *sql.DB) *IncomeRepository {
	return &IncomeRepository{db: db}
}

const incomeColumns = `id, user_id, description, amount_in_cents, frequency, due_day, due_month, next_due_date, wallet_id`

func scanIncome(row interface{ Scan(...any) error }) (domain.RecurringIncome, error) {
	var i domain.RecurringIncome
	var due time.Time
	if err := row.Scan(&i.ID, &i.UserID, &i.Description, &i.AmountInCents, &i.Frequency, &i.DueDay, &i.DueMonth, &due, &i.WalletID); err != nil {
		return domain.RecurringIncome{}, err
	}
	// next_due_date is a DATE: pin it to 12:00 UTC like the service does.
	i.NextDueDate = domain.CalendarDate(due.Year(), due.Month(), due.Day())
	return i, nil
}

// loadShares fills in the shares of the given incomes, in their stored order.
// filter selects the share rows (s is income_shares, i is incomes) with arg
// as $1: either one income or all of a user's.
func loadShares(db *sql.DB, incomes []domain.RecurringIncome, filter string, arg int) error {
	if len(incomes) == 0 {
		return nil
	}
	index := make(map[int]int, len(incomes))
	for n, i := range incomes {
		index[i.ID] = n
		incomes[n].Shares = []domain.IncomeShare{}
	}
	rows, err := db.Query(`
		SELECT s.income_id, COALESCE(s.budget_id, 0), COALESCE(s.goal_id, 0), s.amount_in_cents
		FROM income_shares s
		JOIN incomes i ON i.id = s.income_id
		WHERE `+filter+`
		ORDER BY s.income_id, s.position`, arg)
	if err != nil {
		return fmt.Errorf("error loading income shares: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var incomeID int
		var share domain.IncomeShare
		if err := rows.Scan(&incomeID, &share.BudgetID, &share.GoalID, &share.AmountInCents); err != nil {
			return fmt.Errorf("error scanning income share: %w", err)
		}
		if n, ok := index[incomeID]; ok {
			incomes[n].Shares = append(incomes[n].Shares, share)
		}
	}
	return rows.Err()
}

func insertShares(tx *sql.Tx, incomeID int, shares []domain.IncomeShare) error {
	for position, share := range shares {
		_, err := tx.Exec(`
			INSERT INTO income_shares (income_id, position, budget_id, goal_id, amount_in_cents)
			VALUES ($1, $2, $3, $4, $5)`, incomeID, position, nullableID(share.BudgetID), nullableID(share.GoalID), share.AmountInCents)
		if err != nil {
			return fmt.Errorf("error saving income share: %w", err)
		}
	}
	return nil
}

func (r *IncomeRepository) SaveIncome(i domain.RecurringIncome) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	var id int
	err = tx.QueryRow(`
		INSERT INTO incomes (user_id, description, amount_in_cents, frequency, due_day, due_month, next_due_date, wallet_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		i.UserID, i.Description, i.AmountInCents, i.Frequency, i.DueDay, i.DueMonth, billDateParam(i.NextDueDate), i.WalletID,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error saving income: %w", err)
	}
	if err := insertShares(tx, id, i.Shares); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error committing income: %w", err)
	}
	return id, nil
}

func (r *IncomeRepository) GetIncomeByID(id int) (domain.RecurringIncome, error) {
	i, err := scanIncome(r.db.QueryRow(`SELECT `+incomeColumns+` FROM incomes WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return domain.RecurringIncome{}, domain.ErrIncomeNotFound
	}
	if err != nil {
		return domain.RecurringIncome{}, fmt.Errorf("error getting income by ID: %w", err)
	}
	incomes := []domain.RecurringIncome{i}
	if err := loadShares(r.db, incomes, "s.income_id = $1", id); err != nil {
		return domain.RecurringIncome{}, err
	}
	return incomes[0], nil
}

func (r *IncomeRepository) FindIncomesByUser(userID int) ([]domain.RecurringIncome, error) {
	rows, err := r.db.Query(`SELECT `+incomeColumns+` FROM incomes WHERE user_id = $1 ORDER BY next_due_date ASC, description ASC, id ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("error finding incomes by user: %w", err)
	}
	var incomes []domain.RecurringIncome
	for rows.Next() {
		i, err := scanIncome(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("error scanning income row: %w", err)
		}
		incomes = append(incomes, i)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := loadShares(r.db, incomes, "i.user_id = $1", userID); err != nil {
		return nil, err
	}
	return incomes, nil
}

func (r *IncomeRepository) UpdateIncome(i domain.RecurringIncome) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		UPDATE incomes
		SET description = $1, amount_in_cents = $2, frequency = $3, due_day = $4, due_month = $5, next_due_date = $6, wallet_id = $7
		WHERE id = $8 AND user_id = $9`,
		i.Description, i.AmountInCents, i.Frequency, i.DueDay, i.DueMonth, billDateParam(i.NextDueDate), i.WalletID, i.ID, i.UserID)
	if err != nil {
		return fmt.Errorf("error updating income: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for update: %w", err)
	} else if n == 0 {
		return domain.ErrIncomeNotFound
	}

	if _, err := tx.Exec(`DELETE FROM income_shares WHERE income_id = $1`, i.ID); err != nil {
		return fmt.Errorf("error replacing income shares: %w", err)
	}
	if err := insertShares(tx, i.ID, i.Shares); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error committing income: %w", err)
	}
	return nil
}

// DeleteIncome deletes the income; its shares go with it (ON DELETE CASCADE).
func (r *IncomeRepository) DeleteIncome(id int) error {
	res, err := r.db.Exec(`DELETE FROM incomes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("error deleting income: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for delete: %w", err)
	} else if n == 0 {
		return domain.ErrIncomeNotFound
	}
	return nil
}

func (r *IncomeRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec(`DELETE FROM incomes WHERE user_id = $1`, userID)
	return err
}

func (r *IncomeRepository) CountIncomesByBudgetID(budgetID int) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(DISTINCT income_id) FROM income_shares WHERE budget_id = $1`, budgetID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("error counting incomes by budget: %w", err)
	}
	return count, nil
}

func (r *IncomeRepository) CountIncomesByGoalID(goalID int) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(DISTINCT income_id) FROM income_shares WHERE goal_id = $1`, goalID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("error counting incomes by goal: %w", err)
	}
	return count, nil
}

// nullableID stores an id of 0 (none) as NULL.
func nullableID(id int) any {
	if id == 0 {
		return nil
	}
	return id
}

func (r *IncomeRepository) CountIncomesByWalletID(walletID int) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM incomes WHERE wallet_id = $1`, walletID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("error counting incomes by wallet: %w", err)
	}
	return count, nil
}
