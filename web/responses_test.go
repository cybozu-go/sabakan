package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/cybozu-go/sabakan/v3/client"
	"github.com/cybozu-go/sabakan/v3/models/mock"
)

func TestRenderError(t *testing.T) {
	testCases := []struct {
		name string
		err  APIError
	}{
		{name: "bad request", err: APIErrBadRequest},
		{name: "bad request with reason", err: BadRequest("invalid label name")},
		{name: "not found", err: APIErrNotFound},
		{name: "internal server error", err: InternalServerError(errors.New("etcd is down"))},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx, id := withRequestID(t.Context(), "")
			renderError(ctx, w, tc.err)
			resp := w.Result()

			if resp.StatusCode != tc.err.Status {
				t.Errorf("unexpected status code: want %d, got %d", tc.err.Status, resp.StatusCode)
			}
			if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("unexpected Content-Type: %q", ct)
			}

			var got map[string]any
			if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
				t.Fatal("failed to decode response body:", err)
			}
			// The body must contain exactly these fields; any other field such as
			// request_id makes the comparison fail.
			want := map[string]any{
				"status":     float64(tc.err.Status),
				"error":      tc.err.Error(),
				"request_id": id,
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("unexpected response body (-want +got):\n%s", diff)
			}
		})
	}
}

// TestClientHandlesErrorResponse checks that the Go client keeps handling
// error responses rendered by renderError as before.
func TestClientHandlesErrorResponse(t *testing.T) {
	ts := httptest.NewServer(newTestServer(mock.NewModel()))
	t.Cleanup(ts.Close)

	c, err := client.NewClient(ts.URL, ts.Client())
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.MachinesGetState(context.Background(), "no-such-machine")
	if !client.IsNotFound(err) {
		t.Fatalf("expected a Not Found error, got %v", err)
	}
	if want := "Not Found: requested resource is not found"; err.Error() != want {
		t.Errorf("unexpected error message: want %q, got %q", want, err.Error())
	}
}
