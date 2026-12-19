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
	"github.com/incurl/nodra-desk/internal/transport/desktop"
	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load(os.Getenv("NODRA_DESK_CONFIG"))
	if err != nil { log.Fatal(err) }
	db, err := database.Open(ctx, cfg)
	if err != nil { log.Fatal(err) }
	defer func() { if err := db.Close(); err != nil { log.Printf("database shutdown failed: %v", err) } }()
	runtimeService, err := app.NewRuntime(ctx, db)
	if err != nil { log.Fatalf("runtime initialization failed: %v", err) }
	authService := platformauth.NewService(platformauth.NewRepository(db.Client()))
	applicationJobs := jobs.NewService(entjobs.New(db.Client()))
	desktopService := desktop.NewService(app.NewJobService(applicationJobs), authService, runtimeService, runtimeService.MetadataService())
	wailsApp := application.New(application.Options{
		Name: cfg.App.Name,
		Assets: application.AssetOptions{Handler: frontendassets.Handler()},
		Services: []application.Service{application.NewService(desktopService)},
	})
	wailsApp.Window.New()
	if err := wailsApp.Run(); err != nil { log.Printf("desktop application failed: %v", err) }
	if err := runtimeService.Shutdown(context.Background()); err != nil { log.Printf("application shutdown failed: %v", err) }
}
