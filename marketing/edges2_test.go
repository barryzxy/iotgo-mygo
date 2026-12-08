package marketing

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// within builds view in a fixed-width column.
func within(w float32, view func()) func() {
	return func() { ui.Column().Style(s.Width(w)).Children(func() { view() }) }
}

func TestBlogMetaFits(t *testing.T) {
	p := Post{Title: "Pricing a membership", Author: "Aleksandra Papadopoulos", Tag: "Business", Minutes: 8,
		Date: time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)}
	long := "Monday, January 2, 2006 at 15:04:05 MST"
	opened := ""
	tt := ui.NewTester(within(320, func() {
		BlogList([]Post{p}, &opened, BlogListOptions{PostWords: PostWords{Date: long}})
	}), 320, 400)
	settles(t, tt)
	inside(t, "read time", rectOf(t, tt, "8 min read"), 0, 320)
	if r, ok := tt.Find(p.Date.Format(long)); ok && r.X+r.W > 320.5 {
		t.Errorf("date ends at %.1f past the card", r.X+r.W)
	}
}

func TestContactSendFits(t *testing.T) {
	var form ContactForm
	sent := false
	label := "Send your inquiry to the Glaze studio support team"
	tt := ui.NewTester(within(480, func() {
		ContactSection(nil, &form, &sent, ContactSectionOptions{Send: label})
	}), 480, 600)
	settles(t, tt)
	b, name := rectOf(t, tt, label), rectOf(t, tt, "Your name")
	// Name frame: 40 DIPs before the input, 13 after.
	inside(t, "Send", b, name.X-40, name.X+name.W+13)
}

func TestPromoCopiedFollowsCode(t *testing.T) {
	code := "SPRING20"
	gen := ui.NewSignal(0)
	tt := ui.NewTester(padded(host(gen, func() { PromoBanner("Spring sale", code, PromoBannerOptions{}) })), 520, 300)
	settles(t, tt)
	click(t, tt, "Copy code SPRING20")
	code = "SUMMER30"
	bump(gen)
	tt.Frame()
	if exact(tt, "Copied") || !exact(tt, "SUMMER30") {
		t.Errorf("a new code still says copied: %q", tt.Texts())
	}
}

func TestRoadmapVotes(t *testing.T) {
	tt := ui.NewTester(within(520, func() {
		PublicRoadmap([]RoadItem{{Title: "Splits", Votes: 1}, {Title: "Sync", Stage: RoadBuilding, Votes: math.MaxInt},
			{Title: "Tags", Stage: RoadShipped}}, PublicRoadmapOptions{Vote: "%d voto", Votes: "%d votos"})
	}), 520, 600)
	settles(t, tt)
	if !exact(tt, "1 voto") {
		t.Errorf("singular not overridden: %q", tt.Texts())
	}
	// A card title fills its card's inner width.
	sync := rectOf(t, tt, "Sync")
	if r, ok := tt.Find("9223372036854775807 votos"); !ok || r.X+r.W > sync.X+sync.W+0.5 {
		t.Errorf("huge vote count at %v runs past its card at %.1f", r, sync.X+sync.W)
	}
}

// TestCareersDropsVanishedTeam checks that a filter naming a team the
// roles no longer carry is cleared when the host rebuilds the list.
func TestCareersDropsVanishedTeam(t *testing.T) {
	roles, opened, team := testRoles(), "", ""
	gen := ui.NewSignal(0)
	tt := ui.NewTester(padded(func() {
		ui.DynamicOn(gen.Get, func(int) { Careers(roles, &opened, CareersOptions{Team: &team}) })
	}), 480, 700)
	settles(t, tt)
	if team != "" {
		t.Fatalf("team %q at rest", team)
	}
	click(t, tt, "Design")
	settles(t, tt)
	if team != "Design" {
		t.Fatalf("filter gave team %q", team)
	}
	roles = roles[:1]
	gen.Set(1)
	tt.Frame()
	settles(t, tt)
	if team != "" {
		t.Errorf("vanished team left %q", team)
	}
}

func TestLongReadAndVersionFit(t *testing.T) {
	p := Post{Title: "Pricing a membership", Author: "Maya Chen", Tag: "Business", Minutes: 8,
		Date: time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)}
	read := "Approximate reading time: about %d minutes"
	opened := ""
	tt := ui.NewTester(within(320, func() {
		BlogList([]Post{p}, &opened, BlogListOptions{PostWords: PostWords{Read: read}})
	}), 320, 400)
	settles(t, tt)
	r, d := rectOf(t, tt, "Approximate reading time: about 8 minutes"), rectOf(t, tt, "Oct 14, 2026")
	if d.W <= 0 || r.X+r.W > d.X {
		t.Errorf("read time %v runs into the date %v", r, d)
	}
	rel := Release{Version: "2026.10.0-rc.1+build.12345", Title: "Co-op billing", Date: p.Date,
		Changes: []Change{{Kind: 0, Text: "Split one kiln bill across members"}}}
	tt = ui.NewTester(within(320, func() { Changelog([]Release{rel}, ChangelogOptions{}) }), 320, 500)
	settles(t, tt)
	v, h := rectOf(t, tt, rel.Version), rectOf(t, tt, rel.Title)
	if v.X+v.W > h.X {
		t.Errorf("version %v runs into the title %v", v, h)
	}
}
