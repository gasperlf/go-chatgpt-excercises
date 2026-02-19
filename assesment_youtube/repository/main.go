package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"example.com/lewisfr/repository/mailer"
	"example.com/lewisfr/repository/storage"
)

type application struct {
	userService *UserService
}

func main() {
	// Database connection
	db, err := sql.Open("sqlite3", "file:users.db?cache=shared&mode=rwc")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Mailer
	mailtrapMailer, err := mailer.NewMailtrapClient(
		os.Getenv("MAILTRAP_API_KEY"),
		os.Getenv("MAILTRAP_FROM_EMAIL"),
	)
	if err != nil {
		log.Fatal("Failed to initialize mailer:", err)
	}

	// Storage
	storage := storage.NewSqlStorage(db)

	// Create service
	userSvc := NewUserService(storage, mailtrapMailer)

	app := &application{userService: userSvc}

	http.HandleFunc("/users", app.createUserHandler)

	log.Println("Server is running on http://localhost:8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}

}

func (app *application) createUserHandler(w http.ResponseWriter, r *http.Request) {

	var req CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if err := app.userService.Create(&req); err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)

}
