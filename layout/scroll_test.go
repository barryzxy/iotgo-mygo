package layout

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

const time2s = 2 * time.Second

func lines(c *ui.Context, n int) func() {
	return func() {
		for i := range n {
			ui.Text(c, fmt.Sprintf("Line %d", i)).Padding(4)
		}
	}
}

func TestScrollAreaEdges(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ScrollArea(c, ScrollAreaOptions{}, lines(c, 60)).Size(300, 200)
	}, 300, 200)
	tt.Advance(time2s)
	top, bottom := lum(tt.Image(), 290, 1), lum(tt.Image(), 290, 198)
	if bottom >= top {
		t.Fatal("no bottom shadow while content continues")
	}
	tt.Scroll(150, 100, 0, 200)
	tt.Advance(time2s)
	if lum(tt.Image(), 290, 1) >= top {
		t.Error("no top shadow once scrolled")
	}
}

// The plain wheel moves a sideways area along its axis.
func TestScrollAreaHorizontalWheel(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ScrollArea(c, ScrollAreaOptions{Horizontal: true}, func() {
			ui.Row(c).Children(lines(c, 60))
		}).Size(300, 200)
	}, 300, 200)
	tt.Advance(time2s)
	left, right := lum(tt.Image(), 1, 190), lum(tt.Image(), 290, 190)
	if right >= left {
		t.Fatal("no right shadow while content continues")
	}
	tt.Scroll(150, 190, 0, 200)
	tt.Advance(time2s)
	if lum(tt.Image(), 1, 190) >= left {
		t.Error("the wheel did not move the area sideways")
	}
}

func TestScrollerPages(t *testing.T) {
	forward := 0
	tt := ui.NewTester(func(c *ui.Context) {
		_, _, fwd := Scroller(c, func() {
			for i := range 12 {
				ui.Column(c).Size(90, 40).Children(func() { ui.Text(c, fmt.Sprintf("Tile %d", i)) })
			}
		})
		if fwd.Clicked() {
			forward++
		}
	}, 400, 100)
	taps := count(sound.Tap)
	if err := tt.Click("Scroll back"); err != nil {
		t.Fatal(err)
	}
	if count(sound.Tap) != taps {
		t.Error("disabled back arrow played a cue")
	}
	x5 := find(t, tt, "Tile 5").X
	if err := tt.Click("Scroll forward"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time2s)
	if count(sound.Tap) != taps+1 || forward != 1 {
		t.Errorf("forward arrow: %d cues, caller saw %d clicks", count(sound.Tap)-taps, forward)
	}
	if x := find(t, tt, "Tile 5").X; x > x5-200 {
		t.Errorf("Tile 5 moved from %v to %v, less than a page", x5, x)
	}
}

func TestStickyHeaderStays(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		StickyHeader(c, func() { ui.Text(c, "Head") }, lines(c, 60)).Size(300, 200)
	}, 300, 200)
	tt.Advance(time2s)
	y, below := find(t, tt, "Head").Y, find(t, tt, "Line 0")
	shade := lum(tt.Image(), 290, int(below.Y)+2)
	tt.Scroll(150, 150, 0, 300)
	tt.Advance(time2s)
	if find(t, tt, "Head").Y != y {
		t.Error("header moved with the scroll")
	}
	if lum(tt.Image(), 290, int(below.Y)+2) >= shade {
		t.Error("no header shadow once scrolled")
	}
}

func TestScrollAreaEdgeFollowsContent(t *testing.T) {
	n := 3
	tt := ui.NewTester(func(c *ui.Context) {
		ScrollArea(c, ScrollAreaOptions{}, lines(c, n)).Size(300, 200)
	}, 300, 200)
	tt.Advance(time2s)
	flat := lum(tt.Image(), 290, 198)
	n = 60
	tt.Frame()
	tt.Advance(time2s)
	if lum(tt.Image(), 290, 198) >= flat {
		t.Error("no bottom shadow once content overflows")
	}
}

// State lets a host keep the offset between frames, e.g. across routes.
func TestScrollAreaExternalState(t *testing.T) {
	var st ui.ScrollState
	area := func(c *ui.Context) {
		ScrollArea(c, ScrollAreaOptions{State: &st}, lines(c, 60)).Size(300, 200)
	}
	tt := ui.NewTester(area, 300, 200)
	tt.Scroll(150, 100, 0, 200)
	tt.Advance(time2s)
	if st.Y <= 0 {
		t.Fatalf("external state stayed at %v after scrolling", st.Y)
	}
	kept := find(t, tt, "Line 40").Y
	// A fresh frame reuses the state instead of its own local copy.
	tt2 := ui.NewTester(area, 300, 200)
	tt2.Advance(time2s)
	if got := find(t, tt2, "Line 40").Y; got != kept {
		t.Errorf("restored offset put Line 40 at %v, was %v", got, kept)
	}
}

// ScrollEdgeBar reserves Inset+Height and docks content.
func TestScrollEdgeBarExtentAndDock(t *testing.T) {
	var def, custom float32
	tt := ui.NewTester(func(c *ui.Context) {
		def = ScrollEdgeBarOptions{}.Extent(c)
		custom = ScrollEdgeBarOptions{Height: 60, Inset: 8}.Extent(c)
		ui.Box(c).Fill().Clip().Children(func() {
			ui.Box(c).Fill().Label("Under")
			ScrollEdgeBar(c, ScrollEdgeBarOptions{Bottom: true}, func() { ui.Text(c, "Down") })
			ScrollEdgeBar(c, ScrollEdgeBarOptions{}, func() { ui.Text(c, "Up") })
		})
	}, 300, 200)
	tt.Advance(time2s)
	if custom != 68 {
		t.Errorf("custom extent = %v, want Inset 8 + Height 60 = 68", custom)
	}
	if def <= 52 {
		t.Errorf("default extent = %v, want default height plus inset", def)
	}
	if find(t, tt, "Up").Y >= find(t, tt, "Down").Y {
		t.Error("top bar not docked above the bottom bar")
	}
}
