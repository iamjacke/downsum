package grpcserver

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func noopHandler(_ context.Context, req any) (any, error) { return req, nil }

func TestAPIKeyInterceptor(t *testing.T) {
	const key = "testkey"

	tests := []struct {
		name     string
		apiKey   string   // server-side key
		method   string
		mdPairs  []string // pairs for metadata.Pairs
		wantCode codes.Code
	}{
		{
			name:     "valid key passes",
			apiKey:   key,
			method:   "/downsub.v1.DownsubService/GetSubtitles",
			mdPairs:  []string{"authorization", "Bearer " + key},
			wantCode: codes.OK,
		},
		{
			name:     "wrong key rejected",
			apiKey:   key,
			method:   "/downsub.v1.DownsubService/GetSubtitles",
			mdPairs:  []string{"authorization", "Bearer wrongkey"},
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "missing metadata rejected",
			apiKey:   key,
			method:   "/downsub.v1.DownsubService/GetSubtitles",
			mdPairs:  nil,
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "public method passes without key",
			apiKey:   key,
			method:   "/downsub.v1.DownsubService/CheckHealth",
			mdPairs:  nil,
			wantCode: codes.OK,
		},
		{
			name:     "empty server key disables auth",
			apiKey:   "",
			method:   "/downsub.v1.DownsubService/GetSubtitles",
			mdPairs:  nil,
			wantCode: codes.OK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			interceptor := APIKeyInterceptor(tc.apiKey)
			info := &grpc.UnaryServerInfo{FullMethod: tc.method}

			var ctx context.Context
			if tc.mdPairs != nil {
				ctx = metadata.NewIncomingContext(context.Background(), metadata.Pairs(tc.mdPairs...))
			} else {
				ctx = context.Background()
			}

			_, err := interceptor(ctx, nil, info, noopHandler)

			got := codes.OK
			if err != nil {
				got = status.Code(err)
			}

			if got != tc.wantCode {
				t.Errorf("got code %v, want %v", got, tc.wantCode)
			}
		})
	}
}
