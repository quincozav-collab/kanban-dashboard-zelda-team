package infrastructure

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"kanban-dashboard/internal/application"
	"kanban-dashboard/internal/domain/board"
	"kanban-dashboard/internal/domain/card"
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
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("writing JSON response: %v", err)
	}
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (h *BoardHandler) mapError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, board.ErrBoardNotFound):
		writeJSONError(w, http.StatusNotFound, "Tablero no encontrado")
	case errors.Is(err, board.ErrColumnNotFound):
		writeJSONError(w, http.StatusNotFound, "Columna no encontrada")
	case errors.Is(err, board.ErrCardNotFound):
		writeJSONError(w, http.StatusNotFound, "Tarjeta no encontrada")
	case errors.Is(err, board.ErrWipLimitExceeded):
		writeJSONError(w, http.StatusConflict, "La operación excede el límite WIP")
	case errors.Is(err, board.ErrColumnNotEmpty):
		writeJSONError(w, http.StatusConflict, "No se puede eliminar una columna que contiene tarjetas")
	case errors.Is(err, board.ErrDifferentBoard):
		writeJSONError(w, http.StatusBadRequest, "La tarjeta y la columna deben pertenecer al mismo tablero")
	default:
		writeJSONError(w, http.StatusInternalServerError, "Error interno del servidor")
	}
}

type boardRequest struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (req boardRequest) title() string {
	if strings.TrimSpace(req.Title) != "" {
		return strings.TrimSpace(req.Title)
	}
	return strings.TrimSpace(req.Name)
}

func (h *BoardHandler) CreateBoardEndpoint(w http.ResponseWriter, r *http.Request) {
	var req boardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Entrada inválida")
		return
	}
	title := req.title()
	if strings.TrimSpace(req.ID) == "" || title == "" {
		writeJSONError(w, http.StatusBadRequest, "Se requieren id y title")
		return
	}

	b := &board.Board{
		ID:          strings.TrimSpace(req.ID),
		Title:       title,
		Description: req.Description,
	}
	if err := h.service.CreateBoard(b); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *BoardHandler) GetBoardsEndpoint(w http.ResponseWriter, r *http.Request) {
	boards, err := h.service.ListBoards()
	if err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, boards)
}

func (h *BoardHandler) GetBoardEndpoint(w http.ResponseWriter, r *http.Request) {
	b, err := h.service.GetBoard(r.PathValue("id"))
	if err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *BoardHandler) UpdateBoardEndpoint(w http.ResponseWriter, r *http.Request) {
	var req boardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Entrada inválida")
		return
	}
	title := req.title()
	if title == "" {
		writeJSONError(w, http.StatusBadRequest, "Se requiere title")
		return
	}

	b := &board.Board{
		ID:          r.PathValue("id"),
		Title:       title,
		Description: req.Description,
	}
	if err := h.service.UpdateBoard(b); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *BoardHandler) DeleteBoardEndpoint(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteBoard(r.PathValue("id")); err != nil {
		h.mapError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type columnRequest struct {
	ID       string `json:"id"`
	BoardID  string `json:"board_id"`
	Title    string `json:"title"`
	Name     string `json:"name"`
	WipLimit int    `json:"wip_limit"`
	Position int    `json:"position"`
}

func (req columnRequest) title() string {
	if strings.TrimSpace(req.Title) != "" {
		return strings.TrimSpace(req.Title)
	}
	return strings.TrimSpace(req.Name)
}

func (h *BoardHandler) CreateColumnEndpoint(w http.ResponseWriter, r *http.Request) {
	var req columnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Entrada inválida")
		return
	}
	if req.ID == "" {
		writeJSONError(w, http.StatusBadRequest, "Se requiere id")
		return
	}

	boardID := r.PathValue("id")
	if boardID == "" {
		boardID = strings.TrimSpace(req.BoardID)
	}
	title := req.title()
	if boardID == "" || title == "" || req.WipLimit < 0 || req.Position < 0 {
		writeJSONError(w, http.StatusBadRequest, "Se requieren board_id y title; WIP y position deben ser cero o mayores")
		return
	}

	c := &board.Column{
		ID:       strings.TrimSpace(req.ID),
		BoardID:  boardID,
		Title:    title,
		WipLimit: req.WipLimit,
		Position: req.Position,
	}
	if err := h.service.CreateColumn(c); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (h *BoardHandler) UpdateColumnEndpoint(w http.ResponseWriter, r *http.Request) {
	var req columnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Entrada inválida")
		return
	}
	title := req.title()
	if title == "" || req.WipLimit < 0 || req.Position < 0 {
		writeJSONError(w, http.StatusBadRequest, "Se requiere title; WIP y position deben ser cero o mayores")
		return
	}

	c := &board.Column{
		ID:       r.PathValue("id"),
		Title:    title,
		WipLimit: req.WipLimit,
		Position: req.Position,
	}
	if err := h.service.UpdateColumn(c); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *BoardHandler) DeleteColumnEndpoint(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteColumn(r.PathValue("id")); err != nil {
		h.mapError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type cardRequest struct {
	ID          string `json:"id"`
	ColumnID    string `json:"column_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	DueDate     string `json:"due_date"`
	Position    int    `json:"position"`
}

func (req cardRequest) toCard(id, columnID string) (*card.Card, error) {
	dueDate, err := parseDueDate(req.DueDate)
	if err != nil {
		return nil, err
	}
	return &card.Card{
		ID:          id,
		ColumnID:    columnID,
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Priority:    req.Priority,
		DueDate:     dueDate,
		Position:    req.Position,
	}, nil
}

func parseDueDate(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		return &parsed, nil
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil, fmt.Errorf("due_date must use YYYY-MM-DD or RFC3339 format")
	}
	return &parsed, nil
}

func (h *BoardHandler) CreateCardEndpoint(w http.ResponseWriter, r *http.Request) {
	var req cardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Entrada inválida")
		return
	}
	columnID := r.PathValue("id")
	if columnID == "" {
		columnID = strings.TrimSpace(req.ColumnID)
	}
	if strings.TrimSpace(req.ID) == "" || columnID == "" || strings.TrimSpace(req.Title) == "" {
		writeJSONError(w, http.StatusBadRequest, "Se requieren id, column_id y title")
		return
	}
	c, err := req.toCard(strings.TrimSpace(req.ID), columnID)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.CreateCard(c); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (h *BoardHandler) GetCardsEndpoint(w http.ResponseWriter, r *http.Request) {
	cards, err := h.service.ListCards("")
	if err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

func (h *BoardHandler) UpdateCardEndpoint(w http.ResponseWriter, r *http.Request) {
	var req cardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Entrada inválida")
		return
	}
	if strings.TrimSpace(req.Title) == "" || req.Position < 0 {
		writeJSONError(w, http.StatusBadRequest, "Se requiere title y position no negativa")
		return
	}
	c, err := req.toCard(r.PathValue("id"), req.ColumnID)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateCard(c); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *BoardHandler) DeleteCardEndpoint(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteCard(r.PathValue("id")); err != nil {
		h.mapError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *BoardHandler) MoveCardEndpoint(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID       string `json:"id"`
		ColumnID string `json:"column_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Entrada inválida")
		return
	}
	cardID := r.PathValue("id")
	if cardID == "" {
		cardID = req.ID
	}
	if cardID == "" || req.ColumnID == "" {
		writeJSONError(w, http.StatusBadRequest, "Se requieren id y column_id")
		return
	}
	if err := h.service.MoveCard(cardID, req.ColumnID); err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Tarjeta movida exitosamente"})
}

func (h *BoardHandler) GetMetricsEndpoint(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.service.Metrics(r.PathValue("id"))
	if err != nil {
		h.mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, metrics)
}
