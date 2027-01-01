package android

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestNsgoViewAreaAtAllowsSelectableLinkPressDown verifies that NsgoView.areaAt
// only treats EVENT_PRESS_DOWN as blocking text selection when the view is not
// a selectable TextNode, so links with press-down handlers still allow
// long-press selection.
func TestNsgoViewAreaAtAllowsSelectableLinkPressDown(t *testing.T) {
	testhost.RequireSource(t)
	src, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	java := string(src)
	if !strings.Contains(java, "(!textCanSelect && (n.has(Protocol.EVENT_PRESS) || n.has(Protocol.EVENT_PRESS_DOWN)))") {
		t.Error("NsgoView.areaAt must gate EVENT_PRESS_DOWN on !textCanSelect so selectable link TextNodes allow long-press selection")
	}
}

// TestNsgoViewTouchesTakenCancelsSelectLater verifies that when a scroll view
// takes or brakes a touch (e.g. stopping a decelerating fling), NsgoView
// cancels any pending text-selection long-press timer even if no Go touch
// listener is active.
func TestNsgoViewTouchesTakenCancelsSelectLater(t *testing.T) {
	testhost.RequireSource(t)
	src, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	java := string(src)
	const sig = "private void touchesTaken() {"
	start := strings.Index(java, sig)
	if start < 0 {
		t.Fatalf("missing %q in NsgoView.java", sig)
	}
	body := java[start:]
	retIdx := strings.Index(body, "if (!touching || blockingNative) return;")
	cancelIdx := strings.Index(body, "removeCallbacks(selectLater);")
	if cancelIdx < 0 || (retIdx >= 0 && cancelIdx > retIdx) {
		t.Error("NsgoView.touchesTaken must cancel selectLater before returning when !touching")
	}
}
