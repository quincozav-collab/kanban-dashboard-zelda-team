package board

import "kanban-dashboard/internal/domain/card"

// Column representa una etapa del flujo de trabajo.
type Column struct {
	ID           string      `json:"id"`
	BoardID      string      `json:"board_id"`
	Title        string      `json:"title"`
	WipLimit     int         `json:"wip_limit"`
	Position     int         `json:"position"`
	CurrentCards int         `json:"current_cards"`
	Cards        []card.Card `json:"cards"`
}

// CanAddCard comprueba si todavía se pueden agregar tarjetas.
func (c *Column) CanAddCard() bool {
	if c.WipLimit <= 0 {
		return true
	}
	return c.CurrentCards < c.WipLimit
}

type Metrics struct {
	AvgLeadTimeHours  float64        `json:"avg_lead_time_hours"`
	AvgCycleTimeHours float64        `json:"avg_cycle_time_hours"`
	CompletedCards    int            `json:"completed_cards"`
	CardsByColumn     map[string]int `json:"cards_by_column"`
	WIPByColumn       map[string]WIP `json:"wip_by_column"`
}

type WIP struct {
	Current int `json:"current"`
	Limit   int `json:"limit"`
}
