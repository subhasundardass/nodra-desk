package httptransport

import (
	"log/slog"

	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

type Server struct {
	jobs     *jobs.Service
	metadata *metadata.Service
	auth     *platformauth.Service
	runtime  *platformruntime.Runtime
	logger   *slog.Logger
}

func New(
	j *jobs.Service,
	m *metadata.Service,
	a *platformauth.Service,
	r *platformruntime.Runtime,
	logger *slog.Logger,
) *Server {
	if logger == nil {
		logger = slog.Default()
	}

	return &Server{
		jobs:     j,
		metadata: m,
		auth:     a,
		runtime:  r,
		logger:   logger,
	}
}
