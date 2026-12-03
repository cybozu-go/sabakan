package web

import (
	"context"

	"github.com/google/uuid"
)

const (
	requestIDHeader         = "X-Request-ID"
	incomingRequestIDHeader = "X-Cybozu-Request-ID"
)

type requestIDKey struct{}

func withRequestID(ctx context.Context, id string) (context.Context, string) {
	if id == "" {
		id = uuid.NewString()
	}
	return context.WithValue(ctx, requestIDKey{}, id), id
}

func requestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
