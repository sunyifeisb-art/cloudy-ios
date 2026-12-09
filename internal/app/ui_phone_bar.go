package app

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// phoneBarHeight is the player along the foot of a phone: one row, as tall
// as a bar of an app.
const phoneBarHeight = 64

// phoneBar is the player along the foot of a phone: one row, with what
// plays, the transport and one way into the queue. The progress is a
// hairline along its top edge, which a finger drags.
func (a *app) phoneBar(c *ui.Context, tr *netease.Track, foreground, cover float32, muted, faint, track ui.Color, floats, liquid bool, glassH float32) {
	p := a.pal
	pl := a.pl
	h := a.barH(c)
	bar := ui.Row(c.Key("phone-bar")).Absolute().Left(0).Right(0).Bottom(0).Height(h).
		Gap(10).AlignItems(ui.Center).Opacity(foreground)
	switch {
	case floats:
		bar.Bottom(glassBarFoot).Left(glassBarSide).Right(glassBarSide).Height(glassH).
			Radius(glassH/2).Padding(0, 16, 0, glassBarInset).Shadow(0, 6, 24, -6, ui.RGBA(0, 0, 0, 0.3))
		if liquid {
			bar.Material(a.barMaterial(p.dark))
		} else {
			a.plainPane(bar, false)
		}
	default:
		// Over the foot of the page: content under it frosts its edge.
		edge := ui.Box(c.Key("bottom-edge")).Absolute().Left(0).Right(0).Bottom(0).Height(h).
			Material(glass.ScrollEdge{Hard: true, Bottom: true, Background: p.bg})
		edge.Opacity(edgeShown(edge, a.underBottom))
		bar.Padding(0, 16, 0, 16).Background(p.bg)
	}
	a.barBox = bar.LayoutBounds()
	bar.Children(func() {
		if tr == nil {
			ui.Box(c).Size(44, 44).Radius(cover).Background(p.hover).Center().Children(func() {
				ui.Icon(c, iconNote).Size(18, 18).TextColor(faint)
			})
			ui.Text(c, "未在播放").FontSize(14).TextColor(muted).Grow(1).MinWidth(0).SingleLine()
			return
		}
		// What plays opens Now Playing, as its cover does on a window.
		if iconButton(c.Key("prev"), iconPrev, 22, p.text, "上一首").Clicked() {
			pl.Prev()
		}
		info := ui.ButtonBase(c.Key("info")).Grow(1).Basis(0).Gap(10).AlignItems(ui.Center).FocusRing(false).MinWidth(0).Label("打开正在播放")
		info.Children(func() {
			ui.Box(c).Size(44, 44).Shrink(0).Children(func() {
				a.cover(c, tr.Album.PicURL, 100, 44, cover)
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, tr.Name).FontSize(14).FontWeight(600).SingleLine()
				a.artistLinks(c, tr, muted, p.text).FontSize(12).SingleLine()
			})
		})
		if info.Clicked() {
			a.nowPlaying = true
		}
		play := playButton(c.Key("play"), pl.Playing(), 30, p.text)
		a.playSpot = play.LayoutBounds()
		if play.Clicked() {
			pl.TogglePlay()
		}
		if iconButton(c.Key("next"), iconNext, 22, p.text, "下一首").Clicked() {
			pl.Next()
		}
		a.queueButton(c, p.text.Alpha(0.75), 20)
		// The progress, a hairline along the bar's top edge that a finger
		// drags: 16 points of room to catch it, as tall as none shows.
		if tr != nil && !a.nowPlaying {
			ui.Box(c.Key("phone-scrub")).Absolute().Left(0).Right(0).Top(-12).Height(16).Children(func() {
				a.scrubber(c.Key("bar-scrub"), &a.barScrub, track, p.text.Alpha(0.75), 16, p.accent).Fill()
			})
		}
	})
}
