package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type BillRepository struct {
	db *sql.DB
}

func NewBillRepository(db *sql.DB) *BillRepository {
	return &BillRepository{db: db}
}

const billColumns = `id, user_id, description, amount_in_cents, frequency, due_day, due_month, next_due_date, budget_id, wallet_id`

// next_due_date is a DATE: write it as a plain date so no time zone can shift
// the day, and pin what is read back to 12:00 UTC like the service does.
func billDateParam(t time.Time) string {
	return t.UTC().Format("2006-01-02")
}

func scanBill(row interface{ Scan(...any) error }) (domain.Bill, error) {
	var b domain.Bill
	var due time.Time
	if err := row.Scan(&b.ID, &b.UserID, &b.Description, &b.AmountInCents, &b.Frequency, &b.DueDay, &b.DueMonth, &due, &b.BudgetID, &b.WalletID); err != nil {
		return domain.Bill{}, err
	}
	b.NextDueDate = domain.CalendarDate(due.Year(), due.Month(), due.Day())
	return b, nil
}

func (r *BillRepository) SaveBill(b domain.Bill) (int, error) {
	query := `
		INSERT INTO bills (user_id, description, amount_in_cents, frequency, due_day, due_month, next_due_date, budget_id, wallet_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	var id int
	err := r.db.QueryRow(query, b.UserID, b.Description, b.AmountInCents, b.Frequency, b.DueDay, b.DueMonth, billDateParam(b.NextDueDate), b.BudgetID, b.WalletID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error saving bill: %w", err)
	}
	return id, nil
}

func (r *BillRepository) GetBillByID(id int) (domain.Bill, error) {
	b, err := scanBill(r.db.QueryRow(`SELECT `+billColumns+` FROM bills WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return domain.Bill{}, domain.ErrBillNotFound
	}
	if err != nil {
		return domain.Bill{}, fmt.Errorf("error getting bill by ID: %w", err)
	}
	return b, nil
}

func (r *BillRepository) FindBillsByUser(userID int) ([]domain.Bill, error) {
	rows, err := r.db.Query(`SELECT `+billColumns+` FROM bills WHERE user_id = $1 ORDER BY next_due_date ASC, description ASC, id ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("error finding bills by user: %w", err)
	}
	defer rows.Close()

	var bills []domain.Bill
	for rows.Next() {
		b, err := scanBill(rows)
		if err != nil {
			return nil, fmt.Errorf("error scanning bill row: %w", err)
		}
		bills = append(bills, b)
	}
	return bills, rows.Err()
}

func (r *BillRepository) UpdateBill(b domain.Bill) error {
	query := `
		UPDATE bills
		SET description = $1, amount_in_cents = $2, frequency = $3, due_day = $4, due_month = $5, next_due_date = $6, budget_id = $7, wallet_id = $8
		WHERE id = $9 AND user_id = $10
	`
	res, err := r.db.Exec(query, b.Description, b.AmountInCents, b.Frequency, b.DueDay, b.DueMonth, billDateParam(b.NextDueDate), b.BudgetID, b.WalletID, b.ID, b.UserID)
	if err != nil {
		return fmt.Errorf("error updating bill: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for update: %w", err)
	} else if n == 0 {
		return domain.ErrBillNotFound
	}
	return nil
}

func (r *BillRepository) DeleteBill(id int) error {
	res, err := r.db.Exec(`DELETE FROM bills WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("error deleting bill: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for delete: %w", err)
	} else if n == 0 {
		return domain.ErrBillNotFound
	}
	return nil
}

func (r *BillRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec(`DELETE FROM bills WHERE user_id = $1`, userID)
	return err
}
