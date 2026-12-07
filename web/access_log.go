package web

import (
	"net"
	"net/http"
	"time"

	"github.com/cybozu-go/log"
)

func serveWithAccessLog(w http.ResponseWriter, r *http.Request, serve http.HandlerFunc) int {
	start := time.Now()

	ctx, id := withRequestID(r.Context(), r.Header.Get(incomingRequestIDHeader))
	r = r.WithContext(ctx)
	w.Header().Set(requestIDHeader, id)

	rw := &recorderWriter{ResponseWriter: w}
	serve(rw, r)

	status := rw.statusCode
	if status == 0 {
		status = http.StatusOK
	}

	fields := map[string]any{
		log.FnType:           "access",
		log.FnResponseTime:   time.Since(start).Seconds(),
		log.FnProtocol:       r.Proto,
		log.FnHTTPStatusCode: status,
		log.FnHTTPMethod:     r.Method,
		log.FnURL:            r.RequestURI,
		log.FnHTTPHost:       r.Host,
		log.FnRequestSize:    r.ContentLength,
		log.FnResponseSize:   rw.responseSize,
		log.FnRequestID:      id,
	}

	if ip, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		fields[log.FnRemoteAddress] = ip
	}
	if ua := r.UserAgent(); ua != "" {
		fields[log.FnHTTPUserAgent] = ua
	}

	switch {
	case status >= 500:
		log.Error("http: access", fields)
	case status >= 400:
		log.Warn("http: access", fields)
	default:
		log.Info("http: access", fields)
	}

	// Preserve the existing status code used by API metrics.
	return rw.statusCode
}

func WithAccessLog(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveWithAccessLog(w, r, handler.ServeHTTP)
	})
}
