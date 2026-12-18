package postgres

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type TagRepository struct {
	db *sql.DB
}

func NewTagRepository(db *sql.DB) *TagRepository {
	return &TagRepository{db: db}
}

func (r *TagRepository) SaveTag(t domain.Tag) (int, error) {
	var id int
	err := r.db.QueryRow(`INSERT INTO tags (user_id, name, color) VALUES ($1, $2, $3) RETURNING id`, t.UserID, t.Name, t.Color).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error saving tag: %w", err)
	}
	return id, nil
}

func (r *TagRepository) GetTagByID(id int) (domain.Tag, error) {
	var t domain.Tag
	err := r.db.QueryRow(`SELECT id, user_id, name, color FROM tags WHERE id = $1`, id).Scan(&t.ID, &t.UserID, &t.Name, &t.Color)
	if err == sql.ErrNoRows {
		return domain.Tag{}, domain.ErrTagNotFound
	}
	if err != nil {
		return domain.Tag{}, fmt.Errorf("error getting tag by ID: %w", err)
	}
	return t, nil
}

func (r *TagRepository) FindTagsByUser(userID int) ([]domain.Tag, error) {
	rows, err := r.db.Query(`SELECT id, user_id, name, color FROM tags WHERE user_id = $1 ORDER BY name ASC, id ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("error finding tags by user: %w", err)
	}
	defer rows.Close()

	var tags []domain.Tag
	for rows.Next() {
		var t domain.Tag
		if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.Color); err != nil {
			return nil, fmt.Errorf("error scanning tag row: %w", err)
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (r *TagRepository) UpdateTag(t domain.Tag) error {
	res, err := r.db.Exec(`UPDATE tags SET name = $1, color = $2 WHERE id = $3 AND user_id = $4`, t.Name, t.Color, t.ID, t.UserID)
	if err != nil {
		return fmt.Errorf("error updating tag: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for update: %w", err)
	} else if n == 0 {
		return domain.ErrTagNotFound
	}
	return nil
}

// DeleteTag removes the tag from every transaction and deletes it, in one SQL
// transaction.
func (r *TagRepository) DeleteTag(id int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE transactions SET tags = `+tagsWithoutSQL+` WHERE `+hasTagSQL, id); err != nil {
		return fmt.Errorf("error removing tag from transactions: %w", err)
	}
	if _, err := tx.Exec(`UPDATE goals SET tags = `+tagsWithoutSQL+` WHERE `+hasTagSQL, id); err != nil {
		return fmt.Errorf("error removing tag from goals: %w", err)
	}
	res, err := tx.Exec(`DELETE FROM tags WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("error deleting tag: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("error checking rows affected for delete: %w", err)
	} else if n == 0 {
		return domain.ErrTagNotFound
	}
	return tx.Commit()
}

func (r *TagRepository) DeleteAllByUser(userID int) error {
	_, err := r.db.Exec(`DELETE FROM tags WHERE user_id = $1`, userID)
	return err
}

// transactions.tags is a JSONB list of tag ids. These fragments take the tag
// id as $1.
const (
	// tagsArraySQL is the column as a list, whatever an old row holds.
	tagsArraySQL = `(CASE WHEN jsonb_typeof(tags) = 'array' THEN tags ELSE '[]'::jsonb END)`
	hasTagSQL    = `tags @> jsonb_build_array($1::int)`
	// tagsWithoutSQL is the list without the tag, in its order.
	tagsWithoutSQL = `(SELECT COALESCE(jsonb_agg(x.e ORDER BY x.i), '[]'::jsonb)
		FROM jsonb_array_elements(` + tagsArraySQL + `) WITH ORDINALITY AS x(e, i)
		WHERE x.e <> to_jsonb($1::int))`
)

// marshalTagIDs encodes the ids for the tags column, an empty list for nil.
func marshalTagIDs(ids []int) []byte {
	if ids == nil {
		ids = []int{}
	}
	b, _ := json.Marshal(ids)
	return b
}

// unmarshalTagIDs decodes the tags column; an empty or unreadable value is an
// empty list.
func unmarshalTagIDs(b []byte) []int {
	var ids []int
	if err := json.Unmarshal(b, &ids); err != nil || ids == nil {
		return []int{}
	}
	return ids
}

// idPlaceholders appends ids to args and returns "$n, $n+1, ..." for them.
func idPlaceholders(ids []int, args *[]any) string {
	placeholders := make([]string, len(ids))
	for i, id := range ids {
		*args = append(*args, id)
		placeholders[i] = fmt.Sprintf("$%d", len(*args))
	}
	return strings.Join(placeholders, ", ")
}
