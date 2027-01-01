// Package webworker starts the app's module in a dedicated Web Worker and
// carries messages between it and the page, for package web.
package webworker

import (
	"context"
	"errors"
)

// ErrClosed is what Post returns and Err reports once a Port is closed by
// either side.
var ErrClosed = errors.New("web: port closed")

// roleEnv is the environment variable that gives a worker's module the role
// Start started it with.
const roleEnv = "NSGO_WORKER_ROLE"

// Start starts the app's module again in a dedicated Web Worker with role and
// returns the page's Port to it once the worker calls Parent.
func Start(ctx context.Context, role string) (*Port, error) { return start(ctx, role) }

// Role returns the role Start gave this module in a worker, or "".
func Role() string { return role() }

// Parent returns a worker's Port to its page, or nil outside a worker. Its
// first call tells the page the worker is ready.
func Parent() *Port { return parent() }

// A Port is one side of the channel between the page and a worker.
type Port struct{ p *port }

// Post sends a copy of msg to the other side.
func (p *Port) Post(msg []byte) error { return p.p.post(msg) }

// Messages delivers what the other side posts, in order, and is closed after
// the last one once the port closes.
func (p *Port) Messages() <-chan []byte { return p.p.out }

// Err reports why the port closed, or nil while it is open.
func (p *Port) Err() error { return p.p.closeErr() }

// Close terminates the worker from the page, or stops it from inside.
func (p *Port) Close() error { return p.p.close() }
