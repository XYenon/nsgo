package android

import (
	"encoding/json"
	"strconv"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func pictureInPictureCommandJSON(command, token uint32) string {
	var b []byte
	b = append(b, `{"command":`...)
	b = strconv.AppendUint(b, uint64(command), 10)
	b = append(b, `,"token":`...)
	b = strconv.AppendUint(b, uint64(token), 10)
	b = append(b, '}')
	return string(b)
}

func readPictureInPictureEvent(data string) (*driver.PictureInPictureEvent, bool) {
	var event driver.PictureInPictureEvent
	err := json.Unmarshal([]byte(data), &event)
	return &event, err == nil
}

func writePictureInPicture(w *writer, c *driver.PictureInPictureConfig) {
	w.points(c.Size.Width)
	w.points(c.Size.Height)
	w.bounds(c.SourceRect)
	w.flags(c.Paused, c.Automatically)
	w.u64(uint64(c.Position.Milliseconds()))
	w.u64(uint64(c.Duration.Milliseconds()))
	w.u32(uint32(len(c.Actions)))
	for _, a := range c.Actions {
		w.str(a.ID)
		w.str(a.Title)
		w.str(a.Icon)
		w.flags(a.Disabled)
	}
}
