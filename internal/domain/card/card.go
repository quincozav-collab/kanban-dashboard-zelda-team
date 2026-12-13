package card

import "time"

type Card struct {
	ID          string     `json:"id"`
	ColumnID    string     `json:"column_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Priority    string     `json:"priority"`
	CreatedAt   time.Time  `json:"created_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func New(id, columnID, title, description, priority string) *Card {
	return &Card{
		ID:          id,
		ColumnID:    columnID,
		Title:       title,
		Description: description,
		Priority:    priority,
	}
}
