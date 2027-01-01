package driver

import (
	"slices"
	"time"
)

// PictureInPictureAction describes a control button displayed in a native
// Picture in Picture window (such as an Android RemoteAction).
type PictureInPictureAction struct {
	ID       string
	Title    string
	Icon     string
	Disabled bool
}

// PictureInPictureConfig describes a custom-content session, whose view
// is a detached layout root. Video sessions use VideoConfig instead.
type PictureInPictureConfig struct {
	Size          Size
	SourceRect    Bounds
	Paused        bool
	Duration      time.Duration // zero is a live stream
	Position      time.Duration
	Automatically bool
	VideoCall     bool
	Actions       []PictureInPictureAction
}

// Equal reports whether c and other carry the same configuration.
func (c PictureInPictureConfig) Equal(other PictureInPictureConfig) bool {
	return c.Size == other.Size &&
		c.SourceRect == other.SourceRect &&
		c.Paused == other.Paused &&
		c.Duration == other.Duration &&
		c.Position == other.Position &&
		c.Automatically == other.Automatically &&
		c.VideoCall == other.VideoCall &&
		slices.Equal(c.Actions, other.Actions)
}

// PictureInPictureState is the native session's state. Possible says
// whether the platform can start it now; Transitioning is true while the
// system is entering PiP before Active is confirmed. Unsupported is distinct
// from failure.
type PictureInPictureState struct {
	Supported, Possible, Transitioning, Active bool
	Error                                      string
	FrameInterval                              time.Duration
}

// PictureInPictureEvent uses EventNative, independent of EventMask's
// fixed-size input bits. Action is empty for state updates.
type PictureInPictureEvent struct {
	State    PictureInPictureState
	Action   string // restore, dismiss, play, pause, skip, action
	ActionID string // custom action ID when Action == "action"
	Time     time.Duration
	Token    uint32
}

const PictureInPictureEventName = "nsgo:picture-in-picture"

const (
	PictureInPictureStart uint32 = iota + 1
	PictureInPictureStop
	PictureInPictureRestored
	PictureInPictureDismiss
)
