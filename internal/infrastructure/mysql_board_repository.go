package infrastructure

import (
	"database/sql"
	"errors"
	"fmt"

	"kanban-dashboard/internal/domain/board"
	"kanban-dashboard/internal/domain/card"

	_ "github.com/go-sql-driver/mysql"
)

var _ board.Repository = (*MySQLBoardRepository)(nil)

type MySQLBoardRepository struct {
	db *sql.DB
}

func NewMySQLBoardRepository(db *sql.DB) *MySQLBoardRepository {
	return &MySQLBoardRepository{db: db}
}

func (r *MySQLBoardRepository) CreateBoard(b *board.Board) error {
	_, err := r.db.Exec(
		"INSERT INTO boards (id, title, description) VALUES (?, ?, ?)",
		b.ID,
		b.Title,
		b.Description,
	)
	if err != nil {
		return fmt.Errorf("creating board: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) ListBoards() ([]board.Board, error) {
	rows, err := r.db.Query(`
		SELECT id, title, COALESCE(description, ''), created_at
		FROM boards
		ORDER BY created_at, id
	`)
	if err != nil {
		return nil, fmt.Errorf("listing boards: %w", err)
	}

	boards := make([]board.Board, 0)
	for rows.Next() {
		var b board.Board
		if err := rows.Scan(&b.ID, &b.Title, &b.Description, &b.CreatedAt); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scanning board: %w", err)
		}
		boards = append(boards, b)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterating boards: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("closing board rows: %w", err)
	}

	for i := range boards {
		boards[i].Columns, err = r.listColumns(boards[i].ID)
		if err != nil {
			return nil, err
		}
	}
	return boards, nil
}

func (r *MySQLBoardRepository) GetBoard(id string) (*board.Board, error) {
	b := &board.Board{}
	err := r.db.QueryRow(`
		SELECT id, title, COALESCE(description, ''), created_at
		FROM boards
		WHERE id = ?
	`, id).Scan(&b.ID, &b.Title, &b.Description, &b.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, board.ErrBoardNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting board: %w", err)
	}

	b.Columns, err = r.listColumns(id)
	if err != nil {
		return nil, err
	}
	for i := range b.Columns {
		b.Columns[i].Cards = make([]card.Card, 0)
	}

	cards, err := r.ListCards(id)
	if err != nil {
		return nil, err
	}
	columnIndexes := make(map[string]int, len(b.Columns))
	for i := range b.Columns {
		columnIndexes[b.Columns[i].ID] = i
	}
	for _, c := range cards {
		if index, ok := columnIndexes[c.ColumnID]; ok {
			b.Columns[index].Cards = append(b.Columns[index].Cards, c)
		}
	}
	return b, nil
}

func (r *MySQLBoardRepository) UpdateBoard(b *board.Board) error {
	var exists int
	if err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM boards WHERE id = ?)", b.ID).Scan(&exists); err != nil {
		return fmt.Errorf("checking board before update: %w", err)
	}
	if exists == 0 {
		return board.ErrBoardNotFound
	}

	_, err := r.db.Exec(
		"UPDATE boards SET title = ?, description = ? WHERE id = ?",
		b.Title,
		b.Description,
		b.ID,
	)
	if err != nil {
		return fmt.Errorf("updating board: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) DeleteBoard(id string) error {
	result, err := r.db.Exec("DELETE FROM boards WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting board: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking deleted board: %w", err)
	}
	if affected == 0 {
		return board.ErrBoardNotFound
	}
	return nil
}

func (r *MySQLBoardRepository) listColumns(boardID string) ([]board.Column, error) {
	rows, err := r.db.Query(`
		SELECT c.id, c.board_id, c.title, c.wip_limit, c.position, COUNT(cards.id)
		FROM columns c
		LEFT JOIN cards ON cards.column_id = c.id
		WHERE c.board_id = ?
		GROUP BY c.id, c.board_id, c.title, c.wip_limit, c.position
		ORDER BY c.position, c.id
	`, boardID)
	if err != nil {
		return nil, fmt.Errorf("listing columns: %w", err)
	}
	defer rows.Close()

	columns := make([]board.Column, 0)
	for rows.Next() {
		var c board.Column
		if err := rows.Scan(
			&c.ID,
			&c.BoardID,
			&c.Title,
			&c.WipLimit,
			&c.Position,
			&c.CurrentCards,
		); err != nil {
			return nil, fmt.Errorf("scanning column: %w", err)
		}
		columns = append(columns, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating columns: %w", err)
	}
	return columns, nil
}

func (r *MySQLBoardRepository) CreateColumn(c *board.Column) error {
	_, err := r.db.Exec(
		"INSERT INTO columns (id, board_id, title, wip_limit, position) VALUES (?, ?, ?, ?, ?)",
		c.ID,
		c.BoardID,
		c.Title,
		c.WipLimit,
		c.Position,
	)
	if err != nil {
		return fmt.Errorf("creating column: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) UpdateColumn(c *board.Column) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("starting column update: %w", err)
	}
	defer tx.Rollback()

	var current board.Column
	err = tx.QueryRow(
		"SELECT id, wip_limit FROM columns WHERE id = ? FOR UPDATE",
		c.ID,
	).Scan(&current.ID, &current.WipLimit)
	if errors.Is(err, sql.ErrNoRows) {
		return board.ErrColumnNotFound
	}
	if err != nil {
		return fmt.Errorf("locking column: %w", err)
	}

	if err := tx.QueryRow(
		"SELECT COUNT(*) FROM cards WHERE column_id = ?",
		c.ID,
	).Scan(&current.CurrentCards); err != nil {
		return fmt.Errorf("counting cards in column: %w", err)
	}
	if c.WipLimit > 0 && current.CurrentCards > c.WipLimit {
		return board.ErrWipLimitExceeded
	}

	if _, err := tx.Exec(
		"UPDATE columns SET title = ?, wip_limit = ?, position = ? WHERE id = ?",
		c.Title,
		c.WipLimit,
		c.Position,
		c.ID,
	); err != nil {
		return fmt.Errorf("updating column: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing column update: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) DeleteColumn(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("starting column deletion: %w", err)
	}
	defer tx.Rollback()

	var lockedID string
	err = tx.QueryRow("SELECT id FROM columns WHERE id = ? FOR UPDATE", id).Scan(&lockedID)
	if errors.Is(err, sql.ErrNoRows) {
		return board.ErrColumnNotFound
	}
	if err != nil {
		return fmt.Errorf("locking column: %w", err)
	}

	var cardCount int
	if err := tx.QueryRow(
		"SELECT COUNT(*) FROM cards WHERE column_id = ?",
		id,
	).Scan(&cardCount); err != nil {
		return fmt.Errorf("counting cards before column deletion: %w", err)
	}
	if cardCount > 0 {
		return board.ErrColumnNotEmpty
	}

	if _, err := tx.Exec("DELETE FROM columns WHERE id = ?", id); err != nil {
		return fmt.Errorf("deleting column: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing column deletion: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) CreateCard(c *card.Card) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("starting card creation: %w", err)
	}
	defer tx.Rollback()

	column, err := lockColumnWithCount(tx, c.ColumnID)
	if err != nil {
		return err
	}
	if !column.CanAddCard() {
		return board.ErrWipLimitExceeded
	}
	if err := tx.QueryRow(
		"SELECT COALESCE(MAX(position), -1) + 1 FROM cards WHERE column_id = ?",
		c.ColumnID,
	).Scan(&c.Position); err != nil {
		return fmt.Errorf("finding card position: %w", err)
	}

	_, err = tx.Exec(`
		INSERT INTO cards
			(id, column_id, title, description, priority, due_date, position)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, c.ID, c.ColumnID, c.Title, c.Description, c.Priority, c.DueDate, c.Position)
	if err != nil {
		return fmt.Errorf("creating card: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing card creation: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) ListCards(boardID string) ([]card.Card, error) {
	query := `
		SELECT c.id, c.column_id, c.title, COALESCE(c.description, ''),
			COALESCE(c.priority, ''), c.due_date, c.created_at, c.position,
			c.started_at, c.completed_at
		FROM cards c
		JOIN columns col ON col.id = c.column_id
	`
	args := []any{}
	if boardID != "" {
		query += " WHERE col.board_id = ?"
		args = append(args, boardID)
	}
	query += " ORDER BY col.position, c.position, c.created_at, c.id"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing cards: %w", err)
	}
	defer rows.Close()

	cards := make([]card.Card, 0)
	for rows.Next() {
		var c card.Card
		var dueDate, startedAt, completedAt sql.NullTime
		if err := rows.Scan(
			&c.ID,
			&c.ColumnID,
			&c.Title,
			&c.Description,
			&c.Priority,
			&dueDate,
			&c.CreatedAt,
			&c.Position,
			&startedAt,
			&completedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning card: %w", err)
		}
		if dueDate.Valid {
			c.DueDate = &dueDate.Time
		}
		if startedAt.Valid {
			c.StartedAt = &startedAt.Time
		}
		if completedAt.Valid {
			c.CompletedAt = &completedAt.Time
		}
		cards = append(cards, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating cards: %w", err)
	}
	return cards, nil
}

func (r *MySQLBoardRepository) UpdateCard(c *card.Card) error {
	var exists int
	if err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM cards WHERE id = ?)", c.ID).Scan(&exists); err != nil {
		return fmt.Errorf("checking card before update: %w", err)
	}
	if exists == 0 {
		return board.ErrCardNotFound
	}
	if _, err := r.db.Exec(`
		UPDATE cards
		SET title = ?, description = ?, priority = ?, due_date = ?, position = ?
		WHERE id = ?
	`, c.Title, c.Description, c.Priority, c.DueDate, c.Position, c.ID); err != nil {
		return fmt.Errorf("updating card: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) DeleteCard(id string) error {
	result, err := r.db.Exec("DELETE FROM cards WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting card: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking deleted card: %w", err)
	}
	if affected == 0 {
		return board.ErrCardNotFound
	}
	return nil
}

func (r *MySQLBoardRepository) MoveCard(cardID, targetColumnID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("starting card move: %w", err)
	}
	defer tx.Rollback()

	var sourceColumnID, sourceBoardID string
	err = tx.QueryRow(`
		SELECT c.column_id, col.board_id
		FROM cards c
		JOIN columns col ON col.id = c.column_id
		WHERE c.id = ?
		FOR UPDATE
	`, cardID).Scan(&sourceColumnID, &sourceBoardID)
	if errors.Is(err, sql.ErrNoRows) {
		return board.ErrCardNotFound
	}
	if err != nil {
		return fmt.Errorf("locking card before move: %w", err)
	}
	if sourceColumnID == targetColumnID {
		return tx.Commit()
	}

	targetColumn, err := lockColumnWithCount(tx, targetColumnID)
	if err != nil {
		return err
	}
	if sourceBoardID != targetColumn.BoardID {
		return board.ErrDifferentBoard
	}
	if !targetColumn.CanAddCard() {
		return board.ErrWipLimitExceeded
	}

	var minPosition, maxPosition sql.NullInt64
	if err := tx.QueryRow(
		"SELECT MIN(position), MAX(position) FROM columns WHERE board_id = ?",
		targetColumn.BoardID,
	).Scan(&minPosition, &maxPosition); err != nil {
		return fmt.Errorf("finding workflow bounds: %w", err)
	}

	var nextCardPosition int
	if err := tx.QueryRow(
		"SELECT COALESCE(MAX(position), -1) + 1 FROM cards WHERE column_id = ?",
		targetColumnID,
	).Scan(&nextCardPosition); err != nil {
		return fmt.Errorf("finding destination card position: %w", err)
	}

	started := targetColumn.Position > int(minPosition.Int64)
	completed := targetColumn.Position == int(maxPosition.Int64)
	_, err = tx.Exec(`
		UPDATE cards
		SET column_id = ?,
			position = ?,
			started_at = CASE WHEN ? THEN COALESCE(started_at, CURRENT_TIMESTAMP) ELSE started_at END,
			completed_at = CASE WHEN ? THEN COALESCE(completed_at, CURRENT_TIMESTAMP) ELSE completed_at END
		WHERE id = ?
	`, targetColumnID, nextCardPosition, started, completed, cardID)
	if err != nil {
		return fmt.Errorf("moving card: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing card move: %w", err)
	}
	return nil
}

func (r *MySQLBoardRepository) Metrics(boardID string) (board.Metrics, error) {
	metrics := board.Metrics{
		CardsByColumn: make(map[string]int),
		WIPByColumn:   make(map[string]board.WIP),
	}
	if boardID != "" {
		var exists int
		if err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM boards WHERE id = ?)", boardID).Scan(&exists); err != nil {
			return metrics, fmt.Errorf("checking board for metrics: %w", err)
		}
		if exists == 0 {
			return metrics, board.ErrBoardNotFound
		}
	}

	columnQuery := `
		SELECT col.id, col.wip_limit, COUNT(c.id)
		FROM columns col
		LEFT JOIN cards c ON c.column_id = col.id
	`
	columnArgs := []any{}
	if boardID != "" {
		columnQuery += " WHERE col.board_id = ?"
		columnArgs = append(columnArgs, boardID)
	}
	columnQuery += " GROUP BY col.id, col.wip_limit, col.position ORDER BY col.position, col.id"

	rows, err := r.db.Query(columnQuery, columnArgs...)
	if err != nil {
		return metrics, fmt.Errorf("querying column metrics: %w", err)
	}
	for rows.Next() {
		var columnID string
		var wipLimit, current int
		if err := rows.Scan(&columnID, &wipLimit, &current); err != nil {
			rows.Close()
			return metrics, fmt.Errorf("scanning column metrics: %w", err)
		}
		metrics.CardsByColumn[columnID] = current
		metrics.WIPByColumn[columnID] = board.WIP{Current: current, Limit: wipLimit}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return metrics, fmt.Errorf("iterating column metrics: %w", err)
	}
	if err := rows.Close(); err != nil {
		return metrics, fmt.Errorf("closing column metrics: %w", err)
	}

	query := `
		SELECT COUNT(*),
			COALESCE(AVG(TIMESTAMPDIFF(SECOND, c.created_at, c.completed_at) / 3600.0), 0),
			COALESCE(AVG(TIMESTAMPDIFF(SECOND, c.started_at, c.completed_at) / 3600.0), 0)
		FROM cards c
		JOIN columns col ON col.id = c.column_id
		WHERE c.completed_at IS NOT NULL
	`
	args := []any{}
	if boardID != "" {
		query += " AND col.board_id = ?"
		args = append(args, boardID)
	}
	if err := r.db.QueryRow(query, args...).Scan(
		&metrics.CompletedCards,
		&metrics.AvgLeadTimeHours,
		&metrics.AvgCycleTimeHours,
	); err != nil {
		return metrics, fmt.Errorf("querying flow metrics: %w", err)
	}
	return metrics, nil
}

func lockColumnWithCount(tx *sql.Tx, columnID string) (board.Column, error) {
	var column board.Column
	err := tx.QueryRow(`
		SELECT id, board_id, title, wip_limit, position
		FROM columns
		WHERE id = ?
		FOR UPDATE
	`, columnID).Scan(
		&column.ID,
		&column.BoardID,
		&column.Title,
		&column.WipLimit,
		&column.Position,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return column, board.ErrColumnNotFound
	}
	if err != nil {
		return column, fmt.Errorf("locking destination column: %w", err)
	}
	if err := tx.QueryRow(
		"SELECT COUNT(*) FROM cards WHERE column_id = ?",
		columnID,
	).Scan(&column.CurrentCards); err != nil {
		return column, fmt.Errorf("counting cards in destination column: %w", err)
	}
	return column, nil
}
