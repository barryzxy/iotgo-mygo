package navigation

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var heads = []string{"Intro", "Setup", "Usage", "Notes"}

// 正文是一个较高的部分，带有独特的标记文本。
func body() func(i int) {
	return func(i int) { ui.Box().Style(s.Height(260)).Children(func() { ui.Textf("Body %d", i) }) }
}

func TestReading(t *testing.T) {
	tops := []float32{0, 300, 600, 900}
	for _, c := range []struct {
		y, max float32
		want   int
	}{{0, 1000, 0}, {295, 1000, 1}, {650, 1000, 2}, {1000, 1000, 3}} {
		if got := reading(tops, c.y, c.max); got != c.want {
			t.Errorf("reading at %v = %d, want %d", c.y, got, c.want)
		}
	}
	if got := reading([]float32{0, 0, 0}, 0, 0); got != 0 {
		t.Errorf("unmeasured reads %d", got)
	}
}

func TestTOC(t *testing.T) {
	tt := uitest.Open(t, func() { TOC("Guide", heads, body(), TOCOptions{}).Style(s.Height(300)) }, 700, 320)
	settles(t, tt, "TOC")
	top := find(t, tt, "Body 0").Y
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	settles(t, tt, "jump")
	if y := find(t, tt, "Body 2").Y; y < top-1 || y > top+40 {
		t.Errorf("Usage's body at %v, the top at %v", y, top)
	}
	cues(t, before, sound.Tap)
	title := find(t, tt, "On this page")
	r := find(t, tt, "Body 0")
	tt.Scroll(ui.Point{X: r.X + 20, Y: 150}, 0, 5000)
	settles(t, tt, "to the end")
	img, accent := tt.Image(), ui.LightTheme().Accent
	lit := -1
	for y := int(title.Y + title.H); y < 320; y++ {
		if p := img.RGBAAt(int(title.X)+1, y); p.R == accent.R && p.G == accent.G && p.B == accent.B {
			lit = y
			break
		}
	}
	last, ok := tt.AccessByRole(ui.RoleButton, heads[len(heads)-1])
	if b := last.Bounds; !ok || lit < int(b.Y) || lit >= int(b.Y+b.H) {
		t.Errorf("at the end the marker is at %d, the last heading at %v to %v", lit, b.Y, b.Y+b.H)
	}
}

func TestAnchorNav(t *testing.T) {
	tt := uitest.Open(t, func() { AnchorNav("Guide", heads, body()).Style(s.Height(300)) }, 600, 320)
	settles(t, tt, "AnchorNav")
	top := find(t, tt, "Body 0").Y
	before := baseline()
	click(t, tt, "Notes")
	settles(t, tt, "jump")
	if y := find(t, tt, "Body 3").Y; y > top+120 {
		t.Errorf("Notes' body at %v, the top at %v", y, top)
	}
	cues(t, before, sound.Tap)
}

func TestMenus(t *testing.T) {
	gs := []LinkGroup{{"Product", []string{"Pricing", "Changelog"}}, {"Company", []string{"About", "Careers"}}}
	picked, open := [2]int{-1, -1}, false
	tm := uitest.Open(t, func() { MegaMenu("Explore", gs, &picked, &open) }, 700, 400)
	before := baseline()
	click(t, tm, "Explore")
	if !open || !tm.HasText("Company") {
		t.Fatalf("open %v, %q", open, tm.Texts())
	}
	tm.Key(0, ui.KeyEscape)
	tm.Advance(time.Second)
	if open {
		t.Errorf("Escape left it open: %v", open)
	}
	click(t, tm, "Explore")
	click(t, tm, "Careers")
	tm.Advance(time.Second)
	if picked != [2]int{1, 1} || open || tm.HasText("Careers") {
		t.Errorf("picked %v, open %v", picked, open)
	}
	cues(t, before, sound.Open, sound.Open, sound.Tap)
	quiet(t, tm)

	picked = [2]int{-1, -1}
	opened := -1
	ts := uitest.Open(t, func() { MenuStrip("Menu", gs, &picked, &opened) }, 700, 400)
	before = baseline()
	click(t, ts, "Company")
	if opened != 1 {
		t.Errorf("strip open %d", opened)
	}
	click(t, ts, "About")
	ts.Advance(time.Second)
	if picked != [2]int{1, 0} || opened != -1 || ts.HasText("About") {
		t.Errorf("strip picked %v, open %d", picked, opened)
	}
	cues(t, before, sound.Open, sound.Tap)
	quiet(t, ts)

	link, shown := -1, false
	td := uitest.Open(t, func() { NavDropdown("Docs", []string{"Guides", "API"}, &link, &shown) }, 500, 300)
	before = baseline()
	click(t, td, "Docs")
	click(t, td, "API")
	if link != 1 || shown {
		t.Errorf("dropdown picked %d, open %v", link, shown)
	}
	cues(t, before, sound.Open, sound.Tap)
	quiet(t, td)
	panics(t, "bad pick", func() { render(func() { p, o := [2]int{0, 5}, false; MegaMenu("x", gs, &p, &o) }) })
	panics(t, "bad open menu", func() { render(func() { p, o := [2]int{-1, -1}, 2; MenuStrip("x", gs, &p, &o) }) })
}
func TestCommander(t *testing.T) {
	commands := []string{"Open file", "Save file", "Save all", "Close tab"}
	chosen := -1
	tt := uitest.Open(t, func() { Commander("Commands", commands, &chosen, CommanderOptions{}) }, 500, 400)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("save")
	tt.Frame()
	if tt.HasText("Open file") || !tt.HasText("Save all") {
		t.Fatalf("filter %q", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosen != 2 {
		t.Errorf("chose %d", chosen)
	}
	cues(t, before, sound.Select)
	tt.Command("selectAll")
	tt.Type("zzz")
	tt.Frame()
	if !tt.HasText("No matches") {
		t.Errorf("empty %q", tt.Texts())
	}
	quiet(t, tt)
}

func TestCommanderParkedPointer(t *testing.T) {
	commands := []string{"Open file", "Save file", "Save all"}
	chosen := -1
	tt := uitest.Open(t, func() { Commander("Commands", commands, &chosen, CommanderOptions{}) }, 500, 400)
	r := find(t, tt, "Open file")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosen != 1 {
		t.Errorf("a parked pointer kept the highlight: chose %d", chosen)
	}
	quiet(t, tt)
}

func TestCommanderOneHighlight(t *testing.T) {
	commands := []string{"Open file", "Save file", "Save all"}
	chosen := -1
	tt := uitest.Open(t, func() { Commander("Commands", commands, &chosen, CommanderOptions{}) }, 500, 400)
	settles(t, tt, "Commander")
	r := find(t, tt, "Save all")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt, "hover")
	img, bg := tt.Image(), ui.LightTheme().Background
	var lit []string
	for _, cmd := range commands {
		r := find(t, tt, cmd)
		if p := img.RGBAAt(int(r.X)+3, int(r.Y+r.H/2)); p.R != bg.R || p.G != bg.G || p.B != bg.B {
			lit = append(lit, cmd)
		}
	}
	if len(lit) != 1 || lit[0] != "Save all" {
		t.Errorf("highlighted %q", lit)
	}
	quiet(t, tt)
}
