package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PRState is a pull request's state.
type PRState uint8

// Pull request states.
const (
	PROpen PRState = iota
	PRMerged
	PRClosed
	prStateCount
)

// CheckState is a CI check's state.
type CheckState uint8

// Check states.
const (
	CheckPending CheckState = iota
	CheckPass
	CheckFail
	checkStateCount
)

// Check is one CI check and how long it ran.
type Check struct {
	Name     string
	State    CheckState
	Duration time.Duration
}

func checkOne(name string, k Check) {
	if k.Name == "" || k.State >= checkStateCount || k.Duration < 0 {
		panic(fmt.Sprintf("code: %s check %q needs a name, a known state and a duration", name, k.Name))
	}
}

// PR is a pull request.
type PR struct {
	Number                    int
	Title, Author, Head, Base string
	State                     PRState
	Added, Removed            int
	Checks                    []Check
	Reviewers                 []string
}

// PullRequestOptions are the copy knobs of PullRequest.
type PullRequestOptions struct {
	Open, Merged, Closed string
	// Passing words the checks, "%d" taking passed then total.
	Passing string
}

// PullRequest is a title, status, branches, checks and reviewers card.
func PullRequest(pr PR, o PullRequestOptions) ui.Element {
	c := ui.Current()
	if pr.Title == "" || pr.Author == "" || pr.Head == "" || pr.Base == "" || pr.Number < 1 || pr.State >= prStateCount ||
		pr.Added < 0 || pr.Removed < 0 {
		panic(fmt.Sprintf("code: PullRequest %q needs a number, author, branches, a known state and counts", pr.Title))
	}
	for _, k := range pr.Checks {
		checkOne("PullRequest", k)
	}
	for _, r := range pr.Reviewers {
		if r == "" {
			panic(fmt.Sprintf("code: PullRequest %q needs a name for every reviewer", pr.Title))
		}
	}
	def(&o.Open, "Open")
	def(&o.Merged, "Merged")
	def(&o.Closed, "Closed")
	def(&o.Passing, "%d of %d passing")
	t := c.Theme()
	name, glyph, ink := o.Open, "git-pull-request", style.Palette.Success
	switch pr.State {
	case PRMerged:
		name, glyph, ink = o.Merged, "git-merge", style.Palette.Accent
	case PRClosed:
		name, glyph, ink = o.Closed, "git-pull-request-closed", style.Palette.Danger
	}
	root := kit.Card().Style(style.Width(style.Fill)).Label(pr.Title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).
				Children(func() { ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)) })
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
					ui.Text(pr.Title).Style(style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0))
					kit.Muted("#" + strconv.Itoa(pr.Number)).Style(style.NoShrink(true))
				})
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Wrap(true), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(pr.Author).Style(style.FontSize(t.Rem(0.8)), style.NoShrink(true))
					branchChip(pr.Head)
					ui.Icon(icon.Must("arrow-right")).Style(style.Width(12), style.Height(12)).Style(style.TextColor(style.Palette.TextMuted))
					branchChip(pr.Base)
				})
			})
			kit.Chip(name, ink)
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3)), style.Background(style.Palette.Surface), style.BorderColor(style.Palette.
			Border), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			if len(pr.Checks) > 0 {
				checkTally(pr.Checks, o.Passing)
			}
			ui.Box().Style(style.Grow(1))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric("+"+strconv.Itoa(pr.Added)).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Success), style.NoShrink(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric("−"+strconv.Itoa(pr.Removed)).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Danger), style.NoShrink(true))
			if len(pr.Reviewers) > 0 {
				display.AvatarGroup(pr.Reviewers, display.AvatarGroupOptions{})
			}
		})
	})
}

// branchChip is a branch name in a mono pill.
func branchChip(name string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(name).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.Accent), style.NoShrink(true), style.Padding(0, t.Space(1.5)), style.Radius(t.Radius), style.Background(style.Palette.
		Accent.Alpha(0.1)))
}

// checkTally is a state bar and passing count; pending pulses.
func checkTally(checks []Check, format string) {
	c := ui.Current()
	t := c.Theme()
	var n [checkStateCount]int
	for _, k := range checks {
		n[k.State]++
	}
	bar := ui.Box().Style(style.Width(t.Space(20)), style.Height(t.Space(1.5))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.Border))
	pulse := float32(1)
	if n[CheckPending] > 0 {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		pulse = 0.45 + 0.55*float32(1-2*abs(bar.Loop("pulse", 1200*time.Millisecond, ui.Linear)-0.5))
	}
	inks := [checkStateCount]style.Color{CheckPending: style.Palette.Warning.Alpha(pulse), CheckPass: style.Palette.Success, CheckFail: style.Palette.Danger}
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		x := r.X
		for _, s := range []CheckState{CheckPass, CheckFail, CheckPending} {
			if w := r.W * float32(n[s]) / float32(len(checks)); w > 0 {
				p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, inks[s], 0)
				x += w
			}
		}
	}))
	// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	kit.Muted(fmt.Sprintf(format, n[CheckPass], len(checks))).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
}
