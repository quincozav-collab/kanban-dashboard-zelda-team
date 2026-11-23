package board

import "errors"

var ErrColumnNotFound = errors.New("column not found")

type Board struct {
	ID      string
	Title   string
	Columns []Column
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
