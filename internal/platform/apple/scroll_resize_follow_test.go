package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScrollResizeFollowTracksShrinkingViewportToEnd(t *testing.T) {
	var f ScrollResizeFollow
	const contentH = 2000.0
	start := [2]float64{0, 0}
	targetSize := [2]float64{800, 456}

	// Viewport is still at 776 while animating down to 456; ScrollToEnd asks for 1544.
	applyTo, applied, active := f.ScrollTo(
		driver.Point{Y: 1544}, false,
		start, [2]float64{0, contentH - 776},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active || applied != 0 || applyTo != [2]float64{0, 1224} {
		t.Fatalf("initial ScrollTo = (%v, %d, %v), want ([0 1224], 0, true)", applyTo, applied, active)
	}

	// Intermediate animation frame at h=600: offset advances to 1400, applied stays deferred.
	applyTo, applied, active = f.Step(
		start, [2]float64{0, contentH - 600},
		true, [2]float64{800, 600}, targetSize,
	)
	if !active || applied != 0 || applyTo != [2]float64{0, 1400} {
		t.Fatalf("mid Step = (%v, %d, %v), want ([0 1400], 0, true)", applyTo, applied, active)
	}

	// Final animation frame: motion settled at h=456, offset lands at 1544 and flushes applied.
	applyTo, applied, active = f.Step(
		start, [2]float64{0, contentH - 456},
		false, targetSize, targetSize,
	)
	if active || applied != 1 || applyTo != [2]float64{0, 1544} {
		t.Fatalf("final Step = (%v, %d, %v), want ([0 1544], 1, false)", applyTo, applied, active)
	}
}

func TestScrollResizeFollowTracksHorizontalShrink(t *testing.T) {
	var f ScrollResizeFollow
	const contentW = 1500.0
	start := [2]float64{0, 0}
	targetSize := [2]float64{300, 400}

	applyTo, applied, active := f.ScrollTo(
		driver.Point{X: 1200}, false,
		start, [2]float64{contentW - 600, 0},
		true, [2]float64{600, 400}, targetSize,
	)
	if !active || applied != 0 || applyTo != [2]float64{900, 0} {
		t.Fatalf("initial horizontal ScrollTo = (%v, %d, %v), want ([900 0], 0, true)", applyTo, applied, active)
	}

	applyTo, applied, active = f.Step(
		start, [2]float64{contentW - 300, 0},
		false, targetSize, targetSize,
	)
	if active || applied != 1 || applyTo != [2]float64{1200, 0} {
		t.Fatalf("final horizontal Step = (%v, %d, %v), want ([1200 0], 1, false)", applyTo, applied, active)
	}
}

// A list at its end asks for a shift by what the keyboard is going to take from its viewport, or to give back.
func TestScrollResizeFollowByKeepsTheEndAsTheKeyboardMoves(t *testing.T) {
	const contentH = 2000.0
	start := [2]float64{0, 0}
	end := func(h float64) [2]float64 { return [2]float64{0, max(contentH-h, 0)} }
	size := func(h float64) [2]float64 { return [2]float64{800, h} }

	var f ScrollResizeFollow
	step := func(h, target float64, moving bool, want float64, wantApplied uint32) {
		t.Helper()
		applyTo, applied, active := f.Step(start, end(h), moving, size(h), size(target))
		if applyTo != [2]float64{0, want} || applied != wantApplied || active != (wantApplied == 0) || f.Relative() != active {
			t.Fatalf("at height %v of %v = (%v, %d, %v), relative %v, want ([0 %v], %d, %v)",
				h, target, applyTo, applied, active, f.Relative(), want, wantApplied, wantApplied == 0)
		}
	}
	if !f.FollowBy(driver.Point{Y: 320}, end(776), start, end(776), true, size(776), size(456)) {
		t.Fatal("the shift for a shrinking viewport is not followed")
	}
	step(776, 456, true, 1224, 0)
	step(600, 456, true, 1400, 0)

	// The keyboard turns back halfway, and the end goes back with it from where it is.
	if !f.FollowBy(driver.Point{Y: -320}, end(600), start, end(600), true, size(600), size(776)) {
		t.Fatal("the shift back for a growing viewport is not followed")
	}
	step(600, 776, true, 1400, 0)
	step(700, 776, true, 1300, 0)
	step(776, 776, false, 1224, 2)

	// A row arriving meanwhile moves the end on.
	grown := [2]float64{0, end(600)[1] + 50}
	if !f.FollowBy(driver.Point{Y: 320}, end(776), start, end(776), true, size(776), size(456)) ||
		!f.FollowBy(driver.Point{Y: 50}, end(600), start, grown, true, size(600), size(456)) {
		t.Fatal("the shift for a row arriving as the viewport shrinks is not followed")
	}
	if applyTo, _, _ := f.Step(start, grown, true, size(600), size(456)); applyTo != grown {
		t.Errorf("with a row more = %v, want %v", applyTo, grown)
	}
	if applyTo, applied, active := f.Step(start, [2]float64{0, 1594}, false, size(456), size(456)); applyTo != [2]float64{0, 1594} || applied != 2 || active {
		t.Errorf("with a row more, settled = (%v, %d, %v), want ([0 1594], 2, false)", applyTo, applied, active)
	}
}

// An app uncovers a row near the end by less than the keyboard takes: the shift lands as soon as the viewport has room for it.
func TestScrollResizeFollowByStopsShortOfTheEnd(t *testing.T) {
	start, large, small := [2]float64{0, 0}, [2]float64{800, 776}, [2]float64{800, 456}
	var f ScrollResizeFollow
	if !f.FollowBy(driver.Point{Y: 250}, [2]float64{0, 1224}, start, [2]float64{0, 1224}, true, large, small) {
		t.Fatal("the shift past the end of a shrinking viewport is not followed")
	}
	applyTo, applied, active := f.Step(start, [2]float64{0, 1400}, true, [2]float64{800, 600}, small)
	if applyTo != [2]float64{0, 1400} || applied != 0 || !active {
		t.Errorf("halfway = (%v, %d, %v), want ([0 1400], 0, true)", applyTo, applied, active)
	}
	applyTo, applied, active = f.Step(start, [2]float64{0, 1500}, true, [2]float64{800, 500}, small)
	if applyTo != [2]float64{0, 1474} || applied != 1 || active {
		t.Errorf("with room for the row = (%v, %d, %v), want ([0 1474], 1, false)", applyTo, applied, active)
	}
}

// Content that fits the grown viewport ends where it starts.
func TestScrollResizeFollowByOfShortContent(t *testing.T) {
	start, small, large := [2]float64{0, 0}, [2]float64{800, 400}, [2]float64{800, 700}
	var f ScrollResizeFollow
	if !f.FollowBy(driver.Point{Y: -100}, [2]float64{0, 100}, start, [2]float64{0, 100}, true, small, large) {
		t.Fatal("the shift to the start for a growing viewport is not followed")
	}
	applyTo, applied, active := f.Step(start, [2]float64{0, 40}, true, [2]float64{800, 460}, large)
	if applyTo != [2]float64{0, 40} || applied != 0 || !active {
		t.Errorf("halfway = (%v, %d, %v), want ([0 40], 0, true)", applyTo, applied, active)
	}
	applyTo, applied, active = f.Step(start, start, true, [2]float64{800, 500}, large)
	if applyTo != start || applied != 1 || active {
		t.Errorf("once it fits = (%v, %d, %v), want ([0 0], 1, false)", applyTo, applied, active)
	}
}

// A shift for rows above the viewport that changed size keeps the content in place only if it moves at once.
func TestScrollResizeFollowByLeavesOtherShiftsAlone(t *testing.T) {
	start, small, large := [2]float64{0, 0}, [2]float64{800, 456}, [2]float64{800, 776}
	for _, c := range []struct {
		name         string
		by           driver.Points
		at, end      float64
		moving       bool
		size, target [2]float64
	}{
		{"rows above grew as the viewport shrinks", 40, 500, 1224, true, large, small},
		{"rows above shrank as the viewport shrinks", -40, 500, 1224, true, large, small},
		{"rows above grew as the viewport grows", 40, 1500, 1544, true, small, large},
		{"rows above shrank as the viewport grows", -40, 1500, 1544, true, small, large},
		{"at rest", 320, 1224, 1224, false, large, large},
		{"moving without resizing", 320, 1224, 1224, true, large, large},
	} {
		var f ScrollResizeFollow
		if f.FollowBy(driver.Point{Y: c.by}, [2]float64{0, c.at}, start, [2]float64{0, c.end}, c.moving, c.size, c.target) || f.Active() {
			t.Errorf("%s: the shift goes along with the motion, want it at once", c.name)
		}
	}
}

func TestScrollResizeFollowPreservesOrderAcrossScrollByAndRetarget(t *testing.T) {
	var f ScrollResizeFollow
	start := [2]float64{0, 0}
	targetSize := [2]float64{800, 456}

	_, applied, active := f.ScrollTo(
		driver.Point{Y: 1544}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active || applied != 0 {
		t.Fatalf("initial ScrollTo = (%d, %v), want (0, true)", applied, active)
	}

	// Row measurement above viewport shifts content and target by +40 mid-animation.
	if !f.ScrollBy(driver.Point{Y: 40}) {
		t.Fatal("ScrollBy should be absorbed by active follow")
	}

	// Another ScrollToEnd arrives while still shrinking.
	applyTo, applied, active := f.ScrollTo(
		driver.Point{Y: 1620}, false,
		start, [2]float64{0, 1340},
		true, [2]float64{800, 700}, targetSize,
	)
	if !active || applied != 0 || applyTo != [2]float64{0, 1340} {
		t.Fatalf("second ScrollTo = (%v, %d, %v), want ([0 1340], 0, true)", applyTo, applied, active)
	}

	// Layout motion retargets to grow back to 776.
	applyTo, applied, active = f.Step(
		start, [2]float64{0, 1440},
		true, [2]float64{800, 600}, [2]float64{800, 776},
	)
	if active || applied != 3 || applyTo != [2]float64{0, 1440} {
		t.Fatalf("retarget to grow = (%v, %d, %v), want ([0 1440], 3, false)", applyTo, applied, active)
	}
}

func TestScrollResizeFollowStopsOnAnimatedInRangeOrCancel(t *testing.T) {
	start := [2]float64{0, 0}
	targetSize := [2]float64{800, 456}

	// Animated ScrollTo never defers.
	var f ScrollResizeFollow
	applyTo, applied, active := f.ScrollTo(
		driver.Point{Y: 1544}, true,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if active || applied != 1 || applyTo != [2]float64{0, 1224} {
		t.Fatalf("animated ScrollTo = (%v, %d, %v), want ([0 1224], 1, false)", applyTo, applied, active)
	}

	// In-range ScrollTo supersedes and flushes an active follow immediately.
	_, _, active = f.ScrollTo(
		driver.Point{Y: 1544}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active {
		t.Fatal("expected follow to activate")
	}
	applyTo, applied, active = f.ScrollTo(
		driver.Point{Y: 0}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if active || applied != 2 || applyTo != [2]float64{0, 0} {
		t.Fatalf("reset to top = (%v, %d, %v), want ([0 0], 2, false)", applyTo, applied, active)
	}

	// User drag cancel flushes deferred commands.
	_, _, active = f.ScrollTo(
		driver.Point{Y: 1544}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active {
		t.Fatal("expected follow to activate before cancel")
	}
	f.ScrollBy(driver.Point{Y: 20})
	if flushed := f.Cancel(); flushed != 2 {
		t.Fatalf("Cancel() = %d, want 2", flushed)
	}
	if flushed := f.Cancel(); flushed != 0 {
		t.Fatalf("second Cancel() = %d, want 0", flushed)
	}
}

func TestScrollResizeFollowCompletesEarlyWhenMidwayTargetFits(t *testing.T) {
	var f ScrollResizeFollow
	start := [2]float64{0, 0}
	targetSize := [2]float64{800, 456}

	_, _, active := f.ScrollTo(
		driver.Point{Y: 1350}, false,
		start, [2]float64{0, 1224},
		true, [2]float64{800, 776}, targetSize,
	)
	if !active {
		t.Fatal("expected follow to activate for 1350 > 1224")
	}

	// Still shrinking (h=600 -> 456), but end.Y=1400 already accommodates 1350.
	applyTo, applied, active := f.Step(
		start, [2]float64{0, 1400},
		true, [2]float64{800, 600}, targetSize,
	)
	if active || applied != 1 || applyTo != [2]float64{0, 1350} {
		t.Fatalf("early fit = (%v, %d, %v), want ([0 1350], 1, false)", applyTo, applied, active)
	}
}
