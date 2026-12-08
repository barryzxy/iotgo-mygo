package navigation

import (
	"fmt"
	"slices"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// bare reports whether label's center shows the page.
func bare(t *testing.T, tt *ui.Tester, label string) bool {
	t.Helper()
	r, bg := find(t, tt, label), ui.LightTheme().Background
	p := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
	return p.R == bg.R && p.G == bg.G && p.B == bg.B
}

func TestSkipLink(t *testing.T) {
	var h ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			SkipLink("Skip to content", &h)
			ui.Column().Focusable().Label("Main").Ref(&h).Style(style.Padding(80)).Children(func() { ui.Text("Body") })
		})
	}, 400, 300)
	settles(t, tt, "SkipLink")
	if r, ok := tt.Find("Skip to content"); ok && r.H >= 1 {
		t.Fatalf("the link shows before it has focus: %+v", r)
	}
	before := baseline()
	tt.Key(0, ui.KeyTab)
	settles(t, tt, "focus")
	if bare(t, tt, "Skip to content") {
		t.Fatal("the focused link stays hidden")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.Focused("Main") {
		t.Error("focus did not move to the content")
	}
	cues(t, before, sound.Tap)
	panics(t, "no target", func() { render(func() { SkipLink("Skip", nil) }) })
}

func TestPagerDots(t *testing.T) {
	page := 0
	tt := ui.NewTester(func() { PagerDots("Slides", &page, 4, PagerDotsOptions{}) }, 300, 100)
	before := baseline()
	click(t, tt, "Page 3")
	if page != 2 || !tt.Animating() {
		t.Fatalf("page %d, widening %v", page, tt.Animating())
	}
	settles(t, tt, "PagerDots")
	if find(t, tt, "Page 3").W <= find(t, tt, "Page 1").W {
		t.Error("the active dot did not widen")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if page != 3 {
		t.Errorf("Right gave page %d", page)
	}
	cues(t, before, sound.Tick, sound.Tick)
	panics(t, "one page", func() { render(func() { p := 0; PagerDots("x", &p, 1, PagerDotsOptions{}) }) })
}

func TestPageIndicator(t *testing.T) {
	page := 0
	tt := ui.NewTester(func() {
		PageIndicator("Results", &page, 10, PageIndicatorOptions{})
	}, 300, 100)
	if !tt.HasText("/ 10") {
		t.Fatalf("total %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Previous page")
	click(t, tt, "Next page")
	click(t, tt, "Next page")
	click(t, tt, "Previous page")
	if page != 1 {
		t.Errorf("page %d", page)
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	panics(t, "page past the end", func() { render(func() { p := 10; PageIndicator("x", &p, 10, PageIndicatorOptions{}) }) })
}

// scrolled builds a tall scroll tracked by st beside extra.
func scrolled(st *ui.ScrollState, extra func()) func() {
	return func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			extra()
			ui.ScrollView().Style(style.Height(200)).TrackScroll(st).Label("Feed").Children(func() { ui.Box().Style(style.Height(2000), style.Width(200)) })
		})
	}
}

func TestToTop(t *testing.T) {
	st := ui.NewScrollState()
	tt := ui.NewTester(scrolled(st, func() { ToTop("Back to top", st, ToTopOptions{}) }), 300, 300)
	settles(t, tt, "ToTop")
	if _, ok := tt.Find("Back to top"); ok {
		t.Fatal("shown at the top")
	}
	r := find(t, tt, "Feed")
	tt.Scroll(ui.Point{X: r.X + 20, Y: r.Y + 20}, 0, 1000)
	settles(t, tt, "scrolled")
	before := baseline()
	click(t, tt, "Back to top")
	settles(t, tt, "back up")
	// The facade owns the scroll-up action, so the test reads its effect rather
	// than wiring an OnClick that would replace the facade's kit.Click.
	if st.Y() != 0 {
		t.Errorf("y %v", st.Y())
	}
	if _, ok := tt.Find("Back to top"); ok {
		t.Error("still shown at the top")
	}
	cues(t, before, sound.Tap)
}

func TestSectionSwitch(t *testing.T) {
	active := 0
	tt := ui.NewTester(func() {
		SectionSwitch("Views", []string{"Day", "Week"}, &active, func(i int) { ui.Text(fmt.Sprint("Section ", i)) })
	}, 400, 200)
	before := baseline()
	click(t, tt, "Week")
	if active != 1 || !tt.Animating() {
		t.Fatalf("active %d, sliding %v", active, tt.Animating())
	}
	settles(t, tt, "slide")
	if !tt.HasText("Section 1") || tt.HasText("Section 0") {
		t.Errorf("sections %q", tt.Texts())
	}
	cues(t, before, sound.Select)
	panics(t, "no sections", func() { render(func() { a := 0; SectionSwitch("x", []string{"A"}, &a, nil) }) })
}

func TestWizardNav(t *testing.T) {
	step := 0
	tt := ui.NewTester(func() {
		WizardNav("Setup", &step, 3, WizardNavOptions{})
	}, 500, 100)
	before := baseline()
	click(t, tt, "Back")
	click(t, tt, "Next")
	click(t, tt, "Next")
	if step != 2 || tt.HasText("Next") || !tt.HasText("Finish") {
		t.Fatalf("step %d, %q", step, tt.Texts())
	}
	click(t, tt, "Finish")
	click(t, tt, "Back")
	if step != 1 {
		t.Errorf("step %d", step)
	}
	cues(t, before, sound.Tap, sound.Tap, sound.Tap, sound.Tap)
}

func TestFloatingNav(t *testing.T) {
	st := ui.NewScrollState()
	active := 0
	tt := ui.NewTester(scrolled(st, func() {
		FloatingNav("Sections", []string{"Intro", "Docs"}, &active, st, FloatingNavOptions{})
	}), 400, 300)
	settles(t, tt, "FloatingNav")
	if tt.HasText("Docs") {
		t.Fatal("shown at the top")
	}
	r := find(t, tt, "Feed")
	tt.Scroll(ui.Point{X: r.X + 20, Y: r.Y + 20}, 0, 1000)
	tt.Frame()
	if !tt.HasText("Docs") || !tt.Animating() {
		t.Fatalf("did not slide in: %q", tt.Texts())
	}
	settles(t, tt, "slid in")
	before := baseline()
	click(t, tt, "Docs")
	if active != 1 {
		t.Errorf("active %d", active)
	}
	cues(t, before, sound.Tap)
}

func TestStepperNav(t *testing.T) {
	current := 0
	steps := []Step{{"Plan", "Pick a plan"}, {"Pay", "Add a card"}, {"Ship", ""}}
	tt := ui.NewTester(func() {
		StepperNav("Order", steps, &current)
	}, 400, 400)
	if !tt.HasText("Add a card") {
		t.Fatalf("details %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Ship")
	if current != 2 || !tt.Animating() {
		t.Errorf("current %d, filling %v", current, tt.Animating())
	}
	cues(t, before, sound.Select)
	panics(t, "one step", func() { render(func() { s := 0; StepperNav("x", steps[:1], &s) }) })
}

func TestTabBarBadges(t *testing.T) {
	active := 0
	counts := ui.NewSignalFunc([]int{3, 12}, slices.Equal[[]int])
	tt := ui.NewTester(func() { TabBarBadges("Inbox", []string{"All", "Mentions"}, counts.Get, &active) }, 400, 100)
	settles(t, tt, "TabBarBadges")
	before := baseline()
	click(t, tt, "Mentions")
	if active != 1 {
		t.Errorf("active %d", active)
	}
	settles(t, tt, "picked")
	// The digits roll through a content transition, which draws without asking
	// for frames, so the check is the number that lands, not Animating.
	counts.Set([]int{3, 13})
	tt.Frame()
	if !tt.HasText("13") {
		t.Errorf("the count did not roll: %q", tt.Texts())
	}
	cues(t, before, sound.Select)
	panics(t, "short counts", func() {
		render(func() { a := 0; TabBarBadges("x", []string{"A", "B"}, func() []int { return []int{1} }, &a) })
	})
}
