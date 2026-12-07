package marketing

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChangeKind sorts a release note.
type ChangeKind int

const (
	ChangeNew ChangeKind = iota
	ChangeImproved
	ChangeFixed
)

// Change is one release note.
type Change struct {
	Kind ChangeKind
	Text string
}

// Release is one version's notes.
type Release struct {
	Version, Title string
	Date           time.Time
	Changes        []Change
}

// ChangelogOptions word the log; Kinds name New, Improved, Fixed.
type ChangelogOptions struct {
	Title, Date, Latest string
	Kinds               [3]string
}

// Changelog lists release notes, newest first.
func Changelog(releases []Release, o ChangelogOptions) ui.Element {
	c := ui.Current()
	def(&o.Date, "Jan 2, 2006")
	def(&o.Latest, "Latest")
	for i, d := range [3]string{"New", "Improved", "Fixed"} {
		def(&o.Kinds[i], d)
	}
	if len(releases) == 0 {
		panic(fmt.Sprintf("marketing: Changelog %q needs releases", o.Title))
	}
	versions := make([]string, len(releases))
	for i, r := range releases {
		if r.Date.IsZero() || len(r.Changes) == 0 {
			panic(fmt.Sprintf("marketing: Changelog release %q needs a date and changes", r.Version))
		}
		for _, ch := range r.Changes {
			if ch.Kind < ChangeNew || ch.Kind > ChangeFixed || strings.TrimSpace(ch.Text) == "" {
				panic(fmt.Sprintf("marketing: Changelog release %q has a change without a known kind or text", r.Version))
			}
		}
		versions[i] = r.Version
	}
	unique("Changelog", versions)
	t := c.Theme()
	inks := [3]s.Color{s.Palette.Success, s.Palette.Accent, s.Palette.Warning}
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, "")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
		list.Children(func() {
			for i, r := range releases {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(r.Version))
				// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := surface().Style(s.Direction(s.Horizontal), s.Gap(t.Space(4)), s.Padding(t.Space(4)), s.Align(s.Start))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(t.Space(22)), s.NoShrink(true), s.Gap(t.Space(1))).Children(func() {
						ink := s.Palette.TextMuted
						if i == 0 {
							ink = s.Palette.Accent
						}
						// TODO(mygo 1.0): .MaxWidth(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.AlignSelf(s.Start), s.MinWidth(0), s.MaxWidth(t.Space(22)), s.Padding(t.Space(0.25), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(r.Version).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink), s.MinWidth(0), s.SingleLine(true))
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(r.Date.Format(o.Date)).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						if i == 0 {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.Latest).Style(s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2))).Children(func() {
						if r.Title != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(r.Title).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill))
						}
						for _, ch := range r.Changes {
							// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Children(func() {
								ink := inks[ch.Kind]
								// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Width(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(o.Kinds[ch.Kind]).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.TextColor(ink), s.Width(t.Space(18)), s.NoShrink(true), s.TextAlign(s.Center), s.Padding(t.Space(0.5), t.Space(1)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.SingleLine(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(ch.Text).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
							})
						}
					})
				})
			}
		})
	})
	return root
}
