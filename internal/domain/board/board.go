package board

import (
	"errors"
	"time"
)

var (
	ErrBoardNotFound    = errors.New("board not found")
	ErrColumnNotFound   = errors.New("column not found")
	ErrColumnNotEmpty   = errors.New("column contains cards")
	ErrCardNotFound     = errors.New("card not found")
	ErrWipLimitExceeded = errors.New("WIP limit exceeded for this column")
	ErrDifferentBoard   = errors.New("card and column belong to different boards")
)

type Board struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	Columns     []Column  `json:"columns"`
}

// MoveCard valida y actualiza los contadores de las columnas
// cuando una tarjeta se mueve dentro del tablero.
func (b *Board) MoveCard(sourceColumnID, targetColumnID string) error {

	var sourceColumn *Column
	var targetColumn *Column

	for i := range b.Columns {
		if b.Columns[i].ID == sourceColumnID {
			sourceColumn = &b.Columns[i]
		}

		if b.Columns[i].ID == targetColumnID {
			targetColumn = &b.Columns[i]
		}
	}

	if sourceColumn == nil || targetColumn == nil {
		return ErrColumnNotFound
	}

	// Si la tarjeta permanece en la misma columna, no cambia el WIP.
	if sourceColumnID == targetColumnID {
		return nil
	}

	// Validamos el límite WIP de la columna destino.
	if !targetColumn.CanAddCard() {
		return ErrWipLimitExceeded
	}

	// Actualizamos los contadores.
	if sourceColumn.CurrentCards > 0 {
		sourceColumn.CurrentCards--
	}

	targetColumn.CurrentCards++

	return nil
}
