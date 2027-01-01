//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package webworker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall/js"
)

// Kinds of the messages between the page and a worker: nsgo-worker.js takes
// "init" and answers "bootError", and the rest are the Port's.
const (
	kindInit      = "init"
	kindBootError = "bootError"
	kindReady     = "nsgo-ready"
	kindMessage   = "nsgo-message"
	kindClose     = "nsgo-close"
)

// inlineWorker is nsgo-worker.js for a page whose loader names no worker
// script, or whose files another origin serves, where a Worker cannot start
// from their URL.
const inlineWorker = `self.onmessage = async (e) => {
  const msg = e.data;
  if (!msg || msg.kind !== "init") return;
  try {
    if (msg.fs) importScripts(msg.fs);
    importScripts(msg.exec);
    const go = new Go();
    go.env = msg.env || {};
    const instance = await WebAssembly.instantiate(msg.module, go.importObject);
    go.run(instance);
  } catch (err) {
    self.postMessage({ kind: "bootError", error: String(err && err.message || err) });
  }
};
`

// port is one side of a Port: the Worker on the page, the worker's global
// scope in the worker. JavaScript hands it messages on the event loop, which
// must not wait, so they queue until pump passes them to out.
type port struct {
	target js.Value
	page   bool
	onMsg  js.Func
	onErr  js.Func
	ready  chan error

	mu     sync.Mutex
	queue  [][]byte
	closed bool
	reason error
	wake   chan struct{}
	out    chan []byte
}

func newPort(target js.Value, page bool) *port {
	p := &port{target: target, page: page, ready: make(chan error, 1), wake: make(chan struct{}, 1), out: make(chan []byte)}
	go p.pump()
	return p
}

func role() string { return os.Getenv(roleEnv) }

func start(ctx context.Context, role string) (*Port, error) {
	g := js.Global()
	var loader js.Value
	if key := os.Getenv("NSGO_WASM"); key != "" {
		loader = g.Get(key)
	}
	if loader.Type() != js.TypeObject || !g.Get("Worker").Truthy() {
		return nil, errors.New("web: the page's loader gives no module to start a worker with")
	}
	module, exec := loader.Get("module"), loader.Get("exec")
	if !module.Truthy() || exec.Type() != js.TypeString {
		return nil, errors.New("web: the page's loader gives no module to start a worker with")
	}
	var w js.Value
	if u := loader.Get("worker"); u.Type() == js.TypeString && u.String() != "" {
		w, _ = newWorker(u.String())
	}
	if !w.Truthy() {
		url := g.Get("URL")
		blob := url.Call("createObjectURL", g.Get("Blob").New([]any{inlineWorker}, map[string]any{"type": "text/javascript"}))
		var err error
		w, err = newWorker(blob.String())
		url.Call("revokeObjectURL", blob)
		if err != nil {
			return nil, err
		}
	}
	p := newPort(w, true)
	p.onMsg = js.FuncOf(func(_ js.Value, args []js.Value) any {
		msg := args[0].Get("data")
		if msg.Type() != js.TypeObject {
			return nil
		}
		switch msg.Get("kind").String() {
		case kindReady:
			p.signal(nil)
		case kindBootError:
			err := fmt.Errorf("web: the worker did not start: %s", msg.Get("error").String())
			p.signal(err)
			p.shut(err)
		case kindMessage:
			p.deliver(msg.Get("data"))
		case kindClose:
			p.shut(ErrClosed)
			p.terminate()
		}
		return nil
	})
	p.onErr = js.FuncOf(func(_ js.Value, args []js.Value) any {
		text := "unknown error"
		if len(args) > 0 {
			if m := args[0].Get("message"); m.Type() == js.TypeString && m.String() != "" {
				text = m.String()
			}
		}
		err := fmt.Errorf("web: the worker failed: %s", text)
		p.signal(err)
		p.shut(err)
		return nil
	})
	w.Set("onmessage", p.onMsg)
	w.Set("onerror", p.onErr)
	env := map[string]any{roleEnv: role}
	// The worker keeps the page's directories, where nsgo-fs.js gives them.
	fsURL := loader.Get("fs")
	if fsURL.Type() == js.TypeString && fsURL.String() != "" {
		for _, k := range []string{"NSGO_DATA_DIR", "NSGO_CACHE_DIR"} {
			if v := os.Getenv(k); v != "" {
				env[k] = v
			}
		}
	} else {
		fsURL = js.ValueOf("")
	}
	w.Call("postMessage", map[string]any{"kind": kindInit, "module": module, "exec": exec, "fs": fsURL, "env": env})
	select {
	case err := <-p.ready:
		if err != nil {
			p.terminate()
			return nil, err
		}
		return &Port{p: p}, nil
	case <-ctx.Done():
		p.shut(ctx.Err())
		p.terminate()
		return nil, ctx.Err()
	}
}

// newWorker starts a classic Worker at url, failing where the browser refuses
// it, such as for a script of another origin.
func newWorker(url string) (w js.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("web: cannot start a worker from %s: %v", url, r)
		}
	}()
	return js.Global().Get("Worker").New(url), nil
}

var parentPort = sync.OnceValue(func() *Port {
	if role() == "" {
		return nil
	}
	self := js.Global()
	p := newPort(self, false)
	p.onMsg = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if msg := args[0].Get("data"); msg.Type() == js.TypeObject && msg.Get("kind").String() == kindMessage {
			p.deliver(msg.Get("data"))
		}
		return nil
	})
	self.Set("onmessage", p.onMsg)
	self.Call("postMessage", map[string]any{"kind": kindReady})
	return &Port{p: p}
})

func parent() *Port { return parentPort() }

func (p *port) signal(err error) {
	select {
	case p.ready <- err:
	default:
	}
}

func (p *port) post(msg []byte) error {
	if err := p.closeErr(); err != nil {
		return err
	}
	arr := js.Global().Get("Uint8Array").New(len(msg))
	js.CopyBytesToJS(arr, msg)
	p.target.Call("postMessage", map[string]any{"kind": kindMessage, "data": arr}, []any{arr.Get("buffer")})
	return nil
}

// deliver queues the bytes of data, a Uint8Array, for out.
func (p *port) deliver(data js.Value) {
	msg := make([]byte, data.Get("byteLength").Int())
	js.CopyBytesToGo(msg, data)
	p.mu.Lock()
	if !p.closed {
		p.queue = append(p.queue, msg)
	}
	p.mu.Unlock()
	p.poke()
}

func (p *port) poke() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// pump passes queued messages to out, then closes out once the port is
// closed and the queue is empty.
func (p *port) pump() {
	for {
		p.mu.Lock()
		for len(p.queue) == 0 && !p.closed {
			p.mu.Unlock()
			<-p.wake
			p.mu.Lock()
		}
		if len(p.queue) == 0 {
			p.mu.Unlock()
			close(p.out)
			return
		}
		msg := p.queue[0]
		p.queue[0] = nil
		p.queue = p.queue[1:]
		p.mu.Unlock()
		p.out <- msg
	}
}

// shut closes the port for reason unless it is closed already.
func (p *port) shut(reason error) {
	p.mu.Lock()
	if !p.closed {
		p.closed, p.reason = true, reason
	}
	p.mu.Unlock()
	p.poke()
}

func (p *port) closeErr() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.reason
}

// terminate ends the page's worker and lets go of its handlers.
func (p *port) terminate() {
	p.target.Call("terminate")
	p.target.Set("onmessage", js.Null())
	p.target.Set("onerror", js.Null())
	p.onMsg.Release()
	p.onErr.Release()
}

func (p *port) close() error {
	p.shut(ErrClosed)
	if p.page {
		p.terminate()
		return nil
	}
	p.target.Call("postMessage", map[string]any{"kind": kindClose})
	p.target.Call("close")
	return nil
}
