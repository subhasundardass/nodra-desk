package httptransport

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func internalError(w http.ResponseWriter, err error) {
	slog.Error("request failed", "error", err)

	writeJSON(w, http.StatusInternalServerError, map[string]string{
		"error": "internal server error",
	})
}
