package app

import (
	"github.com/egoist/mygo/ui"
)

// navDrawer draws the sidebar over the page on a phone, from the left edge,
// under a shade that the press outside it shuts. It is built only while it
// shows or is on its way: the app's scrolling and what is open live in its
// state, so it comes back as it was.
func (a *app) navDrawer(c *ui.Context, foreground float32, w float32) {
	if foreground == 0 {
		// Now Playing has the window, and its own way back.
		return
	}
	to := b2f(a.navOpen)
	// Over the window's edges too, under the cutout and the home
	// indicator: it shuts the page, not only what the insets leave.
	top, _, bottom, left := c.SafeArea()
	shade := ui.Box(c.Key("nav-shade")).Absolute().Top(-top).Left(-left).Right(-left).Bottom(-bottom)
	var k float32
	if a.motion == motionOff {
		k = to
	} else {
		k = shade.AnimateTo("nav-drawer", to, motionPane)
	}
	if k <= 0.001 {
		shade.Invisible()
		if a.navOpen {
			// Opened this frame: it comes on the next.
			c.After(0)
		}
		return
	}
	// A press on the page beside it shuts it, as a sheet's backdrop does.
	shade.Background(ui.RGBA(0, 0, 0, 0.32)).Opacity(clamp01(k * 1.4))
	if a.navOpen && shade.Clicked() {
		a.navOpen = false
	}
	shade.Children(func() {
		dw := navDrawerWidth(w)
		ui.Column(c.Key("nav-drawer")).Absolute().Top(-top).Left(-left-dw*(1-k)).Bottom(-bottom).Width(dw).
			Padding(top, 0, bottom, 0).Background(a.pal.bg).Children(func() {
			a.sidebar(c, foreground)
		})
	})
}
