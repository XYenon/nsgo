package camera

import "testing"

func TestAppleCameraInterruptionPolicy(t *testing.T) {
	if !appleCameraInterruptionIsTemporary(true) {
		t.Fatal("iOS AVCaptureSession interruption should be temporary")
	}
	if appleCameraInterruptionIsTemporary(false) {
		t.Fatal("macOS AVCaptureSession interruption should remain fatal")
	}
	if appleCameraStartFailed(true, false, true) {
		t.Fatal("running session marked as failed")
	}
	if appleCameraStartFailed(false, true, true) {
		t.Fatal("iOS session interrupted at start should stay alive until interruption ends")
	}
	if !appleCameraStartFailed(false, false, true) {
		t.Fatal("non-running non-interrupted iOS session should fail")
	}
	if !appleCameraStartFailed(false, true, false) {
		t.Fatal("non-running macOS session should fail")
	}
}
