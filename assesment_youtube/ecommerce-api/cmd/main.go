package main

import (
	"log/slog"
	"os"
)

func main() {

	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: "postgres://postgres:password@localhost:5432/ecom?sslmode=disable",
		},
	}

	api := application{
		config: cfg,
	}

	// Database

	// logger and set it as default
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	h := api.mount()

	err := api.run(h)

	if err != nil {
		slog.Error("Error starting server", "error", err)
		os.Exit(1)
	}
}
