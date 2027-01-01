package web

import (
	"context"
	"errors"

	"github.com/nsgo-dev/nsgo/internal/webworker"
)

// ErrClosed is what Post returns and Err reports once a Port is closed by
// either side.
var ErrClosed = webworker.ErrClosed

// StartWorker starts the app's module again in a dedicated Web Worker and
// returns the page's Port to it once the worker calls Parent. role, which
// must not be empty, is what WorkerRole reports there, so that the module's
// main knows what to run. The worker reuses the page's compiled module but
// shares nothing else with the page: its memory, globals and goroutines are
// its own. Off the web it returns errors.ErrUnsupported.
func StartWorker(ctx context.Context, role string) (*Port, error) {
	if role == "" {
		return nil, errors.New("web: StartWorker needs a role")
	}
	w, err := webworker.Start(ctx, role)
	if err != nil {
		return nil, err
	}
	return &Port{w}, nil
}

// WorkerRole returns the role StartWorker gave this module in a worker it
// started, and "" on the page and off the web.
func WorkerRole() string { return webworker.Role() }

// Parent returns a worker's Port to the page that started it, or nil on the
// page and off the web. Its first call tells the page the worker is ready, so
// a worker calls it once it can take messages: the page's StartWorker waits
// for it.
func Parent() *Port {
	if w := webworker.Parent(); w != nil {
		return &Port{w}
	}
	return nil
}

// A Port carries messages between the page and a worker that StartWorker
// started. A message is a byte slice, copied on the way, and arrives in the
// order it was posted.
type Port struct{ w *webworker.Port }

// Post sends msg to the other side. The caller may reuse msg once it returns.
func (p *Port) Post(msg []byte) error { return p.w.Post(msg) }

// Messages delivers what the other side posts, in order. It is closed after
// the last message once the port closes.
func (p *Port) Messages() <-chan []byte { return p.w.Messages() }

// Err reports why the port closed: nil while it is open, ErrClosed once
// either side closed it, or the worker's failure.
func (p *Port) Err() error { return p.w.Err() }

// Close ends the worker: on the page it terminates the worker, and in the
// worker it tells the page and stops the worker.
func (p *Port) Close() error { return p.w.Close() }
