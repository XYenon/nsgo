package capture_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestAndroidRenderDrawing(t *testing.T) {
	if nsgotest.Target() != "android" {
		t.Skip("requires the Android player")
	}
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { scope = cx; return core.View{} })
	done := make(chan image.Image, 1)
	var renderErr error
	app.Post(func() {
		d := scope.NewDrawing()
		d.SetFillColor(core.RGB(0x118844)).FillText("alice あ 你好", 4, 24, core.Font{Size: 20, Language: "ja-JP"})
		px := image.NewRGBA(image.Rect(0, 0, 1, 1))
		px.SetRGBA(0, 0, color.RGBA{R: 120, A: 128})
		d.DrawImageIn(core.ImageSource{Pixels: px}, 140, 0, 20, 32)
		scope.RenderDrawing(d, core.Size{Width: 160, Height: 32}, 2, func(img image.Image, err error) { renderErr = err; done <- img })
	})
	app.Settle()
	var img image.Image
	select {
	case img = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("no rendered bitmap")
	}
	if renderErr != nil {
		t.Fatal(renderErr)
	}
	if img.Bounds() != image.Rect(0, 0, 320, 64) {
		t.Fatal(img.Bounds())
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Fatal("drawing background is opaque")
	}
	if r, g, b, a := img.At(300, 32).RGBA(); r>>8 != 120 || g != 0 || b != 0 || a>>8 != 128 {
		t.Fatalf("premultiplied image changed: %v", img.At(300, 32))
	}
	var latin, cjk bool
	for y := range 64 {
		for x := range 270 {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				latin = latin || x < 70
				cjk = cjk || x > 120
			}
		}
	}
	if !latin || !cjk {
		t.Fatal("missing text ink")
	}
}
