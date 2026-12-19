package httptransport

import (
	"log/slog"

	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	platformjob "github.com/incurl/nodra-desk/internal/platform/job"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

type Server struct {
	jobs           *jobs.Service
	metadata       *metadata.Service
	auth           *platformauth.Service
	runtime        *platformruntime.Runtime
	logger         *slog.Logger
	backgroundJobs *platformjob.Engine
}

func New(
	j *jobs.Service,
	m *metadata.Service,
	a *platformauth.Service,
	r *platformruntime.Runtime,
	logger *slog.Logger,
	background ...*platformjob.Engine,
) *Server {
	if logger == nil {
		logger = slog.Default()
	}

	var backgroundJobs *platformjob.Engine
	if len(background) > 0 {
		backgroundJobs = background[0]
	}
	return &Server{
		jobs:           j,
		metadata:       m,
		auth:           a,
		runtime:        r,
		logger:         logger,
		backgroundJobs: backgroundJobs,
	}
}
