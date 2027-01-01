//go:build darwin && !(ios && nsgowatch) && !nsgoandroidhost && !nsgotui

package camera

import (
	"errors"
	"runtime"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

func TestAppleCMTimeDuration(t *testing.T) {
	ct := cmTime{Value: 3000, Timescale: 600, Flags: 1}
	if got := ct.duration(); got != 5*time.Second {
		t.Fatalf("cmTime.duration() = %v, want 5s", got)
	}
	invalid := cmTime{Value: 100, Timescale: 600, Flags: 0}
	if got := invalid.duration(); got != 0 {
		t.Fatalf("invalid cmTime.duration() = %v, want 0", got)
	}
}

func TestApplePlatformSupportedAndFrameworkLoad(t *testing.T) {
	if isAppleTV() {
		if Supported(nil) {
			t.Fatal("Supported(nil) = true on tvOS, want false")
		}
		return
	}
	if !Supported(nil) {
		t.Fatal("Supported(nil) = false on macOS/iOS, want true")
	}
}

func TestAppleUndeclaredUsageReturnsDenied(t *testing.T) {
	if isAppleTV() {
		t.Skip("tvOS has no camera")
	}
	if privacy.DeclaresUsage("NSCameraUsageDescription") {
		if privacy.Status(driver.PermissionCamera) != driver.PermissionGranted {
			// Devices must return ErrDenied immediately without triggering a TCC prompt.
			doneCh := make(chan error, 1)
			Devices(nil, func(_ []Device, err error) {
				doneCh <- err
			})
			select {
			case err := <-doneCh:
				if !errors.Is(err, ErrDenied) {
					t.Fatalf("Devices(nil) without camera permission = %v, want ErrDenied", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("Devices(nil) timed out")
			}
		}
		t.Skip("responsible process declares NSCameraUsageDescription")
	}
	// Without NSCameraUsageDescription, Devices and Frames must return ErrDenied
	// cleanly instead of aborting via TCC.
	doneCh := make(chan error, 1)
	Devices(nil, func(_ []Device, err error) {
		doneCh <- err
	})
	select {
	case err := <-doneCh:
		if !errors.Is(err, ErrDenied) {
			t.Fatalf("Devices(nil) without NSCameraUsageDescription = %v, want ErrDenied", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Devices(nil) timed out")
	}

	frameErrCh := make(chan error, 1)
	stop := Frames(nil, Options{}, func(Frame) {}, func(err error) {
		frameErrCh <- err
	})
	defer stop()
	select {
	case err := <-frameErrCh:
		if !errors.Is(err, ErrDenied) {
			t.Fatalf("Frames(nil) without NSCameraUsageDescription = %v, want ErrDenied", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Frames(nil) timed out")
	}
}

func TestEnableAppleMultitaskingCamera(t *testing.T) {
	if enableAppleMultitaskingCamera(0) {
		t.Fatal("nil session enabled multitasking camera")
	}
	var supported, enabled bool
	cls, err := objc.RegisterClass("NsgoTestMultitaskingCaptureSession", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("isMultitaskingCameraAccessSupported"), Fn: func(objc.ID, objc.SEL) bool { return supported }},
		{Cmd: sel("setMultitaskingCameraAccessEnabled:"), Fn: func(_ objc.ID, _ objc.SEL, v bool) { enabled = v }},
	})
	if err != nil {
		cls = objc.GetClass("NsgoTestMultitaskingCaptureSession")
	}
	sess := objc.ID(cls).Send(sel("new"))
	defer sess.Send(selRelease)

	supported = false
	if enableAppleMultitaskingCamera(sess) || enabled {
		t.Fatalf("unsupported session enabled multitasking: enabled=%v", enabled)
	}
	supported = true
	got := enableAppleMultitaskingCamera(sess)
	want := runtime.GOOS == "ios"
	if got != want || enabled != want {
		t.Fatalf("supported session: got=%v enabled=%v, want %v", got, enabled, want)
	}
}
