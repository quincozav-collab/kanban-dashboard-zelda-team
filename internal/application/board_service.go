package application

import (
	"kanban-dashboard/internal/domain/board"
	"kanban-dashboard/internal/domain/card"
)

type BoardService struct {
	repo Repository
}

func NewBoardService(repo Repository) *BoardService {
	return &BoardService{repo: repo}
}

func (s *BoardService) CreateBoard(id, title string) error {
	return s.repo.CreateBoard(&board.Board{ID: id, Title: title})
}

func (s *BoardService) ListBoards() ([]board.Board, error) {
	return s.repo.ListBoards()
}

func (s *BoardService) CreateColumn(id, boardID, title string, wipLimit, position int) error {
	return s.repo.CreateColumn(&board.Column{
		ID:       id,
		BoardID:  boardID,
		Title:    title,
		WipLimit: wipLimit,
		Position: position,
	})
}

func (s *BoardService) CreateCard(id, columnID, title, description, priority string) error {
	return s.repo.CreateCard(card.New(id, columnID, title, description, priority))
}

func (s *BoardService) ListCards() ([]card.Card, error) {
	return s.repo.ListCards()
}

func (s *BoardService) MoveCard(cardID, targetColumnID string) error {
	return s.repo.MoveCard(cardID, targetColumnID)
}

func (s *BoardService) Metrics() (Metrics, error) {
	return s.repo.Metrics()
}
