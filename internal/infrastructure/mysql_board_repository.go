package infrastructure

import (
	"database/sql"
	"errors"
	"fmt"

	"kanban-dashboard/internal/application"
	"kanban-dashboard/internal/domain/board"
	"kanban-dashboard/internal/domain/card"

	_ "github.com/go-sql-driver/mysql"
)

type MySQLBoardRepository struct {
	db *sql.DB
}

var _ application.Repository = (*MySQLBoardRepository)(nil)

func NewMySQLBoardRepository(db *sql.DB) *MySQLBoardRepository {
	return &MySQLBoardRepository{db: db}
}

func (r *MySQLBoardRepository) CreateBoard(b *board.Board) error {
	_, err := r.db.Exec("INSERT INTO boards (id, title) VALUES (?, ?)", b.ID, b.Title)
	if err != nil {
		return fmt.Errorf("error saving board: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) ListBoards() ([]board.Board, error) {
	rows, err := r.db.Query("SELECT id, title FROM boards ORDER BY created_at")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	boards := []board.Board{}
	for rows.Next() {
		var b board.Board
		if err := rows.Scan(&b.ID, &b.Title); err != nil {
			return nil, err
		}
		boards = append(boards, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range boards {
		cols, err := r.columnsByBoard(boards[i].ID)
		if err != nil {
			return nil, err
		}
		boards[i].Columns = cols
	}
	return boards, nil
}

func (r *MySQLBoardRepository) columnsByBoard(boardID string) ([]board.Column, error) {
	rows, err := r.db.Query(
		"SELECT id, board_id, title, wip_limit, position FROM columns WHERE board_id = ? ORDER BY position",
		boardID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols := []board.Column{}
	for rows.Next() {
		var c board.Column
		if err := rows.Scan(&c.ID, &c.BoardID, &c.Title, &c.WipLimit, &c.Position); err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	return cols, rows.Err()
}

func (r *MySQLBoardRepository) CreateColumn(c *board.Column) error {
	_, err := r.db.Exec(
		"INSERT INTO columns (id, board_id, title, wip_limit, position) VALUES (?, ?, ?, ?, ?)",
		c.ID, c.BoardID, c.Title, c.WipLimit, c.Position,
	)
	if err != nil {
		return fmt.Errorf("error saving column: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) CreateCard(c *card.Card) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	col, count, err := lockColumnWithCount(tx, c.ColumnID)
	if err != nil {
		return err
	}
	if !col.CanAddCard(count) {
		return board.ErrWipLimitExceeded
	}

	_, err = tx.Exec(
		"INSERT INTO cards (id, column_id, title, description, priority) VALUES (?, ?, ?, ?, ?)",
		c.ID, c.ColumnID, c.Title, c.Description, c.Priority,
	)
	if err != nil {
		return fmt.Errorf("error saving card: %w", err)
	}
	return tx.Commit()
}

func (r *MySQLBoardRepository) ListCards() ([]card.Card, error) {
	rows, err := r.db.Query(
		"SELECT id, column_id, title, COALESCE(description, ''), COALESCE(priority, ''), created_at, started_at, completed_at FROM cards",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cards := []card.Card{}
	for rows.Next() {
		var c card.Card
		var started, completed sql.NullTime
		if err := rows.Scan(&c.ID, &c.ColumnID, &c.Title, &c.Description, &c.Priority, &c.CreatedAt, &started, &completed); err != nil {
			return nil, err
		}
		if started.Valid {
			t := started.Time
			c.StartedAt = &t
		}
		if completed.Valid {
			t := completed.Time
			c.CompletedAt = &t
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

func (r *MySQLBoardRepository) MoveCard(cardID, targetColumnID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentColumnID string
	err = tx.QueryRow("SELECT column_id FROM cards WHERE id = ? FOR UPDATE", cardID).Scan(&currentColumnID)
	if errors.Is(err, sql.ErrNoRows) {
		return board.ErrCardNotFound
	}
	if err != nil {
		return err
	}

	col, count, err := lockColumnWithCount(tx, targetColumnID)
	if err != nil {
		return err
	}

	if currentColumnID != targetColumnID && !col.CanAddCard(count) {
		return board.ErrWipLimitExceeded
	}

	minPos, maxPos, err := boardPositionBounds(tx, col.BoardID)
	if err != nil {
		return err
	}
	active := col.Position > minPos
	done := col.Position == maxPos

	_, err = tx.Exec(
		`UPDATE cards
		 SET column_id = ?,
		     started_at = CASE WHEN ? AND started_at IS NULL THEN NOW() ELSE started_at END,
		     completed_at = CASE WHEN ? AND completed_at IS NULL THEN NOW() ELSE completed_at END
		 WHERE id = ?`,
		targetColumnID, active, done, cardID,
	)
	if err != nil {
		return fmt.Errorf("error moving card: %w", err)
	}
	return tx.Commit()
}

func (r *MySQLBoardRepository) Metrics() (application.Metrics, error) {
	metrics := application.Metrics{CardsByColumn: make(map[string]int)}

	rows, err := r.db.Query("SELECT column_id, COUNT(*) FROM cards GROUP BY column_id")
	if err != nil {
		return metrics, err
	}
	defer rows.Close()
	for rows.Next() {
		var colID string
		var count int
		if err := rows.Scan(&colID, &count); err != nil {
			return metrics, err
		}
		metrics.CardsByColumn[colID] = count
	}
	if err := rows.Err(); err != nil {
		return metrics, err
	}

	err = r.db.QueryRow(
		`SELECT
		     COUNT(*),
		     COALESCE(AVG(TIMESTAMPDIFF(MINUTE, created_at, completed_at) / 60.0), 0),
		     COALESCE(AVG(TIMESTAMPDIFF(MINUTE, started_at, completed_at) / 60.0), 0)
		 FROM cards
		 WHERE completed_at IS NOT NULL`,
	).Scan(&metrics.CompletedCards, &metrics.AvgLeadTimeHours, &metrics.AvgCycleTimeHours)
	if err != nil {
		return metrics, err
	}
	return metrics, nil
}

func lockColumnWithCount(tx *sql.Tx, columnID string) (board.Column, int, error) {
	var col board.Column
	err := tx.QueryRow(
		"SELECT id, board_id, title, wip_limit, position FROM columns WHERE id = ? FOR UPDATE",
		columnID,
	).Scan(&col.ID, &col.BoardID, &col.Title, &col.WipLimit, &col.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return col, 0, board.ErrColumnNotFound
	}
	if err != nil {
		return col, 0, err
	}

	var count int
	if err := tx.QueryRow("SELECT COUNT(*) FROM cards WHERE column_id = ?", columnID).Scan(&count); err != nil {
		return col, 0, err
	}
	return col, count, nil
}

func boardPositionBounds(tx *sql.Tx, boardID string) (int, int, error) {
	var minPos, maxPos sql.NullInt64
	if err := tx.QueryRow("SELECT MIN(position), MAX(position) FROM columns WHERE board_id = ?", boardID).Scan(&minPos, &maxPos); err != nil {
		return 0, 0, err
	}
	return int(minPos.Int64), int(maxPos.Int64), nil
}
