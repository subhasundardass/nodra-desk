package httptransport

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/incurl/nodra-desk/platform/diagnostics"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func internalError(w http.ResponseWriter, err error) {
	writeInternalErrorWithOptions(w, err, false, slog.Default())
}

func (s *Server) internalError(w http.ResponseWriter, err error) {
	writeInternalErrorWithOptions(w, err, s.developerErrors, s.logger)
}

func writeInternalErrorWithOptions(w http.ResponseWriter, err error, developerErrors bool, logger *slog.Logger) {
	captured := diagnostics.Capture(err)
	if logger == nil {
		logger = slog.Default()
	}
	details := diagnostics.Describe(captured)
	logger.Error("request failed",
		"error", err,
		"source", details.File,
		"line", details.Line,
		"stack", diagnostics.Format(captured),
	)
	if developerErrors {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error": humanizeInternalError(err),
			"code": "INTERNAL_ERROR",
			"details": details,
		})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{
		"error": "internal server error",
		"code": "INTERNAL_ERROR",
	})
}
