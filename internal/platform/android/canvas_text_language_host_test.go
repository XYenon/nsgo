//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMountGatingAndWireEncodingOfCanvasTextLanguage(t *testing.T) {
	d := driver.NewDrawing(nil).
		FillText("骨直。", 10, 45, driver.Font{Size: 36, Weight: 400, Language: "ja"}).
		FillText("骨直。", 10, 95, driver.Font{Size: 36, Weight: 400}).
		FillText("骨直。", 10, 145, driver.Font{Size: 36, Weight: 400, Language: "zh-Hans"}).
		SetTextRendering(driver.TextRenderingGeometricPrecision).
		StrokeText("骨直。", 10, 195, driver.Font{
			Family:   "sans-serif",
			Size:     36,
			Weight:   600,
			Italic:   true,
			Language: "ko-KR",
			Axes:     map[string]float32{"wght": 600},
			Features: map[string]int{"tnum": 1},
		})

	iconDrawing := driver.NewDrawing(nil).
		FillText("骨", 2, 18, driver.Font{Size: 16, Weight: 400, Language: "ja"})

	for _, capable := range []bool{false, true} {
		pipe, err := os.Create(filepath.Join(t.TempDir(), "batches"))
		if err != nil {
			t.Fatal(err)
		}
		s := surface{
			out:     pipe,
			main:    treeView{defaultsSent: true},
			natives: map[nativeKey]*nativeView{},
			started: make(chan struct{}),
		}
		close(s.started) // the tab bar reports its size as it is made
		s.EnableCanvas()
		s.EnableNative()
		s.extendedMessages.Store(true)
		s.canvasTextLanguageCap.Store(capable)

		items := []driver.MountItem{
			{Kind: driver.ItemCanvas, ID: 5, Drawing: d},
			{
				Kind: driver.ItemNative,
				ID:   6,
				Payload: &driver.NativeConfig{
					Component: driver.TabBarComponent,
					Props: map[string]any{
						"items": []any{
							map[string]any{"title": "Kanji", "drawing": iconDrawing},
						},
					},
				},
			},
		}
		if err := s.mount(&s.main, &driver.MountBatch{Root: 1, Items: items}); err != nil {
			t.Fatal(err)
		}
		if _, err := pipe.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		wire := bufio.NewReader(pipe)
		kind, payload, err := readMessage(wire)
		pipe.Close()
		if err != nil {
			t.Fatal(err)
		}
		if kind != msgBatch {
			t.Fatalf("capable=%t: message kind = %d, want msgBatch (%d)", capable, kind, msgBatch)
		}

		r := reader{buf: payload}
		_ = r.u32()  // surface id
		_ = r.u32()  // root id
		_ = r.byte() // layout animation present
		_ = r.byte() // first flags
		if count := r.u32(); count != 2 {
			t.Fatalf("capable=%t: item count = %d, want 2", capable, count)
		}

		// Item 0: ItemCanvas.
		if gotKind, gotID := driver.ItemKind(r.byte()), driver.NodeID(r.u32()); gotKind != driver.ItemCanvas || gotID != 5 {
			t.Fatalf("capable=%t: item 0 header = (%v, %d), want (ItemCanvas, 5)", capable, gotKind, gotID)
		}
		var wantCanvas writer
		writeDrawing(&wantCanvas, d, capable)
		if !bytes.HasPrefix(r.buf, wantCanvas.buf) {
			t.Fatalf("capable=%t: ItemCanvas payload did not match writeDrawing(..., %t)", capable, capable)
		}

		// Parse the 4 encoded text ops directly to verify flag bit 4 and language strings.
		opLen := int(binary.BigEndian.Uint32(r.buf[:4]))
		opReader := reader{buf: r.buf[4 : 4+opLen]}
		type wantOp struct {
			kind byte
			lang string
			axes bool
			feat bool
			prec bool
		}
		wants := []wantOp{
			{byte(driver.DrawFillText), "ja", false, false, false},
			{byte(driver.DrawFillText), "", false, false, false},
			{byte(driver.DrawFillText), "zh-Hans", false, false, false},
			{byte(driver.DrawStrokeText), "ko-KR", true, true, true},
		}
		for idx, wop := range wants {
			if got := opReader.byte(); got != wop.kind {
				t.Fatalf("capable=%t op %d: kind = %d, want %d", capable, idx, got, wop.kind)
			}
			_ = opReader.str()                        // text
			_, _ = opReader.float(), opReader.float() // x, y
			_ = opReader.str()                        // family
			_ = opReader.float()                      // size
			_, _ = opReader.byte(), opReader.byte()   // weight
			flags := opReader.byte()
			_ = opReader.byte() // variant
			if (flags&2 != 0) != wop.axes || (flags&4 != 0) != wop.feat || (flags&8 != 0) != wop.prec {
				t.Fatalf("capable=%t op %d: flags = %08b", capable, idx, flags)
			}
			if wop.axes {
				_ = opReader.str()
			}
			if wop.feat {
				_ = opReader.str()
			}
			wantHasLang := capable && wop.lang != ""
			if gotHasLang := flags&16 != 0; gotHasLang != wantHasLang {
				t.Fatalf("capable=%t op %d: hasLanguage bit = %t, want %t (flags=%08b)", capable, idx, gotHasLang, wantHasLang, flags)
			}
			if wantHasLang {
				if gotLang := opReader.str(); gotLang != wop.lang {
					t.Fatalf("capable=%t op %d: language = %q, want %q", capable, idx, gotLang, wop.lang)
				}
			}
		}
		if len(opReader.buf) != 0 {
			t.Fatalf("capable=%t: %d unread op bytes", capable, len(opReader.buf))
		}

		r.buf = r.buf[len(wantCanvas.buf):]
		if pixelKeys := r.u32(); pixelKeys != 0 {
			t.Fatalf("capable=%t: pixel keys = %d, want 0", capable, pixelKeys)
		}

		// Item 1: TabBar native item whose icon drawing must also obey capability gating.
		if gotKind, gotID := driver.ItemKind(r.byte()), driver.NodeID(r.u32()); gotKind != driver.ItemNative || gotID != 6 {
			t.Fatalf("capable=%t: item 1 header = (%v, %d), want (ItemNative, 6)", capable, gotKind, gotID)
		}
		_ = r.str() // class
		propCount := int(r.u32())
		if propCount != 1 {
			t.Fatalf("capable=%t: tabBar prop count = %d, want 1", capable, propCount)
		}
		propName, propJSON := r.str(), r.str()
		if propName != "items" {
			t.Fatalf("capable=%t: propName = %q, want items", capable, propName)
		}
		var outer string
		if err := json.Unmarshal([]byte(propJSON), &outer); err != nil {
			t.Fatalf("capable=%t: unmarshal prop string: %v", capable, err)
		}
		var tabs []struct {
			Drawing string `json:"drawing"`
		}
		if err := json.Unmarshal([]byte(outer), &tabs); err != nil || len(tabs) != 1 {
			t.Fatalf("capable=%t: unmarshal tabs: %v (%+v)", capable, err, tabs)
		}
		gotIconOps, err := base64.StdEncoding.DecodeString(tabs[0].Drawing)
		if err != nil {
			t.Fatal(err)
		}
		var wantIcon writer
		writeDrawing(&wantIcon, iconDrawing, capable)
		wantIconLen := binary.BigEndian.Uint32(wantIcon.buf[:4])
		if !bytes.Equal(gotIconOps, wantIcon.buf[4:4+wantIconLen]) {
			t.Fatalf("capable=%t: TabBar icon drawing bytes did not match capability gate", capable)
		}
	}
}

func TestSurfaceCanvasTextLanguageCapabilityUpdatesFromOverlayMessages(t *testing.T) {
	writeEnv := func(w *writer, eighth byte) {
		writeBaseEnvironment(w, "en-US")
		w.byte(1)
		for range 4 {
			w.str("")
		}
		w.byte(capExtendedMessages)
		w.flags(false)
		w.str("")
		w.byte(0)
		w.byte(capWebSnapshot)
		w.byte(0)
		w.byte(0)
		w.byte(0)
		w.byte(0)
		w.byte(0)
		w.byte(dynamicColorsNone)
		w.str("M/d/yy")
		w.byte(eighth)
	}

	s := surface{
		fence:         newSurfaceFence(),
		overlays:      map[uint32]*overlay{},
		pendingScenes: map[uint32]*overlay{},
	}
	s.extendedMessages.Store(true)
	s.protocolFeatures.Store(supportedProtocolFeatures)

	var attach writer
	attach.u32(0)
	attach.byte(surfaceAttach)
	attach.u64(1)
	attach.floats(360, 640)
	attach.u32(0)
	writeEnv(&attach, capClipboardWriteResult|capAccessibilityCurrent|capTreeOrder|capCanvasTextLanguage)
	s.surfaceReport(&reader{buf: attach.buf})
	if !s.env.CanRenderDrawings {
		t.Fatal("surfaceAttach lost the negotiated drawing player")
	}
	if !s.canvasTextLanguageCap.Load() {
		t.Fatal("surfaceAttach with capCanvasTextLanguage left canvasTextLanguageCap = false")
	}

	var legacyAttach writer
	legacyAttach.u32(0)
	legacyAttach.byte(surfaceAttach)
	legacyAttach.u64(2)
	legacyAttach.floats(360, 640)
	legacyAttach.u32(0)
	writeEnv(&legacyAttach, capClipboardWriteResult|capAccessibilityCurrent|capTreeOrder)
	s.protocolFeatures.Store(supportedProtocolFeatures &^ featRenderDrawing)
	s.surfaceReport(&reader{buf: legacyAttach.buf})
	if s.env.CanRenderDrawings {
		t.Fatal("legacy surface still offers drawing playback")
	}
	if s.canvasTextLanguageCap.Load() {
		t.Fatal("surfaceAttach without capCanvasTextLanguage left canvasTextLanguageCap = true")
	}
}
