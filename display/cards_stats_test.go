package display

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInfoCard(t *testing.T) {
	tt := ui.NewTester(func() {
		InfoCard("Title", "Body text", func() { ui.Text("Footer") })
	}, 400, 200)
	r := find(t, tt, "Title")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt, "InfoCard hover")
	find(t, tt, "Body text")
	find(t, tt, "Footer")
}

func TestMediaCard(t *testing.T) {
	tt := ui.NewTester(func() {
		MediaCard("Photo", "A useful caption", testBitmap())
	}, 400, 250)
	r := find(t, tt, "Photo")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt, "MediaCard zoom")
	find(t, tt, "A useful caption")
	panics(t, "MediaCard image", func() { ui.Render(func() { MediaCard("Photo", "Body", nil) }, 10, 10, 1) })
}

func TestStatCard(t *testing.T) {
	value := ui.NewSignal(1234.5)
	tt := ui.NewTester(func() { StatCard("Revenue", value.Get, 4.5) }, 400, 200)
	value.Set(2345.5)
	tt.Frame()
	settles(t, tt, "StatCard value")
	find(t, tt, "2,345.5")
	find(t, tt, "+4.5%")
}

func TestStat(t *testing.T) {
	value := ui.NewSignal(12.0)
	tt := ui.NewTester(func() { Stat("Users", value.Get) }, 300, 200)
	value.Set(42)
	tt.Frame()
	settles(t, tt, "Stat value")
	find(t, tt, "42")
}

func TestKPI(t *testing.T) {
	value := 12000.0
	tt := ui.NewTester(func() { KPI("Growth", value, 2.5) }, 400, 200)
	settles(t, tt, "KPI arrow")
	find(t, tt, "12,000")
	panics(t, "KPI delta", func() { ui.Render(func() { KPI("Growth", 1, math.NaN()) }, 10, 10, 1) })
}

func TestDelta(t *testing.T) {
	value := ui.NewSignal(1.5)
	tt := ui.NewTester(func() { Delta(value.Get) }, 300, 200)
	value.Set(-2)
	tt.Frame()
	settles(t, tt, "Delta value")
	find(t, tt, "-2.0")
}

func TestListItem(t *testing.T) {
	t.Run("clickable", func(t *testing.T) {
		clicks := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			el := ListItem("Inbox", "Three messages", ListItemOptions{Icon: "inbox", Clickable: true}, func() {
				ui.Text("Now")
			})
			el.OnClick(func() { clicks.Set(clicks.Get() + 1) })
		}, 500, 200)
		r := find(t, tt, "Inbox")
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		settles(t, tt, "ListItem hover")
		if err := tt.Click("Inbox"); err != nil {
			t.Fatal(err)
		}
		if clicks.Get() != 1 {
			t.Errorf("clicks %d", clicks.Get())
		}
	})
	t.Run("static", func(t *testing.T) {
		tt := ui.NewTester(func() {
			ListItem("Inbox", "Three messages", ListItemOptions{}, nil)
		}, 500, 200)
		r := find(t, tt, "Inbox")
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		settles(t, tt, "ListItem hover")
		before := baseline()
		if err := tt.Click("Inbox"); err != nil {
			t.Fatal(err)
		}
		if !appended(before) {
			t.Error("static row played a cue")
		}
	})
}

func TestDescriptionList(t *testing.T) {
	tt := ui.NewTester(func() {
		DescriptionList([]KeyValuePair{{Key: "Name", Value: "iotgo-mygo"}, {Key: "Kind", Value: "UI"}})
	}, 500, 200)
	settles(t, tt, "DescriptionList")
	find(t, tt, "Name")
	find(t, tt, "iotgo-mygo")
}

func TestKeyValue(t *testing.T) {
	value := ui.NewSignal("Old")
	tt := ui.NewTester(func() { KeyValue("Status", value.Get) }, 300, 200)
	value.Set("New")
	tt.Frame()
	settles(t, tt, "KeyValue")
	find(t, tt, "New")
}

func TestTimeline(t *testing.T) {
	tt := ui.NewTester(func() { Timeline([]string{"Created", "Shipped"}) }, 400, 200)
	settles(t, tt, "Timeline")
	find(t, tt, "Created")
	find(t, tt, "Shipped")
}

func TestActivity(t *testing.T) {
	tt := ui.NewTester(func() { Activity("Ada", "edited", "Spec", "now") }, 500, 200)
	settles(t, tt, "Activity")
	find(t, tt, "Ada")
	find(t, tt, "edited")
	find(t, tt, "Spec")
}

func TestRibbon(t *testing.T) {
	tt := ui.NewTester(func() {
		Ribbon("New", func() { ui.Box().Style(s.Width(120), s.Height(80)) })
	}, 300, 200)
	settles(t, tt, "Ribbon")
	find(t, tt, "New")
}

func TestIndicator(t *testing.T) {
	var accent, success s.Color
	color := s.Color{}
	tt := ui.NewTester(func() {
		accent, success = s.Palette.Accent, s.Palette.Success
		if color.A == 0 {
			color = accent
		}
		Indicator(color)
	}, 100, 100)
	tt.Frame()
	color = success
	tt.Frame()
	settles(t, tt, "Indicator color")
}

func TestIconView(t *testing.T) {
	name := "house"
	tt := ui.NewTester(func() { IconView(name, IconViewOptions{}) }, 100, 100)
	name = "settings"
	tt.Frame()
	settles(t, tt, "IconView swap")
	panics(t, "IconView size", func() { ui.Render(func() { IconView("house", IconViewOptions{Size: -1}) }, 10, 10, 1) })
}

func TestIconBox(t *testing.T) {
	var accent, success s.Color
	color := s.Color{}
	tt := ui.NewTester(func() {
		accent, success = s.Palette.Accent, s.Palette.Success
		if color.A == 0 {
			color = accent
		}
		IconBox("bell", IconBoxOptions{Color: color})
	}, 100, 100)
	tt.Frame()
	color = success
	tt.Frame()
	settles(t, tt, "IconBox tint")
}

func TestLogo(t *testing.T) {
	tt := ui.NewTester(func() { Logo("sparkles", "iotgo-mygo") }, 300, 200)
	settles(t, tt, "Logo turn")
	find(t, tt, "iotgo-mygo")
}

func TestPlaceholder(t *testing.T) {
	tt := ui.NewTester(func() { Placeholder("Drop files", 160, 80) }, 300, 200)
	r := find(t, tt, "Drop files")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt, "Placeholder hover")
	panics(t, "Placeholder size", func() { ui.Render(func() { Placeholder("Drop", 0, 10) }, 10, 10, 1) })
}
