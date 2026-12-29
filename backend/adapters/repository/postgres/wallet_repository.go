package postgres

import (
	"database/sql"
	"fmt"
	"sort"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type WalletRepository struct {
	db *sql.DB
}

func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

func (r *WalletRepository) SaveWallet(w domain.Wallet) error {
	query := `INSERT INTO wallets (user_id, name, color, sort_order) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, w.UserID, w.Name, w.Color, w.SortOrder)
	return err
}

// SetWalletOrder writes all positions in one SQL transaction.
func (r *WalletRepository) SetWalletOrder(ids []int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := tx.Exec("UPDATE wallets SET sort_order = $1 WHERE id = $2", i, id); err != nil {
			return fmt.Errorf("failed to set the order of wallet %d: %w", id, err)
		}
	}
	return tx.Commit()
}

func (r *WalletRepository) UpdateWallet(w domain.Wallet) error {
	query := `
		UPDATE wallets
		SET name = $2, color = $3
	    WHERE id = $1`
	_, err := r.db.Exec(query, w.ID, w.Name, w.Color)
	return err
}
func (r *WalletRepository) GetWalletByID(id int) (domain.Wallet, error) {
	var w domain.Wallet
	query := `SELECT id, user_id, name, balance_cents, color, sort_order FROM wallets WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&w.ID, &w.UserID, &w.Name, &w.BalanceCents, &w.Color, &w.SortOrder)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Wallet{}, domain.ErrWalletNotFound
		}
		return domain.Wallet{}, err
	}
	return w, nil
}

func (r *WalletRepository) FindWalletsByUser(userID int) ([]domain.Wallet, error) {
	query := `SELECT id, user_id, name, balance_cents, color, sort_order FROM wallets WHERE user_id = $1 ORDER BY id ASC`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Wallet
	for rows.Next() {
		var w domain.Wallet
		if err := rows.Scan(&w.ID, &w.UserID, &w.Name, &w.BalanceCents, &w.Color, &w.SortOrder); err != nil {
			return nil, err
		}
		res = append(res, w)
	}
	return res, rows.Err()
}

func (r *WalletRepository) RecalculateWalletBalances(userID int) ([]domain.Wallet, error) {
	query := `
		UPDATE wallets w
		SET balance_cents = sub.total
		FROM (
			SELECT w2.id AS wallet_id,
			       COALESCE((
			           SELECT SUM(CASE
			               WHEN t.type <> 'EXPENSE' THEN t.amount_in_cents
			               WHEN t.debt_share_cents < 0 THEN 0
			               WHEN t.debt_share_cents > 0 THEN -t.full_price_cents
			               ELSE -t.amount_in_cents
			           END)
			           FROM transactions t WHERE t.wallet_id = w2.id
			       ), 0)
			       + COALESCE((
			           SELECT SUM(CASE WHEN d.direction = 'OWED_TO_ME' THEN -d.amount_in_cents ELSE d.amount_in_cents END)
			           FROM debts d WHERE d.wallet_id = w2.id AND NOT d.outside_wallet
			       ), 0) AS total
			FROM wallets w2
			WHERE w2.user_id = $1
		) sub
		WHERE w.id = sub.wallet_id
		RETURNING w.id, w.user_id, w.name, w.balance_cents, w.color, w.sort_order
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to recalculate wallet balances for user %d: %w", userID, err)
	}
	defer rows.Close()

	var res []domain.Wallet
	for rows.Next() {
		var w domain.Wallet
		if err := rows.Scan(&w.ID, &w.UserID, &w.Name, &w.BalanceCents, &w.Color, &w.SortOrder); err != nil {
			return nil, err
		}
		res = append(res, w)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sort.Slice(res, func(i, j int) bool {
		return res[i].ID < res[j].ID
	})
	return res, nil
}

func (r *WalletRepository) DeleteWallet(id int) error {
	_, err := r.db.Exec("DELETE FROM wallets WHERE id = $1", id)
	return err
}

func (r *WalletRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec("DELETE FROM wallets WHERE user_id = $1", userID)
	return err
}
