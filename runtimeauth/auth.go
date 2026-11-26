// Package runtimeauth supplies per-process, direction-specific UDS credentials.
// It authenticates trusted addon instances; it is not an OS sandbox.
package runtimeauth

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const Header = "x-game-runtime-token"

// Bootstrap travels through an inherited anonymous pipe, never argv or env.
type Bootstrap struct {
	CoreSocket  string `json:"coreSocket"`
	CoreToAddon string `json:"coreToAddon"`
	AddonToCore string `json:"addonToCore"`
	Instance    string `json:"instance"`
}

func Read(r io.Reader) (Bootstrap, error) {
	var b Bootstrap
	d := json.NewDecoder(io.LimitReader(r, 4097))
	d.DisallowUnknownFields()
	if err := d.Decode(&b); err != nil {
		return b, fmt.Errorf("invalid runtime bootstrap")
	}
	if d.Decode(new(any)) != io.EOF || len(b.CoreSocket) > 256 || b.CoreSocket == "" || len(b.CoreToAddon) < 32 || len(b.AddonToCore) < 32 || len(b.Instance) < 32 || b.CoreToAddon == b.AddonToCore {
		return b, fmt.Errorf("invalid runtime bootstrap")
	}
	return b, nil
}

func Authenticated(ctx context.Context, token string) bool {
	md, ok := metadata.FromIncomingContext(ctx)
	v := md.Get(Header)
	return ok && len(v) == 1 && token != "" && subtle.ConstantTimeCompare([]byte(v[0]), []byte(token)) == 1
}
func Server(token string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		if !Authenticated(ctx, token) {
			return nil, status.Error(codes.Unauthenticated, "runtime authentication required")
		}
		return next(ctx, req)
	}
}
func Client(token string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, next grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		md, _ := metadata.FromOutgoingContext(ctx)
		md = md.Copy()
		md.Set(Header, token)
		return next(metadata.NewOutgoingContext(ctx, md), method, req, reply, cc, opts...)
	}
}
