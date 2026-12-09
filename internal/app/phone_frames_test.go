package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The iPhone and iPad sizes the phone layout is looked at in: an iPhone 15
// at 393 by 852, an iPad Pro at 1024 by 1366, and an iPad in Split View,
// which is as narrow as a phone and as tall as the screen.
var phoneScreens = []struct {
	name string
	w, h int
	top  float32 // the cutout, or the status bar
	foot float32 // the home indicator
}{
	{"iphone", 393, 852, 59, 34},
	{"ipad", 1024, 1366, 24, 20},
	{"ipad-split", 507, 1366, 24, 20},
	{"iphone-landscape", 852, 393, 0, 21},
}

// With NM_FRAMES set, saves the phone's pages at the sizes a phone and an
// iPad are, with their safe areas, for looking at them.
func TestPhoneFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("set NM_FRAMES to a directory to save frames")
	}
	for _, sc := range phoneScreens {
		for _, dark := range []bool{false, true} {
			appearance := "light"
			if dark {
				appearance = "dark"
			}
			a := newTestApp()
			accentHome(a)
			tt := ui.NewTester(a.view, sc.w, sc.h)
			tt.SetDark(dark)
			tt.SetInsets(sc.top, 0, sc.foot, 0)
			save := func(name string) {
				tt.Advance(time.Second)
				for i := 0; i < 30; i++ {
					tt.Advance(16 * time.Millisecond)
					tt.Frame()
				}
				f, err := os.Create(filepath.Join(dir, "phone-"+sc.name+"-"+name+"-"+appearance+".png"))
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				if err := png.Encode(f, tt.Image()); err != nil {
					t.Fatal(err)
				}
			}
			save("home")
			// The sidebar, come over the page.
			if err := tt.Click("浏览"); err == nil {
				save("nav")
			}
		}
	}
}

// With NM_FRAMES set, saves Now Playing on a phone, which must fill the
// screen and leave the player's bar out of it.
func TestPhoneNowPlayingFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("set NM_FRAMES to a directory to save frames")
	}
	for _, sc := range phoneScreens {
		a := newTestApp()
		accentHome(a)
		a.pl.Cue([]netease.Track{{ID: 1, Name: "起风了", Artists: []netease.Artist{{Name: "买辣椒也用券"}}, Album: netease.Album{Name: "起风了"}, Duration: 325000}})
		tt := ui.NewTester(a.view, sc.w, sc.h)
		tt.SetInsets(sc.top, 0, sc.foot, 0)
		tt.Advance(time.Second)
		tt.Frame()
		a.nowPlaying = true
		// Opening is an animation: each frame has to be drawn for it to
		// walk from the player's bar to the whole window.
		tt.Advance(time.Second)
		for i := 0; i < 60; i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		f, err := os.Create(filepath.Join(dir, "phone-"+sc.name+"-nowplaying.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
		// The wall, which a phone must lay out to its own width: its covers
		// three across, its song under the tabs, nothing past the screen.
		if err := tt.Click("选歌"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		for i := 0; i < 60; i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		w, err := os.Create(filepath.Join(dir, "phone-"+sc.name+"-wall.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(w, tt.Image()); err != nil {
			t.Fatal(err)
		}
		w.Close()
	}
}
