package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// With NM_FRAMES set, saves the settings panel on a phone and on an iPad:
// the categories left the sidebar and became a sheet under the button.
func TestPhoneSettingsFrames(t *testing.T) {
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
			settle := func() {
				tt.Advance(time.Second)
				for i := 0; i < 30; i++ {
					tt.Advance(16 * time.Millisecond)
					tt.Frame()
				}
			}
			settle()
			a.settingsView.open = true
			settle()
			save := func(name string) {
				f, err := os.Create(filepath.Join(dir, "phone-"+sc.name+"-"+name+"-"+appearance+".png"))
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				if err := png.Encode(f, tt.Image()); err != nil {
					t.Fatal(err)
				}
			}
			save("settings")
			if a.phone(float32(sc.w)) {
				if err := tt.Click("设置分类"); err == nil {
					settle()
					save("settings-nav")
				}
			}
		}
	}
}
