// Package grpcserver implements the gRPC server and interceptors for the
// downsum backend, including the API-key authentication interceptor.
package grpcserver

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// publicMethods are excluded from API key auth.
var publicMethods = map[string]bool{
	"/downsub.v1.DownsubService/CheckHealth": true,
}

// APIKeyInterceptor returns a UnaryServerInterceptor that validates
// "Authorization: Bearer <key>" metadata on every non-public RPC.
// If apiKey is empty, auth is disabled (all requests pass through).
func APIKeyInterceptor(apiKey string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if publicMethods[info.FullMethod] || apiKey == "" {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		auth := md.Get("authorization")
		if len(auth) == 0 || auth[0] != "Bearer "+apiKey {
			return nil, status.Error(codes.Unauthenticated, "invalid api key")
		}

		return handler(ctx, req)
	}
}
