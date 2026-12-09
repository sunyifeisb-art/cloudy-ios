package app

import "github.com/egoist/mygo/ui"

// pagePad is the room the pages keep along their sides. A phone's is
// narrower: 40 points each side leave a 390-point screen 310 for covers,
// where two of them and the room between don't fit.
const (
	pagePad      = 40
	pagePadPhone = 16
)

// pad returns the room a page keeps along its sides at window width w.
func (a *app) pad(w float32) float32 {
	if a.phone(w) {
		return pagePadPhone
	}
	return pagePad
}

// padNow is pad for the window as it stands, for the builders of a page
// that have its context and not its width.
func (a *app) padNow(c *ui.Context) float32 {
	w, _ := c.Size()
	return a.pad(w)
}
