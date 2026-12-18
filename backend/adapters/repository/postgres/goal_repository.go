package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

// GoalRepository stores savings goals in goals. balance_cents is only moved
// by transactions (see TransactionRepository) and by Transfer.
type GoalRepository struct {
	db *sql.DB
}

func NewGoalRepository(db *sql.DB) *GoalRepository {
	return &GoalRepository{db: db}
}

const goalColumns = `id, user_id, name, target_cents, balance_cents, target_date, color, tags`

func scanGoal(row interface{ Scan(...any) error }) (domain.Goal, error) {
	var g domain.Goal
	var target sql.NullTime
	var tags []byte
	if err := row.Scan(&g.ID, &g.UserID, &g.Name, &g.TargetCents, &g.BalanceCents, &target, &g.Color, &tags); err != nil {
		return domain.Goal{}, err
	}
	if target.Valid {
		// target_date is a DATE: pin it to 12:00 UTC like the service does.
		d := domain.CalendarDate(target.Time.Year(), target.Time.Month(), target.Time.Day())
		g.TargetDate = &d
	}
	g.TagIDs = unmarshalTagIDs(tags)
	return g, nil
}

func goalDateParam(t *time.Time) any {
	if t == nil {
		return nil
	}
	return billDateParam(*t)
}

func (r *GoalRepository) SaveGoal(g domain.Goal) (int, error) {
	var id int
	err := r.db.QueryRow(`
		INSERT INTO goals (user_id, name, target_cents, target_date, color, tags)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`,
		g.UserID, g.Name, g.TargetCents, goalDateParam(g.TargetDate), g.Color, marshalTagIDs(g.TagIDs),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error saving goal: %w", err)
	}
	return id, nil
}

func (r *GoalRepository) GetGoalByID(id int) (domain.Goal, error) {
	g, err := scanGoal(r.db.QueryRow(`SELECT `+goalColumns+` FROM goals WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return domain.Goal{}, domain.ErrGoalNotFound
	}
	if err != nil {
		return domain.Goal{}, fmt.Errorf("error getting goal by ID: %w", err)
	}
	return g, nil
}

func (r *GoalRepository) FindGoalsByUser(userID int) ([]domain.Goal, error) {
	rows, err := r.db.Query(`SELECT `+goalColumns+` FROM goals WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		return nil, fmt.Errorf("error finding goals by user: %w", err)
	}
	defer rows.Close()
	var goals []domain.Goal
	for rows.Next() {
		g, err := scanGoal(rows)
		if err != nil {
			return nil, fmt.Errorf("error scanning goal row: %w", err)
		}
		goals = append(goals, g)
	}
	return goals, rows.Err()
}

func (r *GoalRepository) UpdateGoal(g domain.Goal) error {
	res, err := r.db.Exec(`
		UPDATE goals
		SET name = $1, target_cents = $2, target_date = $3, color = $4, tags = $5
		WHERE id = $6 AND user_id = $7`,
		g.Name, g.TargetCents, goalDateParam(g.TargetDate), g.Color, marshalTagIDs(g.TagIDs), g.ID, g.UserID)
	if err != nil {
		return fmt.Errorf("error updating goal: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for update: %w", err)
	} else if n == 0 {
		return domain.ErrGoalNotFound
	}
	return nil
}

// DeleteGoal deletes the goal; transactions.goal_id is ON DELETE SET NULL.
func (r *GoalRepository) DeleteGoal(id int) error {
	res, err := r.db.Exec(`DELETE FROM goals WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("error deleting goal: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for delete: %w", err)
	} else if n == 0 {
		return domain.ErrGoalNotFound
	}
	return nil
}

func (r *GoalRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec(`DELETE FROM goals WHERE user_id = $1`, userID)
	return err
}

func (r *GoalRepository) Transfer(from, to domain.Envelope, amount int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	if err := adjustEnvelope(tx, from, -amount); err != nil {
		return err
	}
	if err := adjustEnvelope(tx, to, amount); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transfer: %w", err)
	}
	return nil
}

func adjustEnvelope(tx *sql.Tx, e domain.Envelope, amount int) error {
	table, notFound := "budgets", domain.ErrBudgetNotFound
	if e.Kind == domain.EnvelopeGoal {
		table, notFound = "goals", domain.ErrGoalNotFound
	}
	res, err := tx.Exec(`UPDATE `+table+` SET balance_cents = balance_cents + $1 WHERE id = $2`, amount, e.ID)
	if err != nil {
		return fmt.Errorf("failed to update %s balance: %w", table, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return notFound
	}
	return nil
}
