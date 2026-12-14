//go:build desktop

package main

import (
	"context"
	"log"
	"os"

	frontendassets "github.com/incurl/nodra-desk/frontend"
	"github.com/incurl/nodra-desk/internal/app"
	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/infrastructure/database/entjobs"
	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	platformmetadata "github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/transport/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load(os.Getenv("NODRA_DESK_CONFIG"))
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("database shutdown failed: %v", err)
		}
	}()

	runtimeService, err := app.NewRuntime(ctx, db)
	if err != nil {
		log.Fatalf("runtime initialization failed: %v", err)
	}
	metadataService, err := platformmetadata.NewService(ctx, platformmetadata.NewRepository(db.Client()))
	if err != nil {
		log.Fatalf("metadata initialization failed: %v", err)
	}
	authService := platformauth.NewService(platformauth.NewRepository(db.Client()))
	// Jobs is retained temporarily as a demo module.
	jobService := jobs.NewService(entjobs.New(db.Client()))

	desktopService := desktop.NewService(jobService, authService, runtimeService, metadataService)
	wailsApp := application.New(application.Options{
		Name: cfg.App.Name,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(frontendassets.Assets()),
		},
		Services: []application.Service{application.NewService(desktopService)},
	})
	wailsApp.Window.New()
	if err := wailsApp.Run(); err != nil {
		log.Printf("desktop application failed: %v", err)
	}
}
