package postgres

import (
	"database/sql"
	"fmt"
	"sort"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type BudgetRepository struct {
	db *sql.DB
}

func NewBudgetRepository(db *sql.DB) *BudgetRepository {
	return &BudgetRepository{db: db}
}

func (r *BudgetRepository) SaveBudget(b domain.Budget) error {
	if b.Color == "" {
		b.Color = domain.DefaultBudgetColor
	}
	if b.Icon == "" {
		b.Icon = domain.DefaultBudgetIcon
	}
	query := `INSERT INTO budgets (user_id, name, limit_cents, group_id, parent_id, color, icon, sort_order)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(query, b.UserID, b.Name, b.LimitCents, nullableInt(b.GroupID), nullableInt(b.ParentID), b.Color, b.Icon, b.SortOrder)
	return err
}

func (r *BudgetRepository) UpdateBudget(b domain.Budget) error {
	query := `
		UPDATE budgets
		SET name = $2, limit_cents = $3, group_id = $4, parent_id = $5, color = $6, icon = $7, sort_order = $8
	    WHERE id = $1`
	_, err := r.db.Exec(query, b.ID, b.Name, b.LimitCents, nullableInt(b.GroupID), nullableInt(b.ParentID), b.Color, b.Icon, b.SortOrder)
	return err
}

func (r *BudgetRepository) GetBudgetByID(id int) (domain.Budget, error) {
	b, err := scanBudget(r.db.QueryRow("SELECT "+budgetColumns+" FROM budgets WHERE id = $1", id))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Budget{}, domain.ErrMissingBudget
		}
		return domain.Budget{}, err
	}
	return b, nil
}

func (r *BudgetRepository) FindBudgetsByUser(userID int) ([]domain.Budget, error) {
	rows, err := r.db.Query("SELECT "+budgetColumns+" FROM budgets WHERE user_id = $1 ORDER BY id ASC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Budget
	for rows.Next() {
		b, err := scanBudget(rows)
		if err != nil {
			return nil, err
		}
		res = append(res, b)
	}
	return res, nil
}

func (r *BudgetRepository) SetBudgetVisibility(id int, visible bool) error {
	_, err := r.db.Exec("UPDATE budgets SET visible = $1 WHERE id = $2", visible, id)
	return err
}

// SetBudgetOrder writes all positions in one SQL transaction.
func (r *BudgetRepository) SetBudgetOrder(ids []int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := tx.Exec("UPDATE budgets SET sort_order = $1 WHERE id = $2", i, id); err != nil {
			return fmt.Errorf("failed to set the order of budget %d: %w", id, err)
		}
	}
	return tx.Commit()
}

func (r *BudgetRepository) RecalculateBudgetBalances(userID int) ([]domain.Budget, error) {
	query := `
		UPDATE budgets b
		SET balance_cents = sub.total
		FROM (
			SELECT b2.id AS budget_id,
			       COALESCE(SUM(CASE WHEN t.type = 'EXPENSE' THEN -t.amount_in_cents ELSE t.amount_in_cents END), 0) AS total
			FROM budgets b2
			LEFT JOIN transactions t ON t.budget_id = b2.id
			WHERE b2.user_id = $1
			GROUP BY b2.id
		) sub
		WHERE b.id = sub.budget_id
		RETURNING b.id, b.user_id, b.name, b.limit_cents, b.balance_cents, b.group_id, b.parent_id, b.color, b.icon, b.visible, b.sort_order
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to recalculate budget balances for user %d: %w", userID, err)
	}
	defer rows.Close()

	var res []domain.Budget
	for rows.Next() {
		b, err := scanBudget(rows)
		if err != nil {
			return nil, err
		}
		res = append(res, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sort.Slice(res, func(i, j int) bool {
		return res[i].ID < res[j].ID
	})
	return res, nil
}

func (r *BudgetRepository) CreateBudgetTransfer(fromID, toID, amount int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(`UPDATE budgets SET balance_cents = balance_cents - $1 WHERE id = $2`, amount, fromID)
	if err != nil {
		return fmt.Errorf("failed to update from-budget balance: %w", err)
	}

	_, err = tx.Exec(`UPDATE budgets SET balance_cents = balance_cents + $1 WHERE id = $2`, amount, toID)
	if err != nil {
		return fmt.Errorf("failed to update to-budget balance: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *BudgetRepository) DeleteBudget(id int) error {
	_, err := r.db.Exec("DELETE FROM budgets WHERE id = $1", id)
	return err
}

func (r *BudgetRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec("DELETE FROM budgets WHERE user_id = $1", userID)
	return err
}

const budgetColumns = "id, user_id, name, limit_cents, balance_cents, group_id, parent_id, color, icon, visible, sort_order"

type rowScanner interface {
	Scan(dest ...any) error
}

// scanBudget reads one row in budgetColumns order.
func scanBudget(row rowScanner) (domain.Budget, error) {
	var b domain.Budget
	var groupID, parentID sql.NullInt64
	if err := row.Scan(&b.ID, &b.UserID, &b.Name, &b.LimitCents, &b.BalanceCents, &groupID, &parentID, &b.Color, &b.Icon, &b.Visible, &b.SortOrder); err != nil {
		return domain.Budget{}, err
	}
	b.GroupID = intFromNullable(groupID)
	b.ParentID = intFromNullable(parentID)
	return b, nil
}

func nullableInt(v *int) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*v), Valid: true}
}

func intFromNullable(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	i := int(v.Int64)
	return &i
}
