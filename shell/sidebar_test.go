package shell

import (
	"math"
	"runtime"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestFrameNativeOptions(t *testing.T) {
	f := newFrame(SidebarOptions{Title: "Example", StateKey: "main"})
	o := f.nativeOptions()
	if o.Title != "Example" || o.StateKey != "main" {
		t.Fatalf("options %v", o)
	}
	if o.Width != 1180 || o.Height != 780 || o.MinWidth != 880 || o.MinHeight != 580 {
		t.Fatalf("window size %dx%d over %dx%d", o.Width, o.Height, o.MinWidth, o.MinHeight)
	}
	if o.TitleBarStyle != mygo.TitleBarHidden || o.TrafficLightPosition == nil {
		t.Fatalf("title bar %v at %v", o.TitleBarStyle, o.TrafficLightPosition)
	}
	want := runtime.GOOS == "windows"
	if o.HideWindowButtons != want || o.Transparent != (runtime.GOOS == "darwin") {
		t.Fatalf("chrome flags %v", o)
	}
	if o.Content == nil {
		t.Fatal("no content view")
	}
	w := newFrame(SidebarOptions{Width: 640, Height: 400, MinWidth: 520, MinHeight: 320})
	if got := w.nativeOptions(); got.Width != 640 || got.Height != 400 || got.MinWidth != 520 {
		t.Fatalf("given size %dx%d over min %d", got.Width, got.Height, got.MinWidth)
	}
	// A floor above the asked size wins, as the window must stay usable.
	wide := newFrame(SidebarOptions{Width: 400, MinWidth: 700})
	if got := wide.nativeOptions(); got.Width != 700 {
		t.Fatalf("size %d stayed under the minimum", got.Width)
	}
	plain := WindowOptions{}.frame()
	if o := plain.nativeOptions(); o.Width != 760 || o.Height != 560 || o.MinWidth != 360 || o.MinHeight != 300 {
		t.Fatalf("plain defaults %v", o)
	}
}

func TestFrameRailKeepsSidebar(t *testing.T) {
	f, _ := fixture(SidebarOptions{SideRailWidth: 48})
	tt := ui.NewTester(f.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	f.SetSideExpanded(false)
	tt.Frame()
	still(tt)
	if !has(tt, "Navigation") {
		t.Fatalf("rail hid the sidebar: %q", tt.Texts())
	}
	hidden, _ := fixture(SidebarOptions{})
	hidden.SetSideExpanded(false)
	tt = ui.NewTester(hidden.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	still(tt)
	if has(tt, "Navigation") {
		t.Fatalf("a folded sidebar with no rail still shows: %q", tt.Texts())
	}
	if !has(tt, "Document") {
		t.Fatalf("content vanished: %q", tt.Texts())
	}
}

// TestFrameMaterialKeepsTheSidebarApart is why the sidebar reads as its own pane:
// over a material it paints nothing and the desktop shows beside the opaque
// content, and where there is no material it takes the theme's surface.
func TestFrameMaterialKeepsTheSidebarApart(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var surface ui.Color
		var border ui.Color
		f, _ := fixture(SidebarOptions{
			Side:    func(c *ui.Context) { surface = c.Theme().Surface; border = c.Theme().Border; ui.Spacer(c) },
			Content: func(c *ui.Context) { ui.Spacer(c) },
		})
		tt := ui.NewTester(f.view, 820, 600)
		tt.SetDark(dark)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		for _, vibrant := range []bool{false, true} {
			tt.SetVibrancy(vibrant)
			still(tt)
			for _, y := range []int{4, 300, 596} {
				pixel := tt.Image().RGBAAt(100, y)
				if vibrant {
					if pixel.A != 0 {
						t.Fatalf("material at y=%d painted %v over it, want the sidebar clear", y, pixel)
					}
					continue
				}
				if pixel.A != 255 || pixel.R != surface.R || pixel.G != surface.G || pixel.B != surface.B {
					t.Fatalf("no material at y=%d: the sidebar is %v, want the theme surface %v", y, pixel, surface)
				}
			}
			if got := tt.Image().RGBAAt(500, 300); got.A != 255 {
				t.Fatalf("material %v left the content see-through: %v", vibrant, got)
			}
			if got := tt.Image().RGBAAt(0, 300); !vibrant && (got.R != surface.R || got.G != surface.G || got.B != surface.B) {
				t.Fatalf("a line sits at the window's edge instead of the pane's: %v", got)
			}
			// The line belongs between the panes, one DIP into the content column.
			if edge := tt.Image().RGBAAt(232, 300); edge.A != 255 || edge.R != border.R || edge.G != border.G || edge.B != border.B {
				t.Fatalf("material %v: the panes meet at %v, want the theme border %v", vibrant, edge, border)
			}
		}
	}
}

func TestFrameWidthBounds(t *testing.T) {
	f, _ := fixture(SidebarOptions{SideWidth: 232, SideMinWidth: 160, SideMaxWidth: 300})
	f.SetSideWidth(float32(math.NaN()))
	if got := f.SideWidth(); got != 232 {
		t.Fatalf("NaN changed the width to %v", got)
	}
	f.SetSideWidth(float32(math.Inf(1)))
	if got := f.SideWidth(); got != 232 {
		t.Fatalf("infinity changed the width to %v", got)
	}
	f.SetSideWidth(900)
	if got := f.SideWidth(); got != 300 {
		t.Fatalf("width %v stayed above the maximum", got)
	}
	f.SetSideWidth(20)
	if got := f.SideWidth(); got != 160 {
		t.Fatalf("width %v stayed below the minimum", got)
	}
	// A narrow window keeps the resize handle reachable, without discarding
	// the width the caller asked for.
	if got := f.sideWidth(200, 1); got > 197 {
		t.Fatalf("sidebar %v leaves no room for the handle", got)
	}
	if got := f.SideWidth(); got != 160 {
		t.Fatalf("clipping changed the chosen width to %v", got)
	}
}

func TestFramePages(t *testing.T) {
	f, w := fixture(SidebarOptions{})
	tt := ui.NewTester(f.view, 820, 600)
	before := w.invalidations
	f.SetPage(func(c *ui.Context) { ui.Text(c, "Dashboard") })
	tt.Frame()
	still(tt)
	if !has(tt, "Dashboard") || has(tt, "Navigation") || has(tt, "Document") {
		t.Fatalf("page %q did not replace the shell", tt.Texts())
	}
	f.SetPage(nil)
	tt.Frame()
	still(tt)
	if has(tt, "Dashboard") || !has(tt, "Navigation") || !has(tt, "Document") {
		t.Fatalf("restored page %q", tt.Texts())
	}
	if w.invalidations != before+2 {
		t.Fatalf("pages invalidated %d times", w.invalidations-before)
	}
	if !f.SideExpanded() {
		t.Fatal("a page reset the sidebar state")
	}
}

func TestFrameThemeRunsEveryFrame(t *testing.T) {
	installed, seen := 0, 0
	base := theme.Base(false)
	f, _ := fixture(SidebarOptions{
		Theme: func(c *ui.Context) *ui.Theme {
			installed++
			return base
		},
		Content: func(c *ui.Context) {
			if c.Theme() == base {
				seen++
			}
			ui.Text(c, "Document")
		},
	})
	tt := ui.NewTester(f.view, 820, 600)
	tt.Frame()
	tt.Frame()
	if installed < 3 || seen < 2 {
		t.Fatalf("theme ran %d times, content saw it %d times", installed, seen)
	}
}

func TestFrameToggle(t *testing.T) {
	shown, _ := fixture(SidebarOptions{ShowToggle: true, ToggleLabel: "Fold"})
	tt := ui.NewTester(shown.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	before := baseline()
	click(t, tt, "Fold")
	if shown.SideExpanded() {
		t.Fatal("the toggle left the sidebar open")
	}
	// Folding the panel is a flip of one button, so it sounds like a flip.
	cues(t, before, sound.Toggle)
	hidden, _ := fixture(SidebarOptions{ToggleLabel: "Fold"})
	tt = ui.NewTester(hidden.view, 820, 600)
	if has(tt, "Fold") {
		t.Fatal("ShowToggle false still drew the shell's toggle")
	}
}

func TestFrameCaptionButtons(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("caption buttons are drawn only where the native ones are hidden")
	}
	f, w := fixture(SidebarOptions{})
	tt := ui.NewTester(f.view, 820, 600)
	before := baseline()
	click(t, tt, "Minimize")
	click(t, tt, "Maximize")
	click(t, tt, "Close")
	// Each key sounds once: a plain press, a flip, and the window going away.
	cues(t, before, sound.Tap, sound.Toggle, sound.Close)
	if w.minimized != 1 || w.toggles != 1 || w.closed != 1 {
		t.Fatalf("caption calls %d/%d/%d", w.minimized, w.toggles, w.closed)
	}
	tt.Frame()
	if !has(tt, "Restore") {
		t.Fatalf("maximized caption %q", tt.Texts())
	}
}

func TestFramePlainWindowTitle(t *testing.T) {
	f := WindowOptions{Title: "Settings", Content: func(c *ui.Context) { ui.Text(c, "Document") }}.frame()
	w := &fakeWindow{}
	f.host = w
	tt := ui.NewTester(f.view, 600, 400)
	if !has(tt, "Example") {
		t.Fatalf("header title %q", tt.Texts())
	}
	if has(tt, "Resize sidebar") {
		t.Fatalf("a plain window drew a sidebar handle: %q", tt.Texts())
	}
	w.title = "Renamed"
	tt.Frame()
	if !has(tt, "Renamed") {
		t.Fatalf("renamed window header %q", tt.Texts())
	}
	// A plain window insets its content below the header, and stops on request.
	if got := f.inset(48); got != 48 {
		t.Fatalf("plain inset %v", got)
	}
	f.behind = true
	if got := f.inset(48); got != 0 {
		t.Fatalf("behind-header inset %v", got)
	}
}

// The header's title stands on the page's own margin, not on the sidebar's
// edge: a shell that left the gutter out drew the title over the divider.
func TestHeaderTitleSitsOnTheGutter(t *testing.T) {
	f, _ := fixture(SidebarOptions{
		ContentGutter: 40,
		ContentTitle:  func(c *ui.Context) { ui.Text(c, "Greeting") },
	})
	tt := ui.NewTester(f.view, 1180, 780)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	still(tt)
	r, ok := tt.Find("Greeting")
	if !ok {
		t.Fatalf("title missing: %q", tt.Texts())
	}
	if want := float32(232 + 40); r.X < want-1 || r.X > want+1 {
		t.Errorf("title x %v, want it on the gutter at %v", r.X, want)
	}
}

func TestHeaderClearsNativeControls(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		if Header(c) < 48 {
			t.Errorf("header %v is below the floor", Header(c))
		}
		if leadInset(c) < 8 {
			t.Errorf("leading inset %v is below the floor", leadInset(c))
		}
		ui.Text(c, "ok")
	}, 300, 200)
	if !tt.HasText("ok") {
		t.Fatalf("texts %q", tt.Texts())
	}
}
