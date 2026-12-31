//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"bytes"
	"context"
	"image"
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestRenderDrawingNegotiation(t *testing.T) {
	s := new(surface)
	s.extendedMessages.Store(true)
	var env driver.Environment
	for _, tt := range []struct {
		version  uint32
		features uint64
		want     bool
	}{
		{2, supportedProtocolFeatures &^ featRenderDrawing, false},
		{2, supportedProtocolFeatures, true},
		{1, supportedProtocolFeatures, false},
	} {
		reply, err := negotiateHandshake(protocolVersion, protocolMinVersion, supportedProtocolFeatures, handshakeRequest{ProtocolVersion: tt.version, MinSupportedVersion: 1, Features: tt.features})
		if err != nil {
			t.Fatal(err)
		}
		s.protocolFeatures.Store(reply.NegotiatedFeatures)
		s.applyRuntimeCapabilities(&env, capCanvasTextLanguage)
		if env.CanRenderDrawings != tt.want {
			t.Fatalf("v%d features %x: CanRenderDrawings = %t", tt.version, tt.features, env.CanRenderDrawings)
		}
	}
}

func TestRenderDrawingRequest(t *testing.T) {
	old := imageDecodes.surface.Load()
	t.Cleanup(func() { imageDecodes.surface.Store(old) })
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	s := &surface{out: pw}
	s.extendedMessages.Store(true)
	s.protocolFeatures.Store(supportedProtocolFeatures)
	s.applyRuntimeCapabilities(&driver.Environment{}, capCanvasTextLanguage)
	imageDecodes.surface.Store(s)
	pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(pixels.Pix, []byte{4, 8, 12, 16})
	d := driver.NewDrawing(nil).FillText("你好あ한글", 0, 1, driver.Font{Size: 1, Language: "ja-JP"})
	src := driver.ImageSource{Pixels: pixels, Version: 1}
	d.DrawImageIn(src, 0, 0, 1, 1).DrawImageIn(src, 1, 0, 1, 1)
	req := &driver.RenderDrawingRequest{Drawing: d, Size: driver.Size{Width: 1.1, Height: 0.5}, Scale: 2}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	done := make(chan driver.Event, 1)
	go func() { img, err := s.renderDrawing(ctx, req); done <- driver.RenderDrawingResult(7, img, err) }()
	if err := pr.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	kind, payload, err := readMessage(bufio.NewReader(pr))
	if err != nil {
		t.Fatal(err)
	}
	rd := reader{buf: payload}
	if kind != msgExtended || rd.byte() != extRenderDrawing {
		t.Fatal("not a render request")
	}
	id := rd.u32()
	if rd.u32() != 3 || rd.u32() != 1 || rd.points() != req.Size.Width || rd.points() != req.Size.Height || rd.float() != 2 {
		t.Fatal("output dimensions, logical size or scale lost")
	}
	if rd.u32() != 1 || rd.str() != src.Key() || rd.float() != 1 || rd.byte() != 1 {
		t.Fatal("drawing did not share the pixel source")
	}
	frame := reader{buf: rd.bytes()}
	if frame.u32() != 1 || frame.u32() != 1 || len(frame.buf) != 5 || !bytes.Equal(frame.buf[:4], pixels.Pix) {
		t.Fatal("lost pixel data")
	}
	var want writer
	writeDrawing(&want, d, true)
	ops := rd.bytes()
	ref := reader{buf: want.buf}
	if !bytes.Equal(ops, ref.bytes()) || !bytes.Contains(ops, []byte("你好あ한글")) || !bytes.Contains(ops, []byte("ja-JP")) {
		t.Fatal("offscreen ops differ from the onscreen player")
	}
	var reply writer
	reply.u32(id)
	reply.str("")
	for _, n := range []uint32{3, 1, 3, 1, 16} {
		reply.u32(n)
	}
	rgba := []byte{1, 2, 3, 4, 0, 0, 0, 0, 12, 34, 56, 128, 0, 0, 0, 0}
	deliverImageDecode(append(reply.buf, rgba...))
	ev := <-done
	img, ok := ev.Data.(*image.RGBA)
	if !ok || !ev.Finished || img.Rect != image.Rect(0, 0, 3, 1) || img.Stride != 16 || !bytes.Equal(img.Pix, rgba) {
		t.Fatalf("reply: %+v", ev)
	}
}
