package application

import (
	"errors"
	"testing"

	"kanban-dashboard/internal/domain/board"
	"kanban-dashboard/internal/domain/card"
)

type fakeRepo struct {
	createdCards []*card.Card
	moved        [][2]string
	createErr    error
	moveErr      error
}

func (f *fakeRepo) CreateBoard(b *board.Board) error   { return nil }
func (f *fakeRepo) ListBoards() ([]board.Board, error) { return nil, nil }
func (f *fakeRepo) CreateColumn(c *board.Column) error { return nil }
func (f *fakeRepo) ListCards() ([]card.Card, error)    { return nil, nil }
func (f *fakeRepo) Metrics() (Metrics, error)          { return Metrics{}, nil }

func (f *fakeRepo) CreateCard(c *card.Card) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.createdCards = append(f.createdCards, c)
	return nil
}

func (f *fakeRepo) MoveCard(cardID, targetColumnID string) error {
	if f.moveErr != nil {
		return f.moveErr
	}
	f.moved = append(f.moved, [2]string{cardID, targetColumnID})
	return nil
}

func TestCreateCardDelegates(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewBoardService(repo)

	if err := svc.CreateCard("card-1", "col-1", "Tarea", "desc", "Alta"); err != nil {
		t.Fatalf("no se esperaba error, se obtuvo: %v", err)
	}
	if len(repo.createdCards) != 1 || repo.createdCards[0].ColumnID != "col-1" {
		t.Errorf("la tarjeta no se delegó correctamente: %+v", repo.createdCards)
	}
}

func TestCreateCardPropagatesWipError(t *testing.T) {
	repo := &fakeRepo{createErr: board.ErrWipLimitExceeded}
	svc := NewBoardService(repo)

	err := svc.CreateCard("card-1", "col-1", "Tarea", "", "Media")
	if !errors.Is(err, board.ErrWipLimitExceeded) {
		t.Fatalf("se esperaba ErrWipLimitExceeded, se obtuvo: %v", err)
	}
}

func TestMoveCardPropagatesWipError(t *testing.T) {
	repo := &fakeRepo{moveErr: board.ErrWipLimitExceeded}
	svc := NewBoardService(repo)

	if err := svc.MoveCard("card-1", "col-2"); !errors.Is(err, board.ErrWipLimitExceeded) {
		t.Fatalf("se esperaba ErrWipLimitExceeded, se obtuvo: %v", err)
	}
}
