package board

import "errors"

var (
	ErrWipLimitExceeded = errors.New("WIP limit exceeded for this column")
	ErrColumnNotFound   = errors.New("column not found")
	ErrCardNotFound     = errors.New("card not found")
)

type Column struct {
	ID       string `json:"id"`
	BoardID  string `json:"board_id"`
	Title    string `json:"name"`
	WipLimit int    `json:"wip_limit"`
	Position int    `json:"position"`
}

func (c Column) CanAddCard(currentCards int) bool {
	if c.WipLimit <= 0 {
		return true
	}
	return currentCards < c.WipLimit
}

type Board struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Columns []Column `json:"columns"`
}
