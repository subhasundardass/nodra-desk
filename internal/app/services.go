package app

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/infrastructure/database/entjobs"
	dbmetadata "github.com/incurl/nodra-desk/internal/infrastructure/database/metadata"
	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformmetadata "github.com/incurl/nodra-desk/internal/platform/metadata"
	httptransport "github.com/incurl/nodra-desk/internal/transport/http"
)

func NewServices(
	ctx context.Context,
	db *database.Database,
	token string,
	logger *slog.Logger,
) (*http.Server, error) {
	jobService := jobs.NewService(entjobs.New(db.Client()))

	docTypeService, err := platformmetadata.NewService(
		ctx,
		dbmetadata.New(db.Client()),
	)
	if err != nil {
		return nil, err
	}

	return &http.Server{
		Handler: httptransport.New(
			jobService,
			docTypeService,
			token,
			logger,
		).Handler(),
	}, nil
}
