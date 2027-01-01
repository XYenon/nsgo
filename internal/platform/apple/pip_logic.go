package apple

import "github.com/nsgo-dev/nsgo/internal/driver"

// This file builds on every system so iOS Picture in Picture transition,
// dismiss, source-rect, and idle-draw rules can be tested on any host.

// pipStopEmitsDismiss reports whether an AVKit didStop callback represents a
// user-initiated close (X) rather than an expand/restore, programmatic stop,
// close teardown, or a failed/cancelled start.
func pipStopEmitsDismiss(wasActive, restoring, stopping, closing bool) bool {
	return wasActive && !restoring && !stopping && !closing
}

// pipSourceRectBounds returns the frame for activeVideoCallSourceView, falling
// back to a 1x1 anchor when the caller has not provided a non-empty rect.
func pipSourceRectBounds(r driver.Bounds) (x, y, w, h float64) {
	if r.Size.Width > 0 && r.Size.Height > 0 {
		return float64(r.Origin.X), float64(r.Origin.Y), float64(r.Size.Width), float64(r.Size.Height)
	}
	return 0, 0, 1, 1
}

// pipVideoCallContentSize returns the preferredContentSize for
// AVPictureInPictureVideoCallViewController.
func pipVideoCallContentSize(s driver.Size) (w, h float64) {
	if s.Width > 0 && s.Height > 0 {
		return float64(s.Width), float64(s.Height)
	}
	return 320, 180
}

// pipShouldDrawCustomFrame skips redundant foreground rasterization in
// video-call mode once an initial frame has primed the display layer, while
// drawing continuously during transition and active PiP.
func pipShouldDrawCustomFrame(videoCall, active, starting, hasInitialFrame bool) bool {
	return !videoCall || active || starting || !hasInitialFrame
}
