//go:build !js || !wasm || nsgominiprogram || nsgoharmony

package webworker

import (
	"context"
	"errors"
)

// port is never made off the web: Start fails and Parent is nil.
type port struct{ out chan []byte }

func (port) post([]byte) error { return errors.ErrUnsupported }
func (port) closeErr() error   { return errors.ErrUnsupported }
func (port) close() error      { return errors.ErrUnsupported }
func role() string             { return "" }
func parent() *Port            { return nil }

func start(context.Context, string) (*Port, error) { return nil, errors.ErrUnsupported }
