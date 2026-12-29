package postgres

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) SaveTransaction(t domain.Transaction) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	id, err := insertTransaction(tx, t)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return id, nil
}

// SaveTransactions inserts all transactions and their balance changes in one
// SQL transaction: either all of them are booked or none.
func (r *TransactionRepository) SaveTransactions(ts []domain.Transaction) ([]int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	ids := make([]int, 0, len(ts))
	for _, t := range ts {
		id, err := insertTransaction(tx, t)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return ids, nil
}

// insertTransaction inserts one transaction and adjusts the wallet and budget
// balances inside the caller's SQL transaction.
func insertTransaction(tx *sql.Tx, t domain.Transaction) (int, error) {
	tags := marshalTagIDs(t.TagIDs)

	query := `INSERT INTO transactions (user_id, date, budget_id, goal_id, wallet_id, description, amount_in_cents, type, is_pending, tags, debt_id, debt_share_cents, full_price_cents)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id`
	var id int
	err := tx.QueryRow(query, t.UserID, t.Date, t.BudgetID, t.GoalID, t.WalletID, t.Description, t.AmountInCents, t.Type, t.IsPending, tags, t.DebtID, t.DebtShareInCents, t.FullPriceInCents).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to insert transaction: %w", err)
	}
	adjustment := t.AmountInCents
	if t.Type == domain.Expense {
		adjustment = -t.AmountInCents
	}

	if t.BudgetID != nil {
		queryBudget := `
			UPDATE budgets
			SET balance_cents = balance_cents + $1, visible = true
			WHERE id = $2 AND user_id = $3
		`
		_, err = tx.Exec(queryBudget, adjustment, t.BudgetID, t.UserID)
		if err != nil {
			return 0, fmt.Errorf("failed to update budget balance: %w", err)
		}
	}
	if err := adjustGoalBalance(tx, t.GoalID, adjustment); err != nil {
		return 0, err
	}

	queryWallet := `
		UPDATE wallets
		SET balance_cents = balance_cents + $1
		WHERE id = $2 AND user_id = $3
	`
	_, err = tx.Exec(queryWallet, t.WalletEffectInCents(), t.WalletID, t.UserID)
	if err != nil {
		return 0, fmt.Errorf("failed to update wallet balance: %w", err)
	}

	return id, nil
}

func (r *TransactionRepository) UpdateTransaction(t domain.Transaction) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	if err := updateTransaction(tx, t, true); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateTransactions updates all transactions and their balances in one SQL
// transaction: either all of them are changed or none.
func (r *TransactionRepository) UpdateTransactions(ts []domain.Transaction) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	for _, t := range ts {
		if err := updateTransaction(tx, t, false); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// updateTransaction updates one transaction and moves its amounts from the old
// balances to the new ones inside the caller's SQL transaction. A hidden
// budget is shown again when the transaction is newly booked on it, or always
// with showBudget.
func updateTransaction(tx *sql.Tx, t domain.Transaction, showBudget bool) error {
	var oldT domain.Transaction
	var oldNullBudgetID, oldNullGoalID sql.NullInt32
	queryFetch := `SELECT amount_in_cents, type, budget_id, goal_id, wallet_id, debt_share_cents, full_price_cents FROM transactions WHERE id = $1 AND user_id = $2`
	err := tx.QueryRow(queryFetch, t.ID, t.UserID).Scan(&oldT.AmountInCents, &oldT.Type, &oldNullBudgetID, &oldNullGoalID, &oldT.WalletID, &oldT.DebtShareInCents, &oldT.FullPriceInCents)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.ErrTransactionNotFound
		}
		return fmt.Errorf("could not find original transaction: %w", err)
	}
	if oldNullBudgetID.Valid {
		oldBudgetID := int(oldNullBudgetID.Int32)
		oldT.BudgetID = &oldBudgetID
	}
	oldT.GoalID = nullableIntPtr(oldNullGoalID)

	oldAdjustment := oldT.AmountInCents
	if oldT.Type == domain.Income {
		oldAdjustment = -oldT.AmountInCents
	}

	queryRevertBudget := `UPDATE budgets SET balance_cents = balance_cents + $1 WHERE id = $2`
	_, err = tx.Exec(queryRevertBudget, oldAdjustment, oldT.BudgetID)
	if err != nil {
		return fmt.Errorf("failed to revert budget balance: %w", err)
	}

	queryRevertWallet := `UPDATE wallets SET balance_cents = balance_cents + $1 WHERE id = $2`
	_, err = tx.Exec(queryRevertWallet, -oldT.WalletEffectInCents(), oldT.WalletID)
	if err != nil {
		return fmt.Errorf("failed to revert wallet balance: %w", err)
	}
	if err := adjustGoalBalance(tx, oldT.GoalID, oldAdjustment); err != nil {
		return err
	}

	tags := marshalTagIDs(t.TagIDs)
	query := `
		UPDATE transactions
		SET date = $2, budget_id = $3, wallet_id = $4, description = $5, amount_in_cents = $6, type = $7, is_pending = $8, tags = $9, goal_id = $11, debt_id = $12, debt_share_cents = $13, full_price_cents = $14
	    WHERE id = $1 AND user_id = $10`
	_, err = tx.Exec(query, t.ID, t.Date, t.BudgetID, t.WalletID, t.Description, t.AmountInCents, t.Type, t.IsPending, tags, t.UserID, t.GoalID, t.DebtID, t.DebtShareInCents, t.FullPriceInCents)
	if err != nil {
		return fmt.Errorf("failed to update transaction record: %w", err)
	}

	newAdjustment := t.AmountInCents
	if t.Type == domain.Expense {
		newAdjustment = -t.AmountInCents
	}

	if t.BudgetID != nil && (oldT.BudgetID == nil || *oldT.BudgetID != *t.BudgetID) {
		showBudget = true
	}
	queryApplyBudget := `UPDATE budgets SET balance_cents = balance_cents + $1, visible = visible OR $3 WHERE id = $2`
	_, err = tx.Exec(queryApplyBudget, newAdjustment, t.BudgetID, showBudget)
	if err != nil {
		return fmt.Errorf("failed to apply new budget balance: %w", err)
	}

	queryApplyWallet := `UPDATE wallets SET balance_cents = balance_cents + $1 WHERE id = $2`
	_, err = tx.Exec(queryApplyWallet, t.WalletEffectInCents(), t.WalletID)
	if err != nil {
		return fmt.Errorf("failed to apply new wallet balance: %w", err)
	}
	return adjustGoalBalance(tx, t.GoalID, newAdjustment)
}

func (r *TransactionRepository) GetTransactionByID(id int) (domain.Transaction, error) {
	var t domain.Transaction
	var tags []byte
	query := `SELECT id, user_id, date, budget_id, goal_id, wallet_id, description, amount_in_cents, type, is_pending, tags, debt_id, debt_share_cents, full_price_cents
	          FROM transactions WHERE id = $1`
	var nullBudgetID, nullGoalID, nullDebtID sql.NullInt32
	err := r.db.QueryRow(query, id).Scan(
		&t.ID, &t.UserID, &t.Date, &nullBudgetID, &nullGoalID, &t.WalletID, &t.Description, &t.AmountInCents, &t.Type, &t.IsPending, &tags, &nullDebtID, &t.DebtShareInCents, &t.FullPriceInCents,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Transaction{}, domain.ErrTransactionNotFound
		}
		return domain.Transaction{}, err
	}
	if nullBudgetID.Valid {
		budgetID := int(nullBudgetID.Int32)
		t.BudgetID = &budgetID
	}
	t.GoalID = nullableIntPtr(nullGoalID)
	t.DebtID = nullableIntPtr(nullDebtID)
	t.TagIDs = unmarshalTagIDs(tags)
	return t, nil
}

func (r *TransactionRepository) GetTransactionCount(userID int) (int, error) {
	query := `SELECT COUNT(*) FROM transactions WHERE user_id = $1`
	var count int
	err := r.db.QueryRow(query, userID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *TransactionRepository) FindTransactionsByUser(userID int, limit int, offset int) ([]domain.TransactionDTO, error) {
	query := `
		SELECT t.id, t.date, t.description, t.amount_in_cents, t.type, t.is_pending, b.name as budget_name, g.name as goal_name, w.name as wallet_name, t.tags, t.debt_share_cents, t.full_price_cents
		FROM transactions t
		LEFT JOIN budgets b ON t.budget_id = b.id
		LEFT JOIN goals g ON t.goal_id = g.id
		LEFT JOIN wallets w ON t.wallet_id = w.id
		WHERE t.user_id = $1
		ORDER BY t.date DESC, t.id DESC
		LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []domain.TransactionDTO
	for rows.Next() {
		var t domain.TransactionDTO
		var nullBudgetName, nullGoalName sql.NullString
		var nullWalletName sql.NullString
		var isPending *bool
		var tags []byte
		err := rows.Scan(&t.ID, &t.Date, &t.Description, &t.AmountInCents, &t.Type, &isPending, &nullBudgetName, &nullGoalName, &nullWalletName, &tags, &t.DebtShareInCents, &t.FullPriceInCents)
		if err != nil {
			return nil, err
		}
		t.TagIDs = unmarshalTagIDs(tags)
		t.GoalName = nullGoalName.String
		t.IsPending = isPending != nil && *isPending
		if nullBudgetName.Valid {
			t.BudgetName = nullBudgetName.String
		} else {
			t.BudgetName = ""
		}
		if nullWalletName.Valid {
			t.WalletName = nullWalletName.String
		} else {
			t.WalletName = ""
		}
		txs = append(txs, t)
	}
	return txs, nil
}

// searchCondition is the WHERE clause (on transactions t) of a search, with its
// arguments.
func searchCondition(userID int, criteria domain.TransactionSearchCriteria) (string, []interface{}) {
	whereClause := " WHERE t.user_id = $1"
	args := []interface{}{userID}
	argID := 2

	if criteria.SearchTerm != nil && *criteria.SearchTerm != "" {
		whereClause += " AND " + domain.ParseSearchQuery(*criteria.SearchTerm).SQLCondition("t.description", &args, &argID)
	}
	if criteria.FromDate != nil {
		whereClause += fmt.Sprintf(" AND t.date >= $%d", argID)
		args = append(args, *criteria.FromDate)
		argID++
	}
	if criteria.UntilDate != nil {
		whereClause += fmt.Sprintf(" AND t.date <= $%d", argID)
		args = append(args, *criteria.UntilDate)
		argID++
	}
	if ids := criteria.BudgetFilter(); ids != nil {
		placeholders := make([]string, len(ids))
		for i, id := range ids {
			placeholders[i] = fmt.Sprintf("$%d", argID)
			args = append(args, id)
			argID++
		}
		whereClause += " AND t.budget_id IN (" + strings.Join(placeholders, ", ") + ")"
	}
	if criteria.WalletID != nil {
		whereClause += fmt.Sprintf(" AND t.wallet_id = $%d AND t.debt_share_cents >= 0", argID)
		args = append(args, *criteria.WalletID)
		argID++
	}
	if criteria.GoalID != nil {
		whereClause += fmt.Sprintf(" AND t.goal_id = $%d", argID)
		args = append(args, *criteria.GoalID)
		argID++
	}
	if criteria.TagID != nil {
		whereClause += fmt.Sprintf(" AND t.tags @> jsonb_build_array($%d::int)", argID)
		args = append(args, *criteria.TagID)
		argID++
	}
	if criteria.Type != nil {
		whereClause += fmt.Sprintf(" AND t.type = $%d", argID)
		args = append(args, *criteria.Type)
		argID++
	}

	return whereClause, args
}

// lineKey is what the transactions (t) on one line of a grouped search have in
// common. Only incomes and the parts of a loan payment (Transaction.IsLoanPart)
// are grouped; everything else is a line of its own.
const lineKey = `CASE
		WHEN t.type = 'INCOME' THEN 0
		WHEN t.debt_id IS NOT NULL AND t.full_price_cents = t.amount_in_cents AND t.debt_share_cents IN (0, t.amount_in_cents) THEN 0
		ELSE t.id
	END, t.type, t.debt_id, t.date, t.description, t.wallet_id`

func (r *TransactionRepository) SearchTransactions(userID int, criteria domain.TransactionSearchCriteria) ([]domain.TransactionDTO, error) {
	where, args := searchCondition(userID, criteria)
	first := (criteria.Page - 1) * criteria.PageSize
	n := len(args)

	columns := `t.id, t.date, t.description, t.amount_in_cents, t.type, t.is_pending, b.name as budget_name, g.name as goal_name, w.name as wallet_name, t.tags, t.debt_share_cents, t.full_price_cents`
	joins := `
		LEFT JOIN budgets b ON t.budget_id = b.id
		LEFT JOIN goals g ON t.goal_id = g.id
		LEFT JOIN wallets w ON t.wallet_id = w.id`

	var query string
	if criteria.Grouped {
		// A line is identified by its newest transaction, which also gives it
		// its place among the lines of the same day.
		query = `
		SELECT ` + columns + `, CASE WHEN l.size > 1 THEN l.group_id END
		FROM (
			SELECT m.id, m.group_id, m.size, DENSE_RANK() OVER (ORDER BY m.date DESC, m.group_id DESC) AS line
			FROM (
				SELECT t.id, t.date,
					MAX(t.id) OVER (PARTITION BY ` + lineKey + `) AS group_id,
					COUNT(*) OVER (PARTITION BY ` + lineKey + `) AS size
				FROM transactions t` + where + `
			) m
		) l
		JOIN transactions t ON t.id = l.id` + joins + fmt.Sprintf(`
		WHERE l.line > $%d AND l.line <= $%d
		ORDER BY l.line, t.id DESC`, n+1, n+2)
		args = append(args, first, first+criteria.PageSize)
	} else {
		query = `SELECT ` + columns + `, NULL::int FROM transactions t` + joins + where +
			fmt.Sprintf(" ORDER BY t.date DESC, t.id DESC LIMIT $%d OFFSET $%d", n+1, n+2)
		args = append(args, criteria.PageSize, first)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []domain.TransactionDTO
	for rows.Next() {
		var t domain.TransactionDTO
		var nullBudgetName, nullGoalName sql.NullString
		var nullWalletName sql.NullString
		var isPending *bool
		var tags []byte
		err := rows.Scan(&t.ID, &t.Date, &t.Description, &t.AmountInCents, &t.Type, &isPending, &nullBudgetName, &nullGoalName, &nullWalletName, &tags, &t.DebtShareInCents, &t.FullPriceInCents, &t.GroupID)
		if err != nil {
			return nil, err
		}
		t.TagIDs = unmarshalTagIDs(tags)
		t.GoalName = nullGoalName.String
		t.IsPending = isPending != nil && *isPending
		if nullBudgetName.Valid {
			t.BudgetName = nullBudgetName.String
		} else {
			t.BudgetName = ""
		}
		if nullWalletName.Valid {
			t.WalletName = nullWalletName.String
		} else {
			t.WalletName = ""
		}
		txs = append(txs, t)
	}
	return txs, nil
}

func (r *TransactionRepository) CountSearchedTransactions(userID int, criteria domain.TransactionSearchCriteria) (int, error) {
	where, args := searchCondition(userID, criteria)
	var count int
	err := r.db.QueryRow(`SELECT COUNT(t.id) FROM transactions t`+where, args...).Scan(&count)
	return count, err
}

func (r *TransactionRepository) CountSearchedLines(userID int, criteria domain.TransactionSearchCriteria) (int, error) {
	where, args := searchCondition(userID, criteria)
	query := `SELECT COUNT(*) FROM (SELECT 1 FROM transactions t` + where + ` GROUP BY ` + lineKey + `) lines`
	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func (r *TransactionRepository) SumSearchedTransactionAmounts(userID int, criteria domain.TransactionSearchCriteria) (int, error) {
	expense := `t.amount_in_cents`
	if criteria.WalletID != nil {
		// What was paid from the wallet; the search leaves out what the other
		// person paid.
		expense = `(CASE WHEN t.debt_share_cents > 0 THEN t.full_price_cents ELSE t.amount_in_cents END)`
	}
	query := `SELECT COALESCE(SUM(CASE WHEN t.type = 'EXPENSE' THEN -` + expense + ` ELSE t.amount_in_cents END), 0) FROM transactions t`
	where, args := searchCondition(userID, criteria)
	var sum int
	err := r.db.QueryRow(query+where, args...).Scan(&sum)
	return sum, err
}

func (r *TransactionRepository) DeleteTransaction(id int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var amount, debtShare, fullPrice int
	var tType domain.TransactionType
	var nullBudgetID, nullGoalID sql.NullInt32
	var walletID int
	var userID int
	queryFetch := `SELECT amount_in_cents, type, budget_id, goal_id, wallet_id, user_id, debt_share_cents, full_price_cents FROM transactions WHERE id = $1`
	err = tx.QueryRow(queryFetch, id).Scan(&amount, &tType, &nullBudgetID, &nullGoalID, &walletID, &userID, &debtShare, &fullPrice)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.ErrTransactionNotFound
		}
		return err
	}

	adjustment := -amount
	if tType == domain.Expense {
		adjustment = amount
	}

	if nullBudgetID.Valid {
		queryBudget := `UPDATE budgets SET balance_cents = balance_cents + $1 WHERE id = $2 AND user_id = $3`
		_, err = tx.Exec(queryBudget, adjustment, nullBudgetID.Int32, userID)
		if err != nil {
			return err
		}
	}

	queryWallet := `UPDATE wallets SET balance_cents = balance_cents + $1 WHERE id = $2 AND user_id = $3`
	deleted := domain.Transaction{Type: tType, AmountInCents: amount, DebtShareInCents: debtShare, FullPriceInCents: fullPrice}
	_, err = tx.Exec(queryWallet, -deleted.WalletEffectInCents(), walletID, userID)
	if err != nil {
		return err
	}
	if err := adjustGoalBalance(tx, nullableIntPtr(nullGoalID), adjustment); err != nil {
		return err
	}

	result, err := tx.Exec("DELETE FROM transactions WHERE id = $1", id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return domain.ErrTransactionNotFound
	}

	return tx.Commit()
}

func (r *TransactionRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec("DELETE FROM transactions WHERE user_id = $1", userID)
	return err
}

func (r *TransactionRepository) CreateTransfer(from, to domain.Transaction) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	fromTags := marshalTagIDs(from.TagIDs)
	query := `INSERT INTO transactions (user_id, date, budget_id, wallet_id, description, amount_in_cents, type, is_pending, tags)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err = tx.Exec(query, from.UserID, from.Date, from.BudgetID, from.WalletID, from.Description, from.AmountInCents, from.Type, from.IsPending, fromTags)
	if err != nil {
		return fmt.Errorf("failed to insert from-transaction: %w", err)
	}

	queryWalletFrom := `
		UPDATE wallets
		SET balance_cents = balance_cents - $1
		WHERE id = $2 AND user_id = $3
	`
	_, err = tx.Exec(queryWalletFrom, from.AmountInCents, from.WalletID, from.UserID)
	if err != nil {
		return fmt.Errorf("failed to update from-wallet balance: %w", err)
	}

	toTags := marshalTagIDs(to.TagIDs)
	query = `INSERT INTO transactions (user_id, date, budget_id, wallet_id, description, amount_in_cents, type, is_pending, tags)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err = tx.Exec(query, to.UserID, to.Date, to.BudgetID, to.WalletID, to.Description, to.AmountInCents, to.Type, to.IsPending, toTags)
	if err != nil {
		return fmt.Errorf("failed to insert to-transaction: %w", err)
	}

	queryWalletTo := `
		UPDATE wallets
		SET balance_cents = balance_cents + $1
		WHERE id = $2 AND user_id = $3
	`
	_, err = tx.Exec(queryWalletTo, to.AmountInCents, to.WalletID, to.UserID)
	if err != nil {
		return fmt.Errorf("failed to update to-wallet balance: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *TransactionRepository) CountTransactionsByBudgetID(budgetID int) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM transactions WHERE budget_id = $1`
	err := r.db.QueryRow(query, budgetID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count transactions for budget ID %d: %w", budgetID, err)
	}
	return count, nil
}

func (r *TransactionRepository) CountTransactionsByWalletID(walletID int) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM transactions WHERE wallet_id = $1`
	err := r.db.QueryRow(query, walletID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count transactions for wallet ID %d: %w", walletID, err)
	}
	return count, nil
}

func (r *TransactionRepository) CountTransactionsPerTag(userID int) (map[int]int, error) {
	query := `
		SELECT (e #>> '{}')::int, COUNT(*)
		FROM transactions t
		CROSS JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(t.tags) = 'array' THEN t.tags ELSE '[]'::jsonb END) e
		WHERE t.user_id = $1 AND jsonb_typeof(e) = 'number'
		GROUP BY 1`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to count transactions per tag: %w", err)
	}
	defer rows.Close()

	counts := make(map[int]int)
	for rows.Next() {
		var tagID, count int
		if err := rows.Scan(&tagID, &count); err != nil {
			return nil, err
		}
		counts[tagID] = count
	}
	return counts, rows.Err()
}

// adjustGoalBalance adds amount to the savings goal's balance, if there is a
// goal, inside the caller's SQL transaction.
func adjustGoalBalance(tx *sql.Tx, goalID *int, amount int) error {
	if goalID == nil {
		return nil
	}
	if _, err := tx.Exec(`UPDATE goals SET balance_cents = balance_cents + $1 WHERE id = $2`, amount, *goalID); err != nil {
		return fmt.Errorf("failed to update goal balance: %w", err)
	}
	return nil
}

func nullableIntPtr(n sql.NullInt32) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int32)
	return &v
}
