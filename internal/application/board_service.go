package application

import (
	"kanban-dashboard/internal/domain/board"
	"kanban-dashboard/internal/domain/card"
)

type BoardService struct {
	repo board.Repository
}

func NewBoardService(repo board.Repository) *BoardService {
	return &BoardService{repo: repo}
}

func (s *BoardService) CreateBoard(b *board.Board) error {
	return s.repo.CreateBoard(b)
}

func (s *BoardService) ListBoards() ([]board.Board, error) {
	return s.repo.ListBoards()
}

func (s *BoardService) GetBoard(id string) (*board.Board, error) {
	return s.repo.GetBoard(id)
}

func (s *BoardService) UpdateBoard(b *board.Board) error {
	return s.repo.UpdateBoard(b)
}

func (s *BoardService) DeleteBoard(id string) error {
	return s.repo.DeleteBoard(id)
}

func (s *BoardService) CreateColumn(c *board.Column) error {
	return s.repo.CreateColumn(c)
}

func (s *BoardService) UpdateColumn(c *board.Column) error {
	return s.repo.UpdateColumn(c)
}

func (s *BoardService) DeleteColumn(id string) error {
	return s.repo.DeleteColumn(id)
}

func (s *BoardService) CreateCard(c *card.Card) error {
	return s.repo.CreateCard(c)
}

func (s *BoardService) ListCards(boardID string) ([]card.Card, error) {
	return s.repo.ListCards(boardID)
}

func (s *BoardService) UpdateCard(c *card.Card) error {
	return s.repo.UpdateCard(c)
}

func (s *BoardService) DeleteCard(id string) error {
	return s.repo.DeleteCard(id)
}

func (s *BoardService) MoveCard(cardID, targetColumnID string) error {
	return s.repo.MoveCard(cardID, targetColumnID)
}

func (s *BoardService) Metrics(boardID string) (board.Metrics, error) {
	return s.repo.Metrics(boardID)
}
