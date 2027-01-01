//go:build !js || !wasm || nsgominiprogram || nsgoharmony

package web_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/web"
)

func TestWorkersNeedTheWeb(t *testing.T) {
	if _, err := web.StartWorker(context.Background(), "echo"); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("StartWorker() error = %v, want errors.ErrUnsupported", err)
	}
	if web.Parent() != nil || web.WorkerRole() != "" {
		t.Fatal("Parent or WorkerRole reports a worker off the web")
	}
}
