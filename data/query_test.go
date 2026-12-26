package data

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

var fields, ops = []string{"Name", "Age"}, []string{"is", "contains"}

// 切换 join 的那两颗药丸要真亮起来：原先它们把 g.Any 包进 AnimateColorTo，读数里
// 一个信号都没有，选中色从装配那一眼起就没再动过——点了 Any，亮的还是 All。
func TestQueryBuilderJoinPillFollows(t *testing.T) {
	q := Query{Rules: []Rule{{"Name", "is", "Ada"}}}
	tt := uitest.Open(t, func() {
		QueryBuilder("Query", fields, ops, &q, QueryBuilderOptions{})
	}, 700, 500)
	settles(t, tt, "query")
	th := ui.LightTheme()
	// 只数药丸自己那张脸：选中时底色就是 Accent，没跟住就一直是 SurfaceHover。
	fill := func(name string) int {
		r := find(t, tt, name)
		img := tt.Image()
		n := 0
		for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
			for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
				if p := img.RGBAAt(x, y); near(p.R, th.Accent.R) && near(p.G, th.Accent.G) && near(p.B, th.Accent.B) {
					n++
				}
			}
		}
		return n
	}
	if fill("All") == 0 || fill("Any") != 0 {
		t.Fatalf("装配时没按 q.Any 把 All 点亮: all=%d any=%d", fill("All"), fill("Any"))
	}
	click(t, tt, "Any")
	settles(t, tt, "join")
	if !q.Any {
		t.Fatal("q.Any 没跟着改")
	}
	if fill("Any") == 0 || fill("All") != 0 {
		t.Errorf("点了 Any 之后选中色没换过去: all=%d any=%d", fill("All"), fill("Any"))
	}
	quiet(t, tt)
}

func TestFilterBuilder(t *testing.T) {
	var rs []Rule
	// A builder reports its edits through the row handlers it was given, so
	// the test watches the rules themselves rather than a Changed() flag.
	tt := uitest.Open(t, func() {
		FilterBuilder("Filters", fields, ops, &rs, FilterBuilderOptions{})
	}, 600, 400)
	before := baseline()
	click(t, tt, "Add filter")
	if len(rs) != 1 || rs[0] != (Rule{Field: "Name", Op: "is"}) || !tt.FrameRequested() {
		t.Fatalf("add: %+v", rs)
	}
	settles(t, tt, "added")
	click(t, tt, "Value 1")
	tt.Type("Ada")
	tt.Frame()
	if rs[0].Value != "Ada" {
		t.Fatalf("value %q", rs[0].Value)
	}
	click(t, tt, "Add filter")
	click(t, tt, "Remove filter 1")
	if len(rs) != 1 || rs[0].Value != "" || !tt.FrameRequested() {
		t.Fatalf("remove first: %+v", rs)
	}
	cues(t, before, sound.Pop, sound.Pop, sound.Delete)
	settles(t, tt, "removed")
	panics(t, "unknown field", func() {
		render(func() {
			r := []Rule{{"Height", "is", ""}}
			FilterBuilder("x", fields, ops, &r, FilterBuilderOptions{})
		})
	})
}

func TestQueryBuilder(t *testing.T) {
	q := Query{Rules: []Rule{{"Name", "is", "Ada"}}}
	tt := uitest.Open(t, func() {
		QueryBuilder("Query", fields, ops, &q, QueryBuilderOptions{})
	}, 700, 500)
	before := baseline()
	click(t, tt, "Any")
	click(t, tt, "Add group")
	if !q.Any || len(q.Groups) != 1 || len(q.Groups[0].Rules) != 1 {
		t.Fatalf("any and group: %+v", q)
	}
	click(t, tt, "Remove group")
	click(t, tt, "Add rule")
	if len(q.Groups) != 0 || len(q.Rules) != 2 {
		t.Fatalf("remove group, add rule: %+v", q)
	}
	click(t, tt, "Add group")
	// The top rule is built before the group.
	click(t, tt, "Remove rule 1")
	if len(q.Rules) != 1 || q.Rules[0].Value != "" || len(q.Groups) != 1 {
		t.Errorf("remove rule: %+v", q)
	}
	cues(t, before, sound.Toggle, sound.Pop, sound.Delete, sound.Pop, sound.Pop, sound.Delete)
	quiet(t, tt)
}

func TestFacets(t *testing.T) {
	facets := []Facet{{"Color", []FacetOption{{"Red", 12}, {"Blue", 3}}}, {"Size", []FacetOption{{"Red", 1}}}}
	// A multiple choice is a set in 1.0: the facet list adds and deletes keys.
	chosen := ui.NewSet[string]()
	tt := uitest.Open(t, func() { Facets("Filters", facets, chosen) }, 400, 400)
	if !tt.HasText("12") {
		t.Fatalf("counts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Blue")
	if !chosen.Has("Color/Blue") || chosen.Len() != 1 {
		t.Errorf("chose %d", chosen.Len())
	}
	cues(t, before, sound.Toggle)
	panics(t, "negative", func() {
		render(func() {
			Facets("x", []Facet{{"a", []FacetOption{{"b", -1}}}}, ui.NewSet[string]())
		})
	})
	quiet(t, tt)
}

func TestResults(t *testing.T) {
	results := []Result{{"Go tour", "Learn go fast"}, {"Rust book", "Ownership"}}
	chosen := -1
	tt := uitest.Open(t, func() { Results("Search", "go", results, &chosen, ResultsOptions{}) }, 500, 400)
	settles(t, tt, "results")
	before := baseline()
	click(t, tt, "Rust book")
	if chosen != 1 {
		t.Errorf("chose %d", chosen)
	}
	cues(t, before, sound.Tap)
	empty := uitest.Open(t, func() { ch := -1; Results("Search", "zz", nil, &ch, ResultsOptions{}) }, 400, 200)
	if !empty.HasText("No results") {
		t.Errorf("empty %q", empty.Texts())
	}
	// 第二颗 tester 也要当场结线：报告存在全局切片里，不点名就没人核对它。
	quiet(t, empty)
}

func TestTableFooter(t *testing.T) {
	page, size := 0, 10
	tt := uitest.Open(t, func() { TableFooter(42, &page, &size, TableFooterOptions{}) }, 600, 300)
	if !tt.HasText("1–10 of 42") {
		t.Fatalf("range %q", tt.Texts())
	}
	before := baseline()
	for range 4 {
		click(t, tt, "Next page")
	}
	// The range reads the page as it paints, so it moves with the footer.
	if page != 4 || !tt.HasText("41–42 of 42") {
		t.Fatalf("last page: %d, %q", page, tt.Texts())
	}
	click(t, tt, "Next page")
	if page != 4 {
		t.Errorf("Next past the end: %d", page)
	}
	click(t, tt, "Rows per page")
	click(t, tt, "25")
	if size != 25 || page != 0 {
		t.Errorf("size: %d, page %d", size, page)
	}
	cues(t, before, sound.Tap, sound.Tap, sound.Tap, sound.Tap, sound.Open, sound.Select, sound.Close)
	panics(t, "page", func() {
		render(func() { p, s := 5, 10; TableFooter(42, &p, &s, TableFooterOptions{}) })
	})
	quiet(t, tt)
}

func TestBulkBar(t *testing.T) {
	count, chosen, clears := 0, -1, 0
	actions := []Action{{"Archive", "archive"}, {"Delete", "trash-2"}}
	tt := uitest.Open(t, func() {
		BulkBar(&count, actions, &chosen, BulkBarOptions{Cleared: func() { clears++ }})
	}, 600, 300)
	if tt.HasText("Archive") {
		t.Fatal("bar shown with nothing selected")
	}
	count = 3
	tt.Frame()
	if !tt.HasText("3 selected") || !tt.FrameRequested() {
		t.Fatalf("bar %q", tt.Texts())
	}
	settles(t, tt, "bar")
	before := baseline()
	click(t, tt, "Archive")
	click(t, tt, "Clear selection")
	if chosen != 0 || clears != 1 {
		t.Errorf("chosen %d, clears %d", chosen, clears)
	}
	cues(t, before, sound.Tap, sound.Tap)
	settles(t, tt, "bar gone")
}

func TestRowActions(t *testing.T) {
	chosen, open := -1, false
	actions := []Action{{"Edit", "pencil"}, {"Delete", "trash-2"}}
	tt := uitest.Open(t, func() { RowActions("More actions", actions, &chosen, &open) }, 500, 400)
	before := baseline()
	click(t, tt, "More actions")
	if !open || !tt.HasText("Delete") {
		t.Fatalf("open %v, %q", open, tt.Texts())
	}
	settles(t, tt, "menu")
	click(t, tt, "Delete")
	if chosen != 1 || open {
		t.Errorf("chose %d, open %v", chosen, open)
	}
	cues(t, before, sound.Open, sound.Select)
}
