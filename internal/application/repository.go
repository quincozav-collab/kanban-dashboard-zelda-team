package application

import (
	"kanban-dashboard/internal/domain/board"
	"kanban-dashboard/internal/domain/card"
)

type Metrics struct {
	AvgLeadTimeHours  float64        `json:"avg_lead_time_hours"`
	AvgCycleTimeHours float64        `json:"avg_cycle_time_hours"`
	CompletedCards    int            `json:"completed_cards"`
	CardsByColumn     map[string]int `json:"cards_by_column"`
}

type Repository interface {
	CreateBoard(b *board.Board) error
	ListBoards() ([]board.Board, error)
	CreateColumn(c *board.Column) error
	CreateCard(c *card.Card) error
	ListCards() ([]card.Card, error)
	MoveCard(cardID, targetColumnID string) error
	Metrics() (Metrics, error)
}
