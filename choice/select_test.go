package choice

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestSelectValue(t *testing.T) {
	type port struct {
		n    int
		name string
	}
	ports := []port{{1, "Serial"}, {2, "Parallel"}}
	picked, seen := ports[0], []port{}
	tt := ui.NewTester(func(c *ui.Context) {
		Select(c, "Port", SelectOptions[port]{
			Items: ports, Selected: &picked, Text: func(p port) string { return p.name },
			Changed: func(p port) { seen = append(seen, p) },
		})
	}, 300, 260)
	before := baseline()
	click(t, tt, "Port")
	settles(t, tt, "Select popup")
	click(t, tt, "Parallel")
	if picked.n != 2 || len(seen) != 1 || seen[0].n != 2 {
		t.Fatalf("picked %+v seen %+v", picked, seen)
	}
	cues(t, before, sound.Select)
}

func TestSelectSearchValues(t *testing.T) {
	sizes, size := []int{10, 20, 200}, 10
	tt := ui.NewTester(func(c *ui.Context) {
		Select(c, "Size", SelectOptions[int]{
			Items: sizes, Selected: &size, Search: true,
			Text: func(n int) string { return fmt.Sprintf("%d px", n) },
		})
	}, 300, 300)
	click(t, tt, "Size")
	tt.Type("200")
	tt.Advance(2 * time.Second)
	click(t, tt, "200 px")
	if size != 200 {
		t.Fatalf("size %d", size)
	}
	if tt.HasText("10 px") {
		t.Errorf("the filter left unmatches in: %q", tt.Texts())
	}
}

func TestSelectPanics(t *testing.T) {
	panics(t, "no Text for ints", func() {
		n := 1
		ui.Render(func(c *ui.Context) {
			Select(c, "Size", SelectOptions[int]{Items: []int{1, 2}, Selected: &n})
		}, 50, 50, 1)
	})
	panics(t, "repeated items", func() {
		s := "A"
		ui.Render(func(c *ui.Context) {
			Select(c, "x", SelectOptions[string]{Items: []string{"A", "A"}, Selected: &s})
		}, 50, 50, 1)
	})
}
