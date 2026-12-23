package infrastructure

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"kanban-dashboard/internal/domain/board"
	"kanban-dashboard/internal/domain/card"
	"kanban-dashboard/migrations"

	_ "github.com/go-sql-driver/mysql"
)

func TestMySQLBoardRepositoryMVPFlow(t *testing.T) {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("set TEST_DB_DSN to run the MySQL integration test")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("closing test database: %v", err)
		}
	})
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	if err := RunMigrations(db, migrations.Files); err != nil {
		t.Fatal(err)
	}

	repo := NewMySQLBoardRepository(db)
	boardID := testID()
	b := &board.Board{ID: boardID, Title: "Repository test", Description: "temporary"}
	if err := repo.CreateBoard(b); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := repo.DeleteBoard(boardID); err != nil && !errors.Is(err, board.ErrBoardNotFound) {
			t.Errorf("cleaning test board: %v", err)
		}
	})

	sourceID, activeID, doneID := testID(), testID(), testID()
	for _, column := range []*board.Column{
		{ID: sourceID, BoardID: boardID, Title: "Backlog", Position: 1},
		{ID: activeID, BoardID: boardID, Title: "En progreso", WipLimit: 1, Position: 2},
		{ID: doneID, BoardID: boardID, Title: "Hecho", Position: 3},
	} {
		if err := repo.CreateColumn(column); err != nil {
			t.Fatal(err)
		}
	}

	updatedBoard := &board.Board{ID: boardID, Title: "Updated test board", Description: "updated"}
	if err := repo.UpdateBoard(updatedBoard); err != nil {
		t.Fatal(err)
	}

	cardIDs := []string{testID(), testID()}
	for _, id := range cardIDs {
		if err := repo.CreateCard(&card.Card{ID: id, ColumnID: sourceID, Title: "Concurrent task"}); err != nil {
			t.Fatal(err)
		}
	}

	type moveResult struct {
		cardID string
		err    error
	}
	var wg sync.WaitGroup
	results := make(chan moveResult, len(cardIDs))
	for _, id := range cardIDs {
		wg.Add(1)
		go func(cardID string) {
			defer wg.Done()
			results <- moveResult{cardID: cardID, err: repo.MoveCard(cardID, activeID)}
		}(id)
	}
	wg.Wait()
	close(results)

	var movedCardID, rejectedCardID string
	accepted, rejected := 0, 0
	for result := range results {
		if result.err == nil {
			accepted++
			movedCardID = result.cardID
			continue
		}
		if errors.Is(result.err, board.ErrWipLimitExceeded) {
			rejected++
			rejectedCardID = result.cardID
			continue
		}
		t.Fatalf("unexpected concurrent move error: %v", result.err)
	}
	if accepted != 1 || rejected != 1 {
		t.Fatalf("concurrent moves accepted=%d rejected=%d; want 1 each", accepted, rejected)
	}

	if err := repo.MoveCard(movedCardID, doneID); err != nil {
		t.Fatal(err)
	}

	b, err = repo.GetBoard(boardID)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Columns) != 3 || len(b.Columns[2].Cards) != 1 {
		t.Fatalf("GetBoard() returned %d columns and %d cards in done; want 3 and 1", len(b.Columns), len(b.Columns[2].Cards))
	}

	metrics, err := repo.Metrics(boardID)
	if err != nil {
		t.Fatal(err)
	}
	if metrics.CardsByColumn[doneID] != 1 || metrics.WIPByColumn[activeID].Current != 0 {
		t.Fatalf("unexpected per-board metrics: %+v", metrics)
	}
	if metrics.CompletedCards != 1 {
		t.Fatalf("completed cards = %d; want 1", metrics.CompletedCards)
	}

	dueDate := time.Now().UTC().Add(24 * time.Hour)
	updatedCard := &card.Card{
		ID:          movedCardID,
		Title:       "Updated task",
		Description: "edited",
		Priority:    "High",
		DueDate:     &dueDate,
		Position:    4,
	}
	if err := repo.UpdateCard(updatedCard); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteCard(rejectedCardID); err != nil {
		t.Fatal(err)
	}

	if err := repo.DeleteColumn(doneID); !errors.Is(err, board.ErrColumnNotEmpty) {
		t.Fatalf("deleting a non-empty column returned %v; want ErrColumnNotEmpty", err)
	}
}

var testIDCounter atomic.Uint64

func testID() string {
	return fmt.Sprintf("test-%d-%d", time.Now().UTC().UnixNano(), testIDCounter.Add(1))
}
