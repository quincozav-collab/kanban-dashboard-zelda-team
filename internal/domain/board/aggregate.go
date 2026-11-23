package board

import "errors"

// Error cuando una columna alcanza su límite WIP.
var ErrWipLimitExceeded = errors.New("WIP limit exceeded for this column")

// Column representa una columna del tablero Kanban.
type Column struct {
	ID           string
	Title        string
	WipLimit     int
	CurrentCards int
}

// CanAddCard comprueba si todavía se pueden agregar tarjetas.
func (c *Column) CanAddCard() bool {
	if c.WipLimit <= 0 {
		return true
	}

	return c.CurrentCards < c.WipLimit
}
