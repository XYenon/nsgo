package core

import "testing"

func TestContentInsetTracksResizedChildWithScrollbar(t *testing.T) {
	var height *Signal[Points]
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		height = NewSignal(cx, Points(80))
		return Scroll{TestID: "scroll", Bar: fillTestBar{}, Style: Style{Height: Pt(100)},
			Behavior: ScrollBehavior{ContentInset: Edges{Top: 30}}, Children: []Node{
				View{StyleFunc: func() Style { return Style{Height: Pt(height.Get())} }},
			}}
	})
	h.commit()
	sc := h.find("scroll").scroll
	if got := sc.sentFitted.Height; got != 80 {
		t.Fatalf("initial content height = %v, want 80", got)
	}
	for _, want := range []Points{90, 75, 40} {
		height.Set(want)
		h.commit()
		if got := sc.sentFitted.Height; got != max(want, 70) {
			t.Fatalf("child height %v: sent %v, want %v", want, got, max(want, 70))
		}
	}
}

// Content that does not fit above a scroll view's bottom inset scrolls until its padding and border end there, with the platform's bar or the app's.
func TestContentInsetKeepsTheEndBorderClear(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style Style
		bar   bool
		want  Points
	}{
		{"plain", Style{}, false, 58}, {"plain, own bar", Style{}, true, 58},
		{"border", Style{BorderWidth: 5}, false, 68}, {"border, own bar", Style{BorderWidth: 5}, true, 68},
		{"uneven", Style{Borders: Edges{Top: 1, Bottom: 9}}, false, 68}, {"uneven, own bar", Style{Borders: Edges{Top: 1, Bottom: 9}}, true, 68},
		{"padding", Style{Padding: All(8)}, false, 74}, {"padding, own bar", Style{Padding: All(8)}, true, 74},
		{"both", Style{BorderWidth: 5, Padding: All(8)}, false, 84}, {"both, own bar", Style{BorderWidth: 5, Padding: All(8)}, true, 84},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.style.Width, tc.style.Height = Pt(200), Pt(100)
			h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
				if tc.bar {
					cx.SetScrollbars(fillTestBar{})
				}
				return View{Style: Style{Width: Pt(300), Height: Pt(300), AlignItems: AlignStart}, Children: []Node{
					Scroll{TestID: "scroll", Style: tc.style, Behavior: ScrollBehavior{ContentInset: Edges{Bottom: 45}},
						Children: []Node{View{Style: Style{Width: Pt(20), Height: Pt(58)}}}},
				}}
			})
			h.commit()
			h.commit()
			n := h.find("scroll")
			if got := n.fittedContent(&n.scroll.config); got.Height != tc.want {
				t.Errorf("height %v, want %v", got.Height, tc.want)
			}
		})
	}
}
