//go:build desktop

package main

import (
	"context"
	"log"
	"os"

	frontendassets "github.com/incurl/nodra-desk/frontend"
	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/infrastructure/database/entjobs"
	"github.com/incurl/nodra-desk/internal/modules/jobs"
	"github.com/incurl/nodra-desk/internal/transport/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func main() {
	cfg, err := config.Load(os.Getenv("NODRA_DESK_CONFIG"))
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}
	jobService := jobs.NewService(entjobs.New(db.Client()))
	app := application.New(application.Options{Name: cfg.App.Name, Assets: application.AssetOptions{Handler: application.AssetFileServerFS(frontendassets.Assets())}, Services: []application.Service{application.NewService(desktop.NewService(jobService))}})
	app.Window.New()
	if err := app.Run(); err != nil {
		log.Printf("desktop application failed: %v", err)
	}
	if err := db.Close(); err != nil {
		log.Printf("database shutdown failed: %v", err)
	}
}
