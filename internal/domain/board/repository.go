package board

import "kanban-dashboard/internal/domain/card"

type Repository interface {
	CreateBoard(*Board) error
	ListBoards() ([]Board, error)
	GetBoard(id string) (*Board, error)
	UpdateBoard(*Board) error
	DeleteBoard(id string) error

	CreateColumn(*Column) error
	UpdateColumn(*Column) error
	DeleteColumn(id string) error

	CreateCard(*card.Card) error
	ListCards(boardID string) ([]card.Card, error)
	UpdateCard(*card.Card) error
	DeleteCard(id string) error
	MoveCard(cardID, targetColumnID string) error

	Metrics(boardID string) (Metrics, error)
}
