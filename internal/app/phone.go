package app

// A phone is too narrow for the sidebar beside the page: 200 points of it
// would leave the page 190, where a row of two covers needs 300. Under
// phoneW the sidebar leaves its column and comes over the page instead,
// opened by the button that stands in the page's top bar, and the page
// takes the window.
//
// A phone on its side is 852 wide and still 393 tall: its width alone says
// it is not one, and the sidebar comes back into a window whose own
// contents, the search field and eight rows and the card at its foot, do
// not fit in 393 points: they press into one another, and the last of them
// lies over the others. So the shorter side decides, read once a frame from
// the window itself (phoneNow). A phone is under phoneSide either way; so
// is an iPad in Split View beside another app, which is as narrow as a
// phone and takes the same layout. An iPad showing an app of its own is 744
// at its narrowest, and keeps the sidebar.
const (
	phoneW    = 720 // a window narrower than this has no room for the sidebar
	phoneSide = 500 // a window one of whose sides is shorter than this is a phone's
)

// phone reports whether a window w wide shows the phone's layout: one
// narrower than a tablet's, or the window last drawn, which a phone on its
// side is.
func (a *app) phone(w float32) bool { return w < phoneW || a.phoneNow }

// phoneWindow reads whether the window w wide and h tall is a phone's, as
// the frame begins.
func phoneWindow(w, h float32) bool { return min(w, h) < phoneSide || w < phoneW }

// sideWidth is the sidebar's width in a window w wide: what the listener
// dragged it to, or its own, narrowed to leave the page its room. On a
// phone it has no column, and the drawer over the page is as wide as the
// page, so the page is the window.
func (a *app) sideWidth(w float32) float32 {
	if a.phone(w) {
		return 0
	}
	sw := float32(a.settings.SidebarWidth)
	if sw <= 0 {
		sw = sidebarWidth
	}
	most := max(sidebarMin, min(sidebarMax, w-pageMin))
	return min(max(sw, sidebarMin), most)
}

// navDrawerWidth is how wide the sidebar comes over the page on a phone:
// all but a strip of the page at its right, which tells the page is under
// it, and never wider than a tablet's sidebar.
func navDrawerWidth(w float32) float32 {
	return min(max(w-56, sidebarMin), 340)
}
