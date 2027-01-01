package nsgotest

import (
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// PictureInPictureConfig records a custom Picture in Picture session.
type PictureInPictureConfig struct {
	Size          core.Size
	SourceRect    core.Bounds
	Paused        bool
	Duration      time.Duration // zero is a live stream
	Position      time.Duration
	Automatically bool
	VideoCall     bool
	Actions       []core.PictureInPictureAction
}

func pictureInPictureConfig(c driver.PictureInPictureConfig) PictureInPictureConfig {
	return PictureInPictureConfig{
		Size:          c.Size,
		SourceRect:    c.SourceRect,
		Paused:        c.Paused,
		Duration:      c.Duration,
		Position:      c.Position,
		Automatically: c.Automatically,
		VideoCall:     c.VideoCall,
		Actions:       slices.Clone(c.Actions),
	}
}
