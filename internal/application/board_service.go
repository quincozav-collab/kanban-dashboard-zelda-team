package application

import (
	"kanban-dashboard/internal/domain/board"
)

type BoardService struct {
	// Aquí inyectaremos después los repositorios de base de datos.
}

func NewBoardService() *BoardService {
	return &BoardService{}
}

// MoveCardUseCase ejecuta la regla de negocio para mover una tarjeta.
func (s *BoardService) MoveCardUseCase(
	b *board.Board,
	sourceColumnID string,
	targetColumnID string,
) error {
	return b.MoveCard(sourceColumnID, targetColumnID)
}
