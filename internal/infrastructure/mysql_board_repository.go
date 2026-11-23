package infrastructure

import (
	"database/sql"
	"errors"
	"fmt"

	"kanban-dashboard/internal/domain/board"
	"kanban-dashboard/internal/domain/card"

	_ "github.com/go-sql-driver/mysql"
)

var ErrCardNotFound = errors.New("card not found")

type MySQLBoardRepository struct {
	db *sql.DB
}

func NewMySQLBoardRepository(db *sql.DB) *MySQLBoardRepository {
	return &MySQLBoardRepository{db: db}
}

// Save persiste un tablero en MySQL.
func (r *MySQLBoardRepository) Save(b *board.Board) error {
	query := "INSERT INTO boards (id, title) VALUES (?, ?)"

	_, err := r.db.Exec(query, b.ID, b.Title)
	if err != nil {
		return fmt.Errorf("error saving board: %w", err)
	}

	return nil
}

// SaveCard guarda una tarjeta respetando el límite WIP de su columna.
func (r *MySQLBoardRepository) SaveCard(
	id, columnID, title, description, priority string,
) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("error starting transaction: %w", err)
	}
	defer tx.Rollback()

	var wipLimit int

	err = tx.QueryRow(
		"SELECT wip_limit FROM columns WHERE id = ? FOR UPDATE",
		columnID,
	).Scan(&wipLimit)

	if errors.Is(err, sql.ErrNoRows) {
		return board.ErrColumnNotFound
	}
	if err != nil {
		return fmt.Errorf("error checking column: %w", err)
	}

	var currentCount int

	err = tx.QueryRow(
		"SELECT COUNT(*) FROM cards WHERE column_id = ?",
		columnID,
	).Scan(&currentCount)

	if err != nil {
		return fmt.Errorf("error counting cards: %w", err)
	}

	if wipLimit > 0 && currentCount >= wipLimit {
		return board.ErrWipLimitExceeded
	}

	_, err = tx.Exec(
		`INSERT INTO cards
		(id, column_id, title, description, priority)
		VALUES (?, ?, ?, ?, ?)`,
		id,
		columnID,
		title,
		description,
		priority,
	)

	if err != nil {
		return fmt.Errorf("error saving card: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}

	return nil
}

// GetAllBoards obtiene los tableros y sus columnas desde MySQL.
func (r *MySQLBoardRepository) GetAllBoards() ([]board.Board, error) {
	rows, err := r.db.Query(
		"SELECT id, title FROM boards",
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving boards: %w", err)
	}

	var boards []board.Board

	for rows.Next() {
		var b board.Board

		if err := rows.Scan(&b.ID, &b.Title); err != nil {
			rows.Close()
			return nil, fmt.Errorf("error scanning board: %w", err)
		}

		b.Columns = make([]board.Column, 0)
		boards = append(boards, b)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("error iterating boards: %w", err)
	}

	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("error closing board rows: %w", err)
	}

	// Recuperamos las columnas de cada tablero,
	// incluyendo el límite WIP y las tarjetas actuales.
	for i := range boards {
		colRows, err := r.db.Query(`
			SELECT
				c.id,
				c.title,
				c.wip_limit,
				COUNT(cards.id) AS current_cards
			FROM columns c
			LEFT JOIN cards
				ON cards.column_id = c.id
			WHERE c.board_id = ?
			GROUP BY
				c.id,
				c.title,
				c.wip_limit,
				c.position
			ORDER BY c.position
		`, boards[i].ID)

		if err != nil {
			return nil, fmt.Errorf("error retrieving columns: %w", err)
		}

		for colRows.Next() {
			var col board.Column

			if err := colRows.Scan(
				&col.ID,
				&col.Title,
				&col.WipLimit,
				&col.CurrentCards,
			); err != nil {
				colRows.Close()
				return nil, fmt.Errorf("error scanning column: %w", err)
			}

			boards[i].Columns = append(boards[i].Columns, col)
		}

		if err := colRows.Err(); err != nil {
			colRows.Close()
			return nil, fmt.Errorf("error iterating columns: %w", err)
		}

		if err := colRows.Close(); err != nil {
			return nil, fmt.Errorf("error closing column rows: %w", err)
		}
	}

	return boards, nil
}

// GetAllCards obtiene todas las tarjetas.
func (r *MySQLBoardRepository) GetAllCards() ([]card.Card, error) {
	rows, err := r.db.Query(`
		SELECT
			id,
			column_id,
			title,
			description,
			priority,
			created_at
		FROM cards
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []card.Card

	for rows.Next() {
		var c card.Card

		if err := rows.Scan(
			&c.ID,
			&c.ColumnID,
			&c.Title,
			&c.Description,
			&c.Priority,
			&c.CreatedAt,
		); err != nil {
			return nil, err
		}

		cards = append(cards, c)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return cards, nil
}

// CountCardsByColumn cuenta las tarjetas de una columna.
func (r *MySQLBoardRepository) CountCardsByColumn(columnID string) (int, error) {
	var count int

	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM cards WHERE column_id = ?",
		columnID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("error counting cards: %w", err)
	}

	return count, nil
}

// BoardMetrics contiene los indicadores del dashboard.
type BoardMetrics struct {
	AvgLeadTimeHours  float64        `json:"avg_lead_time_hours"`
	AvgCycleTimeHours float64        `json:"avg_cycle_time_hours"`
	CompletedCards    int            `json:"completed_cards"`
	CardsByColumn     map[string]int `json:"cards_by_column"`
}

// MoveCard mueve una tarjeta respetando el WIP de la columna destino.
func (r *MySQLBoardRepository) MoveCard(
	cardID string,
	targetColumnID string,
) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("error starting transaction: %w", err)
	}
	defer tx.Rollback()

	// Localizamos y bloqueamos la tarjeta.
	var sourceColumnID string

	err = tx.QueryRow(
		"SELECT column_id FROM cards WHERE id = ? FOR UPDATE",
		cardID,
	).Scan(&sourceColumnID)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrCardNotFound
	}
	if err != nil {
		return fmt.Errorf("error finding card: %w", err)
	}

	// Si permanece en la misma columna, no cambia el WIP.
	if sourceColumnID == targetColumnID {
		return tx.Commit()
	}

	// Consultamos y bloqueamos la columna destino.
	var wipLimit int

	err = tx.QueryRow(
		"SELECT wip_limit FROM columns WHERE id = ? FOR UPDATE",
		targetColumnID,
	).Scan(&wipLimit)

	if errors.Is(err, sql.ErrNoRows) {
		return board.ErrColumnNotFound
	}
	if err != nil {
		return fmt.Errorf("error checking target column: %w", err)
	}

	var currentCount int

	err = tx.QueryRow(
		"SELECT COUNT(*) FROM cards WHERE column_id = ?",
		targetColumnID,
	).Scan(&currentCount)

	if err != nil {
		return fmt.Errorf("error counting target cards: %w", err)
	}

	// Un límite igual a cero significa que no existe límite.
	if wipLimit > 0 && currentCount >= wipLimit {
		return board.ErrWipLimitExceeded
	}

	_, err = tx.Exec(
		"UPDATE cards SET column_id = ? WHERE id = ?",
		targetColumnID,
		cardID,
	)

	if err != nil {
		return fmt.Errorf("error moving card: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}

	return nil
}

// GetMetrics obtiene el número de tarjetas por columna.
func (r *MySQLBoardRepository) GetMetrics() (BoardMetrics, error) {
	metrics := BoardMetrics{
		CardsByColumn: make(map[string]int),
	}

	rows, err := r.db.Query(`
		SELECT
			c.id,
			COUNT(cards.id)
		FROM columns c
		LEFT JOIN cards
			ON cards.column_id = c.id
		GROUP BY c.id, c.position
		ORDER BY c.position
	`)
	if err != nil {
		return metrics, fmt.Errorf("error calculating column metrics: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var columnID string
		var count int

		if err := rows.Scan(&columnID, &count); err != nil {
			return metrics, err
		}

		metrics.CardsByColumn[columnID] = count
	}

	if err := rows.Err(); err != nil {
		return metrics, err
	}

	// Lead Time y Cycle Time se implementarán
	// cuando agreguemos sus campos mediante una migración.

	return metrics, nil
}
