package app

import "testing"

// A phone width leaves the page the whole window: the sidebar, which would
// take 200 of its 390 points, comes over it instead.
func TestPhoneKeepsTheSidebarOffThePage(t *testing.T) {
	a := newTestApp()
	if got := a.sideWidth(390); got != 0 {
		t.Fatalf("a sidebar takes %g of a 390-wide window, want none", got)
	}
	if got := a.sideWidth(1024); got != sidebarWidth {
		t.Fatalf("an iPad's sidebar is %g wide, want %g", got, float32(sidebarWidth))
	}
	if got := a.sideWidth(1180); got != sidebarWidth {
		t.Fatalf("a window's sidebar is %g wide, want %g", got, float32(sidebarWidth))
	}
}

// A phone pads its pages by 16 points, a window by 40: two covers fit
// beside each other on a phone's page, and none is cut in half.
func TestPhonePadsItsPagesNarrowly(t *testing.T) {
	a := newTestApp()
	if got := a.pad(390); got != pagePadPhone {
		t.Fatalf("a phone pads its pages by %g, want %g", got, float32(pagePadPhone))
	}
	if got := a.pad(1180); got != pagePad {
		t.Fatalf("a window pads its pages by %g, want %g", got, float32(pagePad))
	}
}

// The player is one row along the foot of a phone, and the wider bar with
// its progress and its tools along the foot of a window.
func TestPhonePlayerIsOneRow(t *testing.T) {
	a := newTestApp()
	if got := a.barHeight(390); got != phoneBarHeight {
		t.Errorf("a phone's player is %g tall, want %g", got, float32(phoneBarHeight))
	}
	if got := a.barHeight(1180); got != playerBarHeight {
		t.Errorf("a window's player is %g tall, want %g", got, float32(playerBarHeight))
	}
}
