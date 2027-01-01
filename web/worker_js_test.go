//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package web_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/web"
)

// TestMain runs the echo or the files worker when the tests start this
// module in one.
func TestMain(m *testing.M) {
	if web.WorkerRole() == "files" {
		serveFiles()
	}
	if web.WorkerRole() == "echo" {
		p := web.Parent()
		for msg := range p.Messages() {
			if string(msg) == "close" {
				_ = p.Close()
				break
			}
			if err := p.Post(msg); err != nil {
				break
			}
		}
		select {}
	}
	os.Exit(m.Run())
}

func startEcho(t *testing.T) *web.Port {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p, err := web.StartWorker(ctx, "echo")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Close() })
	return p
}

func receive(t *testing.T, p *web.Port) ([]byte, bool) {
	t.Helper()
	select {
	case msg, ok := <-p.Messages():
		return msg, ok
	case <-time.After(10 * time.Second):
		t.Fatal("no message from the worker")
		return nil, false
	}
}

func TestPageHasNoParent(t *testing.T) {
	if role := web.WorkerRole(); role != "" {
		t.Fatalf("WorkerRole() = %q on the page", role)
	}
	if web.Parent() != nil {
		t.Fatal("Parent() is not nil on the page")
	}
}

func TestStartWorkerNeedsRole(t *testing.T) {
	if _, err := web.StartWorker(context.Background(), ""); err == nil {
		t.Fatal("StartWorker with no role succeeded")
	}
}

func TestWorkerEchoesInOrder(t *testing.T) {
	p := startEcho(t)
	big := bytes.Repeat([]byte{0, 1, 2, 0xff}, 1<<18)
	msgs := [][]byte{[]byte("one"), {}, big, []byte("three")}
	for _, m := range msgs {
		if err := p.Post(m); err != nil {
			t.Fatal(err)
		}
	}
	big[0] = 9 // Post copied it.
	for i, want := range msgs {
		if i == 2 {
			want = bytes.Repeat([]byte{0, 1, 2, 0xff}, 1<<18)
		}
		got, ok := receive(t, p)
		if !ok {
			t.Fatalf("Messages closed before message %d: %v", i, p.Err())
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("message %d: got %d bytes, want %d", i, len(got), len(want))
		}
	}
}

func TestWorkerCloses(t *testing.T) {
	p := startEcho(t)
	if err := p.Post([]byte("close")); err != nil {
		t.Fatal(err)
	}
	if _, ok := receive(t, p); ok {
		t.Fatal("got a message after the worker closed")
	}
	if !errors.Is(p.Err(), web.ErrClosed) {
		t.Fatalf("Err() = %v, want ErrClosed", p.Err())
	}
}

func TestPageCloses(t *testing.T) {
	p := startEcho(t)
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if err := p.Post([]byte("late")); !errors.Is(err, web.ErrClosed) {
		t.Fatalf("Post after Close = %v, want ErrClosed", err)
	}
	if _, ok := receive(t, p); ok {
		t.Fatal("got a message after Close")
	}
}
