package infrastructure

import (
	"encoding/json"
	"errors"
	"net/http"

	"kanban-dashboard/internal/application"
	"kanban-dashboard/internal/domain/board"
)

type BoardHandler struct {
	service *application.BoardService
}

func NewBoardHandler(service *application.BoardService) *BoardHandler {
	return &BoardHandler{service: service}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *BoardHandler) mapError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, board.ErrWipLimitExceeded):
		writeError(w, http.StatusConflict, "Límite WIP excedido: la columna destino ya alcanzó su máximo de tarjetas")
	case errors.Is(err, board.ErrColumnNotFound):
		writeError(w, http.StatusNotFound, "Columna no encontrada")
	case errors.Is(err, board.ErrCardNotFound):
		writeError(w, http.StatusNotFound, "Tarjeta no encontrada")
	default:
		writeError(w, http.StatusInternalServerError, "Error interno del servidor")
	}
}

func (h *BoardHandler) CreateBoard(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || req.Title == "" {
		writeError(w, http.StatusBadRequest, "Se requieren id y title")
		return
	}
	if err := h.service.CreateBoard(req.ID, req.Title); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "Tablero creado exitosamente"})
}

func (h *BoardHandler) ListBoards(w http.ResponseWriter, r *http.Request) {
	boards, err := h.service.ListBoards()
	if err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, boards)
}

func (h *BoardHandler) CreateColumn(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID       string `json:"id"`
		BoardID  string `json:"board_id"`
		Name     string `json:"name"`
		WipLimit int    `json:"wip_limit"`
		Position int    `json:"position"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || req.BoardID == "" || req.Name == "" {
		writeError(w, http.StatusBadRequest, "Se requieren id, board_id y name")
		return
	}
	if err := h.service.CreateColumn(req.ID, req.BoardID, req.Name, req.WipLimit, req.Position); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "Columna creada exitosamente"})
}

func (h *BoardHandler) CreateCard(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          string `json:"id"`
		ColumnID    string `json:"column_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    string `json:"priority"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || req.ColumnID == "" || req.Title == "" {
		writeError(w, http.StatusBadRequest, "Se requieren id, column_id y title")
		return
	}
	if err := h.service.CreateCard(req.ID, req.ColumnID, req.Title, req.Description, req.Priority); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "Tarjeta creada exitosamente"})
}

func (h *BoardHandler) ListCards(w http.ResponseWriter, r *http.Request) {
	cards, err := h.service.ListCards()
	if err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

func (h *BoardHandler) MoveCard(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CardID         string `json:"id"`
		TargetColumnID string `json:"column_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.CardID == "" || req.TargetColumnID == "" {
		writeError(w, http.StatusBadRequest, "Se requieren id y column_id")
		return
	}
	if err := h.service.MoveCard(req.CardID, req.TargetColumnID); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Tarjeta movida exitosamente"})
}

func (h *BoardHandler) Metrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.service.Metrics()
	if err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, metrics)
}
