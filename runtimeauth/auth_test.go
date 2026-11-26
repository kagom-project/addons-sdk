package runtimeauth

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestBootstrapAndDirectionalAuthentication(t *testing.T) {
	b := Bootstrap{CoreSocket: "/tmp/core.sock", CoreToAddon: strings.Repeat("a", 52), AddonToCore: strings.Repeat("b", 52), Instance: strings.Repeat("c", 52)}
	raw, _ := json.Marshal(b)
	if got, err := Read(strings.NewReader(string(raw))); err != nil || got != b {
		t.Fatal(got, err)
	}
	called := 0
	server := Server(b.CoreToAddon)
	for _, values := range [][]string{nil, {b.AddonToCore}, {b.CoreToAddon, b.CoreToAddon}, {b.CoreToAddon}} {
		md := metadata.MD{}
		md[Header] = values
		_, err := server(metadata.NewIncomingContext(context.Background(), md), nil, &grpc.UnaryServerInfo{}, func(context.Context, any) (any, error) { called++; return nil, nil })
		if len(values) == 1 && values[0] == b.CoreToAddon {
			if err != nil {
				t.Fatal(err)
			}
		} else if status.Code(err) != codes.Unauthenticated {
			t.Fatal(err)
		}
	}
	if called != 1 {
		t.Fatal(called)
	}
	for _, bad := range []string{`{}`, string(raw) + `{}`, strings.Replace(string(raw), b.AddonToCore, b.CoreToAddon, 1), strings.Replace(string(raw), b.Instance, "short", 1)} {
		if _, err := Read(strings.NewReader(bad)); err == nil {
			t.Fatal("accepted invalid bootstrap")
		}
	}
}
