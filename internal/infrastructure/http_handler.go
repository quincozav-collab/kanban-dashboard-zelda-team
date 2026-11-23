package infrastructure

import (
	"encoding/json"
	"errors"
	"kanban-dashboard/internal/domain/board"
	"net/http"
)

type BoardHandler struct {
	repo *MySQLBoardRepository
}

func NewBoardHandler(repo *MySQLBoardRepository) *BoardHandler {
	return &BoardHandler{repo: repo}
}

// writeJSONError devuelve un error en formato JSON.
func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// CreateBoardEndpoint crea un nuevo tablero.
func (h *BoardHandler) CreateBoardEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error al leer los datos", http.StatusBadRequest)
		return
	}

	if req.ID == "" || req.Title == "" {
		http.Error(w, "Se requieren id y title", http.StatusBadRequest)
		return
	}

	b := &board.Board{
		ID:    req.ID,
		Title: req.Title,
	}

	if err := h.repo.Save(b); err != nil {
		http.Error(w, "Error al guardar en la base de datos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"mensaje": "Tablero creado exitosamente",
	})
}

// CreateCardEndpoint crea una tarjeta respetando el límite WIP.
func (h *BoardHandler) CreateCardEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var cardData struct {
		ID          string `json:"id"`
		ColumnID    string `json:"column_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    string `json:"priority"`
	}

	if err := json.NewDecoder(r.Body).Decode(&cardData); err != nil {
		http.Error(w, "Entrada inválida", http.StatusBadRequest)
		return
	}

	if cardData.ID == "" || cardData.ColumnID == "" || cardData.Title == "" {
		http.Error(w, "Se requieren id, column_id y title", http.StatusBadRequest)
		return
	}

	err := h.repo.SaveCard(
		cardData.ID,
		cardData.ColumnID,
		cardData.Title,
		cardData.Description,
		cardData.Priority,
	)

	if errors.Is(err, board.ErrWipLimitExceeded) {
		writeJSONError(w, http.StatusConflict, "Límite WIP excedido en la columna")
		return
	}

	if errors.Is(err, board.ErrColumnNotFound) {
		writeJSONError(w, http.StatusNotFound, "La columna no existe")
		return
	}

	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Error al guardar la tarjeta")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "Tarjeta creada exitosamente",
	})
}

// GetBoardsEndpoint lista todos los tableros.
func (h *BoardHandler) GetBoardsEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	boards, err := h.repo.GetAllBoards()
	if err != nil {
		http.Error(w, "Error al obtener los tableros", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(boards)
}

// GetCardsEndpoint lista todas las tarjetas.
func (h *BoardHandler) GetCardsEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	cards, err := h.repo.GetAllCards()
	if err != nil {
		http.Error(w, "Error al obtener las tarjetas", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cards)
}

// MoveCardEndpoint mueve una tarjeta a otra columna.
func (h *BoardHandler) MoveCardEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch && r.Method != http.MethodPut {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var moveData struct {
		CardID         string `json:"id"`
		TargetColumnID string `json:"column_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&moveData); err != nil {
		http.Error(w, "Entrada inválida", http.StatusBadRequest)
		return
	}

	if moveData.CardID == "" || moveData.TargetColumnID == "" {
		http.Error(w, "Se requieren id y column_id", http.StatusBadRequest)
		return
	}

	err := h.repo.MoveCard(moveData.CardID, moveData.TargetColumnID)

	if errors.Is(err, board.ErrWipLimitExceeded) {
		writeJSONError(w, http.StatusConflict, "Límite WIP excedido en la columna destino")
		return
	}

	if errors.Is(err, board.ErrColumnNotFound) {
		writeJSONError(w, http.StatusNotFound, "La columna destino no existe")
		return
	}

	if errors.Is(err, ErrCardNotFound) {
		writeJSONError(w, http.StatusNotFound, "La tarjeta no existe")
		return
	}

	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Error al mover la tarjeta")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "Tarjeta movida exitosamente",
	})
}

// GetMetricsEndpoint obtiene las métricas del tablero.
func (h *BoardHandler) GetMetricsEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	metrics, err := h.repo.GetMetrics()
	if err != nil {
		http.Error(w, "Error al calcular las métricas", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(metrics)
}
