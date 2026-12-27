//go:build ios && !tvos && nsgotest

package ios

import (
	"math"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// A list at its end stays there as the keyboard opens and closes: the shift the core sends ahead of the new frame goes along with the frame's motion, and only where it ends is reported, as the core adds the shift to any offset reported before.
func TestScrollByToTheEndFollowsTheMotionResizingTheView(t *testing.T) {
	onMainSync(func() {
		if classView == 0 {
			loadUIKit()
		}
		const width, tall, short, content, row = 300, 500, 230, 2000, 60
		scrolls := make(chan driver.Event, 64)
		eng := engine.Start(idlePlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
			Event: func(_ uint32, e driver.Event) {
				if e.Kind == driver.EventScroll {
					scrolls <- e
				}
			},
		})
		defer eng.Close()
		s := newSurface(nil, Options{})
		s.engine = eng
		s.native = objc.ID(classView).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, width, tall))
		defer s.native.Send(selRelease)
		defer s.dropLink()

		frame := func(height driver.Points) driver.Bounds {
			return driver.Bounds{Size: driver.Size{Width: width, Height: height}}
		}
		style, config := driver.DefaultViewStyle, driver.ScrollConfig{ZoomScale: 1}
		s.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
			{Kind: driver.ItemFrame, ID: 1, Frame: frame(tall)},
			{Kind: driver.ItemViewStyle, ID: 1, ViewStyle: &style},
			{Kind: driver.ItemCreate, ID: 2, View: driver.KindScroll},
			{Kind: driver.ItemInsert, ID: 2, Parent: 1},
			{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &style},
			{Kind: driver.ItemEvents, ID: 2, Events: driver.EventMask(1 << driver.EventScroll)},
			{Kind: driver.ItemScrollConfig, ID: 2, Payload: &config},
			{Kind: driver.ItemScrollContent, ID: 2, Size: driver.Size{Width: width, Height: content}},
			{Kind: driver.ItemFrame, ID: 2, Frame: frame(tall)},
			{Kind: driver.ItemScrollTo, ID: 2, Point: driver.Point{Y: content - tall}},
		}})
		v := s.views[2]
		defer s.delete(s.views[1], false)
		defer s.delete(v, false)
		offset := func() float64 { return objc.Send[apple.CGPoint](v.native, selContentOffset).Y }
		next := func(what string) driver.Event {
			t.Helper()
			select {
			case e := <-scrolls:
				return e
			case <-time.After(2 * time.Second):
				t.Fatalf("%s: no scroll reported", what)
				return driver.Event{}
			}
		}
		if e := next("scrolled to the end"); offset() != content-tall || e.Count != 1 {
			t.Fatalf("scrolled to %v, reported %v with %d applied, want %v and 1", offset(), e.Point.Y, e.Count, content-tall)
		}

		tr := driver.LayoutTransition{Curve: driver.LayoutLinear, Duration: 200 * time.Millisecond}
		// The core sends the shift before content that shrinks and after content that grows.
		for i, c := range []struct {
			name            string
			items           []driver.MountItem
			content, height driver.Points
		}{
			{"the keyboard opens", []driver.MountItem{
				{Kind: driver.ItemScrollBy, ID: 2, Point: driver.Point{Y: tall - short}},
			}, content, short},
			{"the keyboard closes", []driver.MountItem{
				{Kind: driver.ItemScrollBy, ID: 2, Point: driver.Point{Y: short - tall}},
			}, content, tall},
			{"the keyboard opens as a row goes", []driver.MountItem{
				{Kind: driver.ItemScrollBy, ID: 2, Point: driver.Point{Y: tall - short - row}},
				{Kind: driver.ItemScrollContent, ID: 2, Size: driver.Size{Width: width, Height: content - row}},
			}, content - row, short},
			{"the keyboard closes as a row comes", []driver.MountItem{
				{Kind: driver.ItemScrollContent, ID: 2, Size: driver.Size{Width: width, Height: content}},
				{Kind: driver.ItemScrollBy, ID: 2, Point: driver.Point{Y: short - tall + row}},
			}, content, tall},
		} {
			before, applied, final := offset(), v.sc.applied, float64(c.content-c.height)
			s.apply(&driver.MountBatch{
				Root:  1,
				Items: append(c.items, driver.MountItem{Kind: driver.ItemFrame, ID: 2, Frame: frame(c.height), Payload: &tr}),
			})
			s.stopTicking() // the steps below stand for the frames
			for _, at := range []time.Duration{0, 50 * time.Millisecond, 100 * time.Millisecond, 150 * time.Millisecond} {
				if at > 0 {
					now := s.clock() + at
					apple.WithoutAnimation(func() {
						s.stepMotions(now, false)
						s.pullBackResizedScrolls()
					})
				}
				end := float64(c.content) - objc.Send[apple.CGRect](v.native, selBounds).Size.Height
				if want := min(max(before, final), end); math.Abs(offset()-want) > 0.5 {
					t.Errorf("%s: %v in, the offset is %v, want %v at the end %v", c.name, at, offset(), want, end)
				}
				if v.sc.applied != applied {
					t.Errorf("%s: %v in, the scroll counts as applied", c.name, at)
				}
			}
			now := s.clock() + time.Second
			apple.WithoutAnimation(func() {
				s.stepMotions(now, false)
				s.pullBackResizedScrolls()
			})
			if offset() != final || v.sc.applied != applied+1 {
				t.Errorf("%s: ended at %v with %d applied, want %v and %d", c.name, offset(), v.sc.applied, final, applied+1)
			}
			if e := next(c.name); float64(e.Point.Y) != final || e.Count != uint32(i)+2 {
				t.Errorf("%s: first reported %v with %d applied, want %v with %d", c.name, e.Point.Y, e.Count, final, i+2)
			}
		}
	})
}
