package shell

import (
	"math"
	"runtime"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	tt := uitest.Open(t, f.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	f.SetSideExpanded(false)
	tt.Frame()
	still(tt)
	if !has(tt, "Navigation") {
		t.Fatalf("rail hid the sidebar: %q", tt.Texts())
	}
	hidden, _ := fixture(SidebarOptions{})
	hidden.SetSideExpanded(false)
	tt = uitest.Open(t, hidden.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	still(tt)
	if has(tt, "Navigation") {
		t.Fatalf("a folded sidebar with no rail still shows: %q", tt.Texts())
	}
	if !has(tt, "Document") {
		t.Fatalf("content vanished: %q", tt.Texts())
	}
	quiet(t, tt)
}

// TestFrameMaterialKeepsTheSidebarApart is why the sidebar reads as its own pane:
// over a material it paints nothing and the desktop shows beside the opaque
// content, and where there is no material it takes the theme's surface.
//
// 主题由宿主装好，期望色就直接取那一份：s.Palette.Surface 是 token，它的 R/G/B
// 全是 0，拿来和像素比永远对不上。
func TestFrameMaterialKeepsTheSidebarApart(t *testing.T) {
	for _, dark := range []bool{false, true} {
		base := theme.Base(dark)
		surface, border := base.Surface, base.Border
		f, _ := fixture(SidebarOptions{
			Theme:   func() *ui.Theme { return base },
			Side:    func() { ui.Spacer() },
			Content: func() { ui.Spacer() },
		})
		tt := uitest.Open(t, f.view, 820, 600)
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
		quiet(t, tt)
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

// TestFramePages checks an overlay page replaces the shell and lets it back.
// 旧写法靠数 Invalidate 的次数证明「重画了」；1.0 没有这个方法，页面本身在不在
// 无障碍树里才是能被证伪的事实，所以只断言文本。
func TestFramePages(t *testing.T) {
	f, w := fixture(SidebarOptions{})
	tt := uitest.Open(t, f.view, 820, 600)
	f.SetPage(func() { ui.Text("Dashboard") })
	tt.Frame()
	still(tt)
	if !has(tt, "Dashboard") || has(tt, "Navigation") || has(tt, "Document") {
		t.Fatalf("page %q did not replace the shell", tt.Texts())
	}
	if has(tt, "Resize sidebar") {
		t.Fatalf("an overlay page still offered the splitter: %q", tt.Texts())
	}
	f.SetPage(nil)
	tt.Frame()
	still(tt)
	if has(tt, "Dashboard") || !has(tt, "Navigation") || !has(tt, "Document") {
		t.Fatalf("restored page %q", tt.Texts())
	}
	if !f.SideExpanded() {
		t.Fatal("a page reset the sidebar state")
	}
	// 覆盖页不该顺手改掉窗口标题，host 那边也不该收到改名。
	if w.title != "" {
		t.Fatalf("a page renamed the window to %q", w.title)
	}
	quiet(t, tt)
}

// TestFrameThemeFollowsWhatItReads checks the host's theme is installed once and
// then only when what it reads changes: 1.0 asks a view to be built once, so
// being called every frame is neither expected nor needed.
func TestFrameThemeFollowsWhatItReads(t *testing.T) {
	dark := ui.NewSignal(false)
	installed := 0
	f, _ := fixture(SidebarOptions{
		Theme: func() *ui.Theme {
			installed++
			return theme.Base(dark.Get())
		},
	})
	tt := uitest.Open(t, f.view, 820, 600)
	if installed != 1 {
		t.Fatalf("the theme ran %d times for one frame", installed)
	}
	light := tt.Image().RGBAAt(500, 300)
	dark.Set(true)
	tt.Frame()
	if installed != 2 {
		t.Fatalf("a theme change ran it %d times", installed)
	}
	if got := tt.Image().RGBAAt(500, 300); got == light {
		t.Fatalf("the window kept the light theme at the content: %v", light)
	}
	// Asking again with nothing changed must not rebuild the theme.
	tt.Frame()
	if installed != 2 {
		t.Fatalf("an idle frame re-ran the theme %d times", installed)
	}
	quiet(t, tt)
}

// TestFrameThemeRepaintsAssembledColors checks a host that worked its colours out
// while building still changes face on a theme switch: theme.Palette reads the
// theme untracked and hands back plain colours, so only re-asking for the page
// carries the new theme through — c.SetTheme alone leaves that box the old surface.
//
// 重画次数也是断言的一部分：1.0 的视图只装配一轮，换主题重跑一次就够了，
// 每帧重跑既浪费又会被 quiet 之外的帧报出来（旧写法靠数 Invalidate 证明）。
func TestFrameThemeRepaintsAssembledColors(t *testing.T) {
	dark := ui.NewSignal(false)
	built, titled := 0, 0
	f, _ := fixture(SidebarOptions{
		Theme: func() *ui.Theme { return theme.Base(dark.Get()) },
		Content: func() {
			built++
			p := theme.Palette()
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(p.Card))
		},
		// 头部那一块浮在两栏之上，只能断言它重跑了：像素被内容盖住。
		ContentTitle: func() { titled++; ui.Text("Document") },
	})
	tt := uitest.Open(t, f.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if built != 1 || titled != 1 {
		t.Fatalf("one frame assembled the page %d times and the header %d times", built, titled)
	}
	surface := theme.Base(false).Surface
	if got := tt.Image().RGBAAt(500, 300); got.A != 255 || got.R != surface.R || got.G != surface.G || got.B != surface.B {
		t.Fatalf("the page built with the light surface %v, got %v", surface, got)
	}
	dark.Set(true)
	tt.Frame()
	want := theme.Base(true).Surface
	if got := tt.Image().RGBAAt(500, 300); got.A != 255 || got.R != want.R || got.G != want.G || got.B != want.B {
		t.Fatalf("the page kept the colour it assembled with: %v, want the dark surface %v", got, want)
	}
	if built != 2 || titled != 2 {
		t.Fatalf("a theme switch re-assembled the page %d times, the header %d times", built, titled)
	}
	// 主题没再变就不该接着重装：侧栏折叠动画与滚动位置都活在这一棵上。
	tt.Frame()
	still(tt)
	if built != 2 || titled != 2 {
		t.Fatalf("idle frames re-assembled the page %d times, the header %d times", built, titled)
	}
	quiet(t, tt)
}

func TestFrameToggle(t *testing.T) {
	shown, _ := fixture(SidebarOptions{ShowToggle: true, ToggleLabel: "Fold"})
	tt := uitest.Open(t, shown.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	before := baseline()
	click(t, tt, "Fold")
	if shown.SideExpanded() {
		t.Fatal("the toggle left the sidebar open")
	}
	// Folding the panel is a flip of one button, so it sounds like a flip.
	cues(t, before, sound.Toggle)
	hidden, _ := fixture(SidebarOptions{ToggleLabel: "Fold"})
	tt = uitest.Open(t, hidden.view, 820, 600)
	if has(tt, "Fold") {
		t.Fatal("ShowToggle false still drew the shell's toggle")
	}
	quiet(t, tt)
}

func TestFrameCaptionButtons(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("caption buttons are drawn only where the native ones are hidden")
	}
	f, w := fixture(SidebarOptions{})
	tt := uitest.Open(t, f.view, 820, 600)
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
	quiet(t, tt)
}

func TestFramePlainWindowTitle(t *testing.T) {
	f := WindowOptions{Title: "Settings", Content: func() { ui.Text("Document") }}.frame()
	w := &fakeWindow{}
	f.host = w
	tt := uitest.Open(t, f.view, 600, 400)
	if !has(tt, "Settings") {
		t.Fatalf("header title %q", tt.Texts())
	}
	if has(tt, "Resize sidebar") {
		t.Fatalf("a plain window drew a sidebar handle: %q", tt.Texts())
	}
	// 改名走 Frame.SetTitle：窗口不广播标题，所以头部那颗文本跟着 Frame 的信号走，
	// 同时把新名字同步给宿主。
	f.SetTitle("Renamed")
	tt.Frame()
	if !has(tt, "Renamed") {
		t.Fatalf("renamed window header %q", tt.Texts())
	}
	if w.title != "Renamed" {
		t.Fatalf("the host was told %q", w.title)
	}
	// A plain window insets its content below the header, and stops on request.
	if got := f.inset(48); got != 48 {
		t.Fatalf("plain inset %v", got)
	}
	f.behind = true
	if got := f.inset(48); got != 0 {
		t.Fatalf("behind-header inset %v", got)
	}
	quiet(t, tt)
}

// topOf 量一下页面第一行离窗口顶多远。头部高度在测试里取决于标题栏与字号，所以下面
// 不比硬数，只比三种壳是不是给了同一个数。
func topOf(t *testing.T, tt *ui.Tester, label string) float32 {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("%q 没画上: %q", label, tt.Texts())
	}
	return r.Y
}

// 内容让开浮起的头部是壳的事，与宿主用哪个壳、是不是整页替换无关：从前侧栏壳把这一
// 段交回宿主自己垫，忘垫的就占了顶部，重复垫的空出一大条。
func TestContentClearsTheHeaderWhicheverShell(t *testing.T) {
	plain, _ := fixture(SidebarOptions{})
	plain.options.Side = nil
	tt := uitest.Open(t, plain.view, 1180, 780)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	still(tt)
	want := topOf(t, tt, "Document")
	if want < 48 {
		t.Fatalf("plain window 的内容只让开 %v，没到头部那 48", want)
	}
	quiet(t, tt)

	side, _ := fixture(SidebarOptions{})
	tt = uitest.Open(t, side.view, 1180, 780)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	still(tt)
	if got := topOf(t, tt, "Document"); got != want {
		t.Errorf("侧栏壳把内容垫到 %v，plain 壳是 %v：同一个让位不该两种答案", got, want)
	}

	// 整页替换（SetPage）走的也是这一个数。
	side.SetPage(func() { ui.Text("Replaced") })
	tt.Frame()
	if got := topOf(t, tt, "Replaced"); got != want {
		t.Errorf("覆盖页把内容垫到 %v，要 %v", got, want)
	}
	quiet(t, tt)

	// 要整页高度得明说：说了才顶到窗口最上。
	behind, _ := fixture(SidebarOptions{ContentBehindHeader: true})
	tt = uitest.Open(t, behind.view, 1180, 780)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	still(tt)
	if got := topOf(t, tt, "Document"); got >= want {
		t.Errorf("ContentBehindHeader 之后内容仍在 %v，没让到窗口顶上", got)
	}
	quiet(t, tt)
}

// The header's title stands on the page's own margin, not on the sidebar's
// edge: a shell that left the gutter out drew the title over the divider.
func TestHeaderTitleSitsOnTheGutter(t *testing.T) {
	f, _ := fixture(SidebarOptions{
		ContentGutter: 40,
		ContentTitle:  func() { ui.Text("Greeting") },
	})
	tt := uitest.Open(t, f.view, 1180, 780)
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
	// 头部宽度是三条 memo 推出来的，侧栏拖宽时标题要跟着挪，否则这条边线就白对齐了。
	f.SetSideWidth(300)
	tt.Frame()
	if r, ok := tt.Find("Greeting"); !ok || r.X < 339 || r.X > 341 {
		t.Errorf("title x %v after widening the sidebar, want it on 300+40", r.X)
	}
	quiet(t, tt)
}

func TestHeaderClearsNativeControls(t *testing.T) {
	tt := uitest.Open(t, func() {
		if Header() < 48 {
			t.Errorf("header %v is below the floor", Header())
		}
		if leadInset() < 8 {
			t.Errorf("leading inset %v is below the floor", leadInset())
		}
		ui.Text("ok")
	}, 300, 200)
	if !tt.HasText("ok") {
		t.Fatalf("texts %q", tt.Texts())
	}
	quiet(t, tt)
}
