package httpapi

import (
	"context"

	"loyaltyhub/internal/auth"
)

type requestIDKey struct{}

func withIdentity(ctx context.Context, identity auth.Identity) context.Context {
	return auth.WithContext(ctx, identity)
}

func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

func requestID(r interface{ Context() context.Context }) string {
	id, _ := r.Context().Value(requestIDKey{}).(string)
	return id
}
