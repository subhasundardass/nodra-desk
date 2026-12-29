package httptransport

import (
	"log/slog"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	platformjob "github.com/incurl/nodra-desk/platform/job"
	"github.com/incurl/nodra-desk/platform/metadata"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

type Server struct {
	metadata       *metadata.Service
	catalog        *metadata.Catalog
	auth           *platformauth.Service
	runtime        *platformruntime.Runtime
	logger         *slog.Logger
	backgroundJobs *platformjob.Engine
	loginLimiter   *loginRateLimiter
	developerErrors bool
}

func New(
	m *metadata.Service,
	a *platformauth.Service,
	r *platformruntime.Runtime,
	logger *slog.Logger,
	background ...*platformjob.Engine,
) *Server {
	return NewWithOptions(m, a, r, logger, false, background...)
}

// NewWithOptions creates the HTTP adapter with optional developer diagnostics.
func NewWithOptions(
	m *metadata.Service,
	a *platformauth.Service,
	r *platformruntime.Runtime,
	logger *slog.Logger,
	developerErrors bool,
	background ...*platformjob.Engine,
) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	s := &Server{
		metadata:        m,
		catalog:         metadata.NewCatalog(""),
		auth:            a,
		runtime:         r,
		logger:          logger,
		loginLimiter:    newLoginRateLimiter(),
		developerErrors: developerErrors,
	}
	if len(background) > 0 {
		s.backgroundJobs = background[0]
	}
	return s
}
