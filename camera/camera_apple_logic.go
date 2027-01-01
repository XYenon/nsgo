package camera

// This file builds on every system so Apple camera interruption and startup
// rules can be tested on any host without Apple frameworks.

// appleCameraInterruptionIsTemporary reports whether
// AVCaptureSessionWasInterruptedNotification is a recoverable pause whose
// capture session should stay alive for AVCaptureSessionInterruptionEndedNotification.
// On iOS/iPadOS, AVFoundation preserves startRunning() across interruptions
// (backgrounding, Picture in Picture without multitasking camera, another app,
// Split View, or thermal pressure) and resumes automatically once cleared.
func appleCameraInterruptionIsTemporary(isIOS bool) bool {
	return isIOS
}

// appleCameraStartFailed reports whether a capture session failed to start
// immediately after startRunning. On iOS, calling startRunning while already
// interrupted (for example in the background) keeps the start request pending
// with isInterrupted == true rather than failing.
func appleCameraStartFailed(running, interrupted, isIOS bool) bool {
	return !running && !(isIOS && interrupted)
}
