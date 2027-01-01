//go:build android || nsgoandroidhost

package android

import "github.com/nsgo-dev/nsgo/internal/driver"

// A runtime built before native video or custom PiP cannot answer those
// sessions. Report unavailable instead of leaving the app waiting for a state
// that will never arrive.
func (s *surface) reportUnsupportedPiP(surface uint32, b *driver.MountBatch) {
	videoOK := s.videoPiP.Load()
	customOK := s.customPiP.Load()
	if videoOK && customOK {
		return
	}
	for _, item := range b.Items {
		switch item.Kind {
		case driver.ItemVideo:
			if !videoOK && item.Video().PictureInPicture {
				s.dispatchTo(surface, driver.Event{Kind: driver.EventNative, ID: item.ID, Text: driver.PictureInPictureEventName,
					Data: &driver.PictureInPictureEvent{}})
			}
		case driver.ItemPictureInPicture:
			if !customOK {
				s.dispatchTo(surface, driver.Event{Kind: driver.EventNative, ID: item.ID, Text: driver.PictureInPictureEventName,
					Data: &driver.PictureInPictureEvent{}})
			}
		case driver.ItemPictureInPictureCommand:
			if !videoOK && !customOK {
				s.dispatchTo(surface, driver.Event{Kind: driver.EventNative, ID: item.ID, Text: driver.PictureInPictureEventName,
					Data: &driver.PictureInPictureEvent{}})
			}
		}
	}
}

func (s *surface) dispatchPictureInPictureEvent(surface uint32, id driver.NodeID, name, data string) {
	e := s.target(surface)
	if e == nil {
		return
	}
	if event, ok := readPictureInPictureEvent(data); ok {
		e.Dispatch(driver.Event{Kind: driver.EventNative, ID: id, Text: name, Data: event})
	}
}
