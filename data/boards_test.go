package data

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// drag moves the pointer from a to b, pressed.
func drag(tt *ui.Tester, a, b ui.Rect, dy float32) {
	x0, y0 := a.X+a.W/2, a.Y+a.H/2
	x1, y1 := b.X+b.W/2, b.Y+b.H/2+dy
	tt.PressButton(ui.Point{X: x0, Y: y0}, 0, 1)
	for i := 1; i <= 8; i++ {
		tt.MoveTo(ui.Point{X: x0 + (x1-x0)*float32(i)/8, Y: y0 + (y1-y0)*float32(i)/8})
		tt.Advance(16 * time.Millisecond)
	}
	tt.ReleaseButton(ui.Point{X: x1, Y: y1}, 0)
	tt.Frame()
}

func TestKanban(t *testing.T) {
	lanes := []Lane{{"To do", []string{"A", "B"}}, {"Done", []string{"C"}}}
	// A move writes the host's lanes in place, so the slice is the whole
	// report of what changed.
	tt := uitest.Open(t, func() {
		Kanban("Board", &lanes)
	}, 900, 500)
	settles(t, tt, "board")
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Alt, ui.KeyRight)
	tt.Frame()
	if !slices.Equal(lanes[1].Cards, []string{"A", "C"}) {
		t.Fatalf("Alt+Right: %v", lanes)
	}
	// The moved card keeps focus in its new lane.
	tt.Key(ui.Alt, ui.KeyLeft)
	tt.Frame()
	if !slices.Equal(lanes[0].Cards, []string{"A", "B"}) || !slices.Equal(lanes[1].Cards, []string{"C"}) {
		t.Fatalf("Alt+Left: %v", lanes)
	}
	settles(t, tt, "moves")
	drag(tt, find(t, tt, "B"), find(t, tt, "C"), 0)
	if !slices.Equal(lanes[1].Cards, []string{"B", "C"}) {
		t.Fatalf("drop on C: %v", lanes)
	}
	settles(t, tt, "drop")
	drag(tt, find(t, tt, "A"), find(t, tt, "C"), find(t, tt, "C").H)
	if len(lanes[0].Cards) != 0 || !slices.Equal(lanes[1].Cards, []string{"B", "C", "A"}) {
		t.Fatalf("drop on lane: %v", lanes)
	}
	cues(t, before, sound.Drop, sound.Drop, sound.Drop, sound.Drop)
	panics(t, "twin cards", func() {
		render(func() { ls := []Lane{{"a", []string{"x"}}, {"b", []string{"x"}}}; Kanban("x", &ls) })
	})
}

func TestKanbanEdgesAndFlight(t *testing.T) {
	lanes := []Lane{{"To do", []string{"A"}}, {"Done", nil}}
	tt := uitest.Open(t, func() {
		Kanban("Board", &lanes)
	}, 900, 500)
	settles(t, tt, "board")
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Key(ui.Alt, ui.KeyLeft)
	tt.Frame()
	if !slices.Equal(lanes[0].Cards, []string{"A"}) || lanes[1].Cards != nil {
		t.Fatalf("edge moves moved a card: %v", lanes)
	}
	cues(t, before)
	from := find(t, tt, "A").X
	tt.Key(ui.Alt, ui.KeyRight)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid := find(t, tt, "A").X
	settles(t, tt, "flight")
	to := find(t, tt, "A").X
	if len(lanes[1].Cards) != 1 || mid <= from+1 || mid >= to-1 {
		t.Errorf("card at %v mid-flight, from %v to %v", mid, from, to)
	}
}

func TestMasterDetail(t *testing.T) {
	chosen := -1
	tt := uitest.Open(t, func() {
		MasterDetail("Mail", []string{"Alpha", "Beta"}, &chosen, func(i int) { ui.Text("Body " + []string{"A", "B"}[i]) }, MasterDetailOptions{})
	}, 700, 400)
	if !tt.HasText("Choose an item") {
		t.Fatalf("shows %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Beta")
	th := ui.LightTheme()
	if chosen != 1 || tinted(tt, find(t, tt, "Body B"), th.Text) {
		t.Fatalf("chosen %d, detail did not fade in: %q", chosen, tt.Texts())
	}
	settles(t, tt, "fade")
	if !tinted(tt, find(t, tt, "Body B"), th.Text) {
		t.Fatal("detail never showed")
	}
	click(t, tt, "Beta")
	cues(t, before, sound.Select)
	panics(t, "range", func() {
		render(func() {
			n := 2
			MasterDetail("x", []string{"a"}, &n, func(int) {}, MasterDetailOptions{})
		})
	})
}

func TestAccordionList(t *testing.T) {
	open := -1
	tt := uitest.Open(t, func() {
		AccordionList("FAQ", []string{"Shipping", "Returns"}, &open, func(i int) { ui.Text([]string{"Two days", "Thirty days"}[i]) }, AccordionListOptions{})
	}, 500, 400)
	before := baseline()
	click(t, tt, "Returns")
	if open != 1 || !tt.HasText("Thirty days") || !tt.FrameRequested() {
		t.Fatalf("open %d, %q", open, tt.Texts())
	}
	settles(t, tt, "open")
	click(t, tt, "Shipping")
	if open != 0 || !tt.HasText("Two days") {
		t.Fatalf("open %d", open)
	}
	settles(t, tt, "switch")
	if tt.HasText("Thirty days") {
		t.Error("two rows open")
	}
	click(t, tt, "Shipping")
	if open != -1 {
		t.Errorf("open %d", open)
	}
	cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)

	// Allowing no collapse keeps exactly one row open on a repeat click.
	locked, no := 0, false
	tt2 := uitest.Open(t, func() {
		AccordionList("FAQ", []string{"Shipping", "Returns"}, &locked, func(i int) { ui.Text([]string{"Two days", "Thirty days"}[i]) }, AccordionListOptions{AllowCollapse: &no})
	}, 500, 400)
	settles(t, tt2, "locked start")
	before = baseline()
	click(t, tt2, "Shipping")
	if locked != 0 || !tt2.HasText("Two days") {
		t.Fatalf("locked open %d", locked)
	}
	settles(t, tt2, "locked open")
	before = baseline()
	click(t, tt2, "Shipping")
	if locked != 0 || !tt2.HasText("Two days") {
		t.Errorf("collapsed despite lock: %d", locked)
	}
	cues(t, before)
}

func TestTagCloud(t *testing.T) {
	chosen := -1
	tt := uitest.Open(t, func() {
		TagCloud("Topics", []Tag{{"go", 10}, {"rust", 1}}, &chosen)
	}, 500, 300)
	settles(t, tt, "cloud")
	if g, r := find(t, tt, "go"), find(t, tt, "rust"); g.H <= r.H*1.5 {
		t.Errorf("go %v not larger than rust %v", g.H, r.H)
	}
	before := baseline()
	click(t, tt, "rust")
	if chosen != 1 {
		t.Errorf("chosen %d", chosen)
	}
	cues(t, before, sound.Tap)
	panics(t, "NaN", func() {
		render(func() { n := -1; TagCloud("x", []Tag{{"a", math.NaN()}}, &n) })
	})
}

func TestDataCards(t *testing.T) {
	chosen := -1
	tt := uitest.Open(t, func() {
		DataCards("Clients", []Entry{{"Acme", []Pair{{"City", "Oslo"}}}, {"Globex", nil}}, &chosen)
	}, 700, 400)
	settles(t, tt, "cards")
	if !tt.HasText("Oslo") {
		t.Fatalf("shows %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Globex")
	if chosen != 1 {
		t.Errorf("chosen %d", chosen)
	}
	if !tt.Checked("Globex") {
		t.Errorf("the click left no card checked")
	}
	cues(t, before, sound.Tap)
	settles(t, tt, "chose")
	// 宿主从别处换选中项也要跟上：勾选态与描边色都只认镜像信号，
	// 视图只装配一轮，装配那一刻抄下的值显不出后来改的那一笔。
	a := hush(t, tt, "cards")
	chosen = 0
	moved(t, tt, a, "cards")
	if !tt.Checked("Acme") {
		t.Errorf("the host write left the wrong card checked")
	}
	panics(t, "twins", func() {
		render(func() { n := -1; DataCards("x", []Entry{{Title: "a"}, {Title: "a"}}, &n) })
	})
}

func TestRecordViewAndAuditTrail(t *testing.T) {
	tt := uitest.Open(t, func() {
		RecordView("Order", []Section{{"Buyer", []Pair{{"Name", "Ada"}}}, {"Payment", []Pair{{"Card", "•• 42"}}}})
		AuditTrail("Changes", []Audit{{"Grace", "Renamed the file", "2 min ago"}})
	}, 600, 500)
	// The rows rise as they arrive; the frame they are made in has nothing
	// to animate from, so only their arrival is checked.
	settles(t, tt, "record")
	for _, s := range []string{"Buyer", "Ada", "•• 42", "Renamed the file", "2 min ago"} {
		if !tt.HasText(s) {
			t.Errorf("no %q in %q", s, tt.Texts())
		}
	}
	panics(t, "no who", func() { render(func() { AuditTrail("x", []Audit{{What: "a"}}) }) })
	panics(t, "no sections", func() { render(func() { RecordView("x", nil) }) })
}

func TestVersionList(t *testing.T) {
	current := 1
	versions := []Version{{"v1", "May 1", "First draft"}, {"v2", "May 3", ""}}
	tt := uitest.Open(t, func() { VersionList("History", versions, &current, VersionListOptions{}) }, 500, 300)
	settles(t, tt, "versions")
	before := baseline()
	if _, ok := tt.Find("Restore v2"); ok {
		t.Fatal("the current version offers restore")
	}
	click(t, tt, "Restore v1")
	if current != 0 {
		t.Fatalf("current %d", current)
	}
	tt.Frame()
	if _, ok := tt.Find("Restore v2"); !ok {
		t.Error("v2 does not offer restore")
	}
	cues(t, before, sound.Success)
	panics(t, "range", func() {
		render(func() { n := 2; VersionList("x", versions, &n, VersionListOptions{}) })
	})
}

// 恢复版本后那一层选中底色要跟着换行。行底色是一路补间，读数里用的是
// cur.Peek()：不建依赖，这一路的 Watch 首轮读不到信号，于是右侧的 chip 跟着
// 走了，底色却留在旧行上。
func TestVersionListWashFollows(t *testing.T) {
	current := 1
	versions := []Version{{"v1", "May 1", "First draft"}, {"v2", "May 3", ""}}
	tt := uitest.Open(t, func() { VersionList("History", versions, &current, VersionListOptions{}) }, 500, 300)
	settles(t, tt, "versions")
	// 取行左内衬里的一点：那里只有行底色，没有字。
	px := func(name string) color.RGBA {
		r := find(t, tt, name)
		return tt.Image().RGBAAt(int(r.X)-6, int(r.Y+r.H/2))
	}
	first, second := px("v1"), px("v2")
	if first == second {
		t.Fatalf("当前那一行没有选中底色: %v", first)
	}
	click(t, tt, "Restore v1")
	settles(t, tt, "restore")
	if got := px("v1"); got == first {
		t.Errorf("恢复 v1 后这一行的底色仍是旧值 %v", got)
	}
	if got, want := px("v1"), second; got != want {
		t.Errorf("恢复后的选中底色没换过来: got %v, want %v", got, want)
	}
	quiet(t, tt)
}
