package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type DebtRepository struct {
	db *sql.DB
}

func NewDebtRepository(db *sql.DB) *DebtRepository {
	return &DebtRepository{db: db}
}

// debtColumns ends with the sum and number of the linked shares, which the
// table does not hold: a row stores only the debt's own part (Debt.OwnPart).
const debtColumns = `id, user_id, description, wallet_id, amount_in_cents, direction, due_date, is_shared,
	(SELECT COALESCE(SUM(t.debt_share_cents), 0)::bigint FROM transactions t WHERE t.debt_id = debts.id),
	(SELECT COUNT(*) FROM transactions t WHERE t.debt_id = debts.id)`

// due_date is a DATE: write it as a plain date so no time zone can shift the
// day, and pin what is read back to 12:00 UTC like the service does.
func debtDueDateParam(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format("2006-01-02")
}

func scanDebt(row interface{ Scan(...any) error }) (domain.Debt, error) {
	var d domain.Debt
	var due sql.NullTime
	var linkedInCents, linkedCount int
	if err := row.Scan(&d.ID, &d.UserID, &d.Description, &d.WalletID, &d.AmountInCents, &d.Direction, &due, &d.IsShared, &linkedInCents, &linkedCount); err != nil {
		return domain.Debt{}, err
	}
	if due.Valid {
		pinned := domain.CalendarDate(due.Time.Year(), due.Time.Month(), due.Time.Day())
		d.DueDate = &pinned
	}
	return d.WithLinked(linkedInCents, linkedCount), nil
}

func adjustWalletBalance(tx *sql.Tx, walletID int, delta int) error {
	if _, err := tx.Exec(`UPDATE wallets SET balance_cents = balance_cents + $1 WHERE id = $2`, delta, walletID); err != nil {
		return fmt.Errorf("failed to adjust wallet balance: %w", err)
	}
	return nil
}

func (r *DebtRepository) SaveDebt(d domain.Debt) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO debts (user_id, description, wallet_id, amount_in_cents, direction, due_date, is_shared)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	d.LinkedInCents = 0 // a new debt has no transactions yet
	var id int
	if err := tx.QueryRow(query, d.UserID, d.Description, d.WalletID, d.AmountInCents, d.Direction, debtDueDateParam(d.DueDate), d.IsShared).Scan(&id); err != nil {
		return 0, fmt.Errorf("error saving debt: %w", err)
	}
	if err := adjustWalletBalance(tx, d.WalletID, d.WalletEffectInCents()); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *DebtRepository) GetDebtByID(id int) (domain.Debt, error) {
	d, err := scanDebt(r.db.QueryRow(`SELECT `+debtColumns+` FROM debts WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return domain.Debt{}, domain.ErrDebtNotFound
	}
	if err != nil {
		return domain.Debt{}, fmt.Errorf("error getting debt by ID: %w", err)
	}
	return d, nil
}

func (r *DebtRepository) FindDebtsByUser(userID int) ([]domain.Debt, error) {
	rows, err := r.db.Query(`SELECT `+debtColumns+` FROM debts WHERE user_id = $1 ORDER BY due_date ASC NULLS LAST, description ASC, id ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("error finding debts by user: %w", err)
	}
	defer rows.Close()

	var debts []domain.Debt
	for rows.Next() {
		d, err := scanDebt(rows)
		if err != nil {
			return nil, fmt.Errorf("error scanning debt row: %w", err)
		}
		debts = append(debts, d)
	}
	return debts, rows.Err()
}

func (r *DebtRepository) UpdateDebt(d domain.Debt) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Lock the row so a concurrent update cannot revert a stale effect.
	existing, err := scanDebt(tx.QueryRow(`SELECT `+debtColumns+` FROM debts WHERE id = $1 FOR UPDATE`, d.ID))
	if err == sql.ErrNoRows {
		return domain.ErrDebtNotFound
	}
	if err != nil {
		return fmt.Errorf("error reading debt for update: %w", err)
	}

	query := `
		UPDATE debts
		SET description = $1, wallet_id = $2, amount_in_cents = $3, direction = $4, due_date = $5, is_shared = $6
		WHERE id = $7 AND user_id = $8
	`
	d.LinkedInCents = existing.LinkedInCents
	own := d.OwnPart()
	if _, err := tx.Exec(query, d.Description, d.WalletID, own.AmountInCents, own.Direction, debtDueDateParam(d.DueDate), d.IsShared, d.ID, d.UserID); err != nil {
		return fmt.Errorf("error updating debt: %w", err)
	}
	if err := adjustWalletBalance(tx, existing.WalletID, -existing.WalletEffectInCents()); err != nil {
		return err
	}
	if err := adjustWalletBalance(tx, d.WalletID, d.WalletEffectInCents()); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *DebtRepository) DeleteDebt(id int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	existing, err := scanDebt(tx.QueryRow(`DELETE FROM debts WHERE id = $1 RETURNING `+debtColumns, id))
	if err == sql.ErrNoRows {
		return domain.ErrDebtNotFound
	}
	if err != nil {
		return fmt.Errorf("error deleting debt: %w", err)
	}
	if err := adjustWalletBalance(tx, existing.WalletID, -existing.WalletEffectInCents()); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteAllByUser removes the debts without touching wallet balances: it is
// only used to wipe all of a user's data, wallets included.
func (r *DebtRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec(`DELETE FROM debts WHERE user_id = $1`, userID)
	return err
}

func (r *DebtRepository) CountDebtsByWalletID(walletID int) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM debts WHERE wallet_id = $1`, walletID).Scan(&count)
	return count, err
}
