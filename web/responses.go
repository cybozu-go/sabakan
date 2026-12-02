package web

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/cybozu-go/log"
)

func renderJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		log.Error("failed to output JSON", map[string]any{
			log.FnError: err.Error(),
		})
	}
}

func renderError(ctx context.Context, w http.ResponseWriter, e APIError) {
	fields := map[string]any{
		"status":    e.Status,
		log.FnError: e.Error(),
	}
	if id := requestIDFromContext(ctx); id != "" {
		fields[log.FnRequestID] = id
	}

	log.Error(http.StatusText(e.Status), fields)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.Status)
	err := json.NewEncoder(w).Encode(fields)
	if err != nil {
		log.Error("failed to output JSON", map[string]any{
			log.FnError: err.Error(),
		})
	}
}
