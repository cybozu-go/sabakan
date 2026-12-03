package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/cybozu-go/sabakan/v3/models/mock"
)

func TestWithRequestID(t *testing.T) {
	ctx, id := withRequestID(t.Context(), "")

	u, err := uuid.Parse(id)
	if err != nil {
		t.Fatal(err)
	}
	if u.Version() != 4 {
		t.Fatalf("expected UUID v4, got %s", id)
	}
	if requestIDFromContext(ctx) != id {
		t.Fatal("unexpected request ID in context")
	}

	_, anotherID := withRequestID(t.Context(), "")
	if id == anotherID {
		t.Fatal("duplicate request ID")
	}
}

func TestRequestIDResponse(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
	}{
		{name: "generate"},
		{name: "reuse", id: "existing-request-id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newTestServer(mock.NewModel())
			w := httptest.NewRecorder()
			r := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/state/no-such-machine",
				nil,
			)

			if tc.id != "" {
				r.Header.Set("X-Cybozu-Request-ID", tc.id)
			}

			s.ServeHTTP(w, r)

			if w.Code != http.StatusNotFound {
				t.Fatalf("unexpected status: %d", w.Code)
			}

			id := w.Header().Get(requestIDHeader)
			if id == "" {
				t.Fatal("missing request ID header")
			}
			if tc.id != "" && id != tc.id {
				t.Fatalf("want %q, got %q", tc.id, id)
			}

			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}

			if body["request_id"] != id {
				t.Fatal("request ID header and body do not match")
			}
		})
	}
}
