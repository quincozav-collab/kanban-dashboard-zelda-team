package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"kanban-dashboard/internal/application"
	"kanban-dashboard/internal/infrastructure"
	"kanban-dashboard/migrations"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("La variable DB_DSN es obligatoria")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Error al conectar con la base de datos: %v", err)
	}
	defer db.Close()

	if err := waitForDB(db); err != nil {
		log.Fatalf("No se pudo conectar a MySQL en Docker: %v", err)
	}

	fmt.Println("¡Conexión exitosa a MySQL 8 en Docker!")

	if err := infrastructure.RunMigrations(db, migrations.Files); err != nil {
		log.Fatalf("No se pudieron aplicar las migraciones: %v", err)
	}

	// Inyectamos el repositorio y los casos de uso en los handlers HTTP.
	repo := infrastructure.NewMySQLBoardRepository(db)
	service := application.NewBoardService(repo)
	handler := infrastructure.NewBoardHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("API Kanban funcionando al 100% "))
	})
	mux.HandleFunc("GET /boards", handler.GetBoardsEndpoint)
	mux.HandleFunc("POST /boards", handler.CreateBoardEndpoint)
	mux.HandleFunc("GET /boards/{id}", handler.GetBoardEndpoint)
	mux.HandleFunc("PUT /boards/{id}", handler.UpdateBoardEndpoint)
	mux.HandleFunc("DELETE /boards/{id}", handler.DeleteBoardEndpoint)
	mux.HandleFunc("POST /boards/{id}/columns", handler.CreateColumnEndpoint)
	mux.HandleFunc("POST /columns", handler.CreateColumnEndpoint)
	mux.HandleFunc("PUT /columns/{id}", handler.UpdateColumnEndpoint)
	mux.HandleFunc("DELETE /columns/{id}", handler.DeleteColumnEndpoint)
	mux.HandleFunc("POST /columns/{id}/cards", handler.CreateCardEndpoint)
	mux.HandleFunc("GET /cards", handler.GetCardsEndpoint)
	mux.HandleFunc("POST /cards", handler.CreateCardEndpoint)
	mux.HandleFunc("PUT /cards/{id}", handler.UpdateCardEndpoint)
	mux.HandleFunc("DELETE /cards/{id}", handler.DeleteCardEndpoint)
	mux.HandleFunc("PATCH /cards/move", handler.MoveCardEndpoint)
	mux.HandleFunc("PUT /cards/move", handler.MoveCardEndpoint)
	mux.HandleFunc("POST /cards/{id}/move", handler.MoveCardEndpoint)
	mux.HandleFunc("GET /metrics", handler.GetMetricsEndpoint)
	mux.HandleFunc("GET /boards/{id}/metrics", handler.GetMetricsEndpoint)
	mux.Handle("/", http.FileServer(http.Dir("./frontend")))
	fmt.Println("Servidor corriendo en el puerto 8080...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func waitForDB(db *sql.DB) error {
	var err error
	for attempt := 0; attempt < 30; attempt++ {
		if err = db.Ping(); err == nil {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return err
}
