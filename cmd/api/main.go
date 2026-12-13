package main

import (
	"database/sql"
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
		dsn = "kanban_user:kanban_password@tcp(127.0.0.1:3306)/kanban_db?parseTime=true"
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Error al abrir la conexión con MySQL: %v", err)
	}
	defer db.Close()

	if err := waitForDB(db); err != nil {
		log.Fatalf("No se pudo conectar a MySQL: %v", err)
	}

	if err := infrastructure.RunMigrations(db, migrations.Files); err != nil {
		log.Fatalf("Error al aplicar migraciones: %v", err)
	}

	repo := infrastructure.NewMySQLBoardRepository(db)
	service := application.NewBoardService(repo)
	handler := infrastructure.NewBoardHandler(service)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("API Kanban funcionando"))
	})

	mux.HandleFunc("/boards", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handler.CreateBoard(w, r)
		case http.MethodGet:
			handler.ListBoards(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/columns", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handler.CreateColumn(w, r)
			return
		}
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	})

	mux.HandleFunc("/cards", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handler.CreateCard(w, r)
		case http.MethodGet:
			handler.ListCards(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/cards/move", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch || r.Method == http.MethodPut {
			handler.MoveCard(w, r)
			return
		}
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	})

	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handler.Metrics(w, r)
			return
		}
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	})

	mux.Handle("/", http.FileServer(http.Dir("./frontend")))

	log.Println("Servidor corriendo en el puerto 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func waitForDB(db *sql.DB) error {
	var err error
	for i := 0; i < 30; i++ {
		if err = db.Ping(); err == nil {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return err
}
