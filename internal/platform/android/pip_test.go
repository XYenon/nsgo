package android

import (
	"encoding/json"
	"math"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestPictureInPictureRuntimeEvents(t *testing.T) {
	for _, data := range []string{
		`{"state":{"supported":true,"possible":false,"error":"not ready"}}`,
		`{"state":{"supported":true,"possible":true,"active":true}}`,
		`{"state":{"supported":true,"possible":true,"transitioning":true,"active":false}}`,
		`{"action":"restore"}`,
		`{"action":"dismiss"}`,
		`{"action":"action","actionID":"mute"}`,
	} {
		event, ok := readPictureInPictureEvent(data)
		if !ok {
			t.Fatalf("rejected runtime event %s", data)
		}
		if event.Action == "" && !event.State.Supported {
			t.Fatalf("lost runtime state: %+v", event)
		}
	}
	if _, ok := readPictureInPictureEvent("{broken"); ok {
		t.Fatal("accepted a malformed runtime event")
	}
	var command struct{ Command, Token uint32 }
	if err := json.Unmarshal([]byte(pictureInPictureCommandJSON(driver.PictureInPictureRestored, 42)), &command); err != nil {
		t.Fatal(err)
	}
	if command.Command != driver.PictureInPictureRestored || command.Token != 42 {
		t.Fatalf("restoration command = %+v", command)
	}
}

// The runtime advertises video PiP in the fourth capability byte, with a bit no other capability there uses, and Protocol.java agrees with protocol.go.
func TestPictureInPictureCapabilityBit(t *testing.T) {
	testhost.RequireSource(t)
	protocol, err := os.ReadFile("java/dev/oneo/nsgo/Protocol.java")
	if err != nil {
		t.Fatal(err)
	}
	if m := regexp.MustCompile(`static final int CAP_VIDEO_PIP = (\d+);`).FindSubmatch(protocol); m == nil || string(m[1]) != strconv.Itoa(capVideoPiP) {
		t.Fatalf("Protocol.java's CAP_VIDEO_PIP is %q, protocol.go's capVideoPiP %d", m, capVideoPiP)
	}
	if capVideoPiP&(capExtendedSensors|capAuthSession) != 0 {
		t.Fatal("capVideoPiP shares a fourth-byte bit with another capability")
	}
	if m := regexp.MustCompile(`static final int CAP_CUSTOM_PIP = (\d+);`).FindSubmatch(protocol); m == nil || string(m[1]) != strconv.Itoa(capCustomPiP) {
		t.Fatalf("Protocol.java's CAP_CUSTOM_PIP is %q, protocol.go's capCustomPiP %d", m, capCustomPiP)
	}
	if capCustomPiP&(capClipboardWriteResult|capAccessibilityCurrent|capTreeOrder|capCanvasTextLanguage) != 0 {
		t.Fatal("capCustomPiP shares an eighth-byte bit with another capability")
	}
}

func TestWritePictureInPictureWireEncoding(t *testing.T) {
	var w writer
	writePictureInPicture(&w, &driver.PictureInPictureConfig{
		Size:          driver.Size{Width: 480, Height: 270},
		SourceRect:    driver.Bounds{Origin: driver.Point{X: 10, Y: 20}, Size: driver.Size{Width: 300, Height: 200}},
		Paused:        true,
		Automatically: true,
		Actions: []driver.PictureInPictureAction{
			{ID: "mute", Title: "Mute", Icon: "mic", Disabled: false},
			{ID: "hangup", Title: "Leave call", Icon: "hangup", Disabled: true},
		},
	})
	r := reader{buf: w.buf}
	f32 := func() float32 { return math.Float32frombits(r.u32()) }
	if f32() != 480 || f32() != 270 {
		t.Fatal("size mismatch")
	}
	if f32() != 10 || f32() != 20 || f32() != 300 || f32() != 200 {
		t.Fatal("source rect mismatch")
	}
	if flags := r.byte(); flags != 3 {
		t.Fatalf("flags = %d, want 3", flags)
	}
	if r.u64() != 0 || r.u64() != 0 {
		t.Fatal("position/duration mismatch")
	}
	if n := r.u32(); n != 2 {
		t.Fatalf("action count = %d, want 2", n)
	}
	if r.str() != "mute" || r.str() != "Mute" || r.str() != "mic" || r.byte() != 0 {
		t.Fatal("action 0 mismatch")
	}
	if r.str() != "hangup" || r.str() != "Leave call" || r.str() != "hangup" || r.byte() != 1 {
		t.Fatal("action 1 mismatch")
	}
	if len(r.buf) != 0 {
		t.Fatalf("trailing bytes: %d", len(r.buf))
	}
}
