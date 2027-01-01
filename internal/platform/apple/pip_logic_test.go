package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPiPStopEmitsDismiss(t *testing.T) {
	cases := []struct {
		name      string
		wasActive bool
		restoring bool
		stopping  bool
		closing   bool
		want      bool
	}{
		{"user close active pip", true, false, false, false, true},
		{"user expand restore", true, true, false, false, false},
		{"programmatic stop or dismiss", true, false, true, false, false},
		{"owner close teardown", true, false, false, true, false},
		{"aborted before active", false, false, false, false, false},
	}
	for _, tc := range cases {
		if got := pipStopEmitsDismiss(tc.wasActive, tc.restoring, tc.stopping, tc.closing); got != tc.want {
			t.Fatalf("%s: pipStopEmitsDismiss = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestPiPSourceRectAndVideoCallSize(t *testing.T) {
	x, y, w, h := pipSourceRectBounds(driver.Bounds{})
	if x != 0 || y != 0 || w != 1 || h != 1 {
		t.Fatalf("empty source rect = (%v,%v,%v,%v), want (0,0,1,1)", x, y, w, h)
	}
	x, y, w, h = pipSourceRectBounds(driver.Bounds{
		Origin: driver.Point{X: 12, Y: 34},
		Size:   driver.Size{Width: 300, Height: 200},
	})
	if x != 12 || y != 34 || w != 300 || h != 200 {
		t.Fatalf("non-empty source rect = (%v,%v,%v,%v)", x, y, w, h)
	}
	cw, ch := pipVideoCallContentSize(driver.Size{})
	if cw != 320 || ch != 180 {
		t.Fatalf("default content size = (%v,%v), want (320,180)", cw, ch)
	}
	cw, ch = pipVideoCallContentSize(driver.Size{Width: 270, Height: 480})
	if cw != 270 || ch != 480 {
		t.Fatalf("portrait content size = (%v,%v), want (270,480)", cw, ch)
	}
}

func TestPiPShouldDrawCustomFrame(t *testing.T) {
	// Playback custom PiP always draws when dirty.
	if !pipShouldDrawCustomFrame(false, false, false, true) {
		t.Fatal("playback custom PiP skipped draw")
	}
	// Video-call PiP primes once, skips idle foreground commits, and draws when starting/active.
	if !pipShouldDrawCustomFrame(true, false, false, false) {
		t.Fatal("video-call PiP skipped initial priming frame")
	}
	if pipShouldDrawCustomFrame(true, false, false, true) {
		t.Fatal("video-call PiP drew while idle in foreground after priming")
	}
	if !pipShouldDrawCustomFrame(true, false, true, true) {
		t.Fatal("video-call PiP skipped draw during transition")
	}
	if !pipShouldDrawCustomFrame(true, true, false, true) {
		t.Fatal("video-call PiP skipped draw while active")
	}
}
