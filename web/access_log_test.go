package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/cybozu-go/log"
)

func TestAccessLog(t *testing.T) {
	var buf bytes.Buffer
	logger := log.DefaultLogger()
	formatter := logger.Formatter()
	threshold := logger.Threshold()

	logger.SetOutput(&buf)
	logger.SetFormatter(log.JSONFormat{})
	logger.SetThreshold(log.LvInfo)

	t.Cleanup(func() {
		logger.SetOutput(os.Stderr)
		logger.SetFormatter(formatter)
		logger.SetThreshold(threshold)
	})

	for _, tc := range []struct {
		status   int
		severity string
	}{
		{http.StatusOK, "info"},
		{http.StatusNotFound, "warning"},
		{http.StatusInternalServerError, "error"},
	} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			buf.Reset()

			handler := WithAccessLog(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if tc.status != http.StatusOK {
						w.WriteHeader(tc.status)
					}
					if _, err := w.Write([]byte("test")); err != nil {
						t.Fatal(err)
					}
				},
			))

			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/test", nil)
			handler.ServeHTTP(w, r)

			var entry map[string]any
			if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}

			want := map[string]any{
				log.FnType:           "access",
				log.FnSeverity:       tc.severity,
				log.FnHTTPStatusCode: float64(tc.status),
				log.FnResponseSize:   float64(4),
				log.FnRequestID:      w.Header().Get(requestIDHeader),
			}

			for key, value := range want {
				if entry[key] != value {
					t.Errorf("%s: want %v, got %v", key, value, entry[key])
				}
			}
		})
	}
}
