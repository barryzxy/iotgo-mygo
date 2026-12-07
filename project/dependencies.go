package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Link is one dependency: an issue key, title and status.
type Link struct {
	Key, Title string
	Status     TaskStatus
}

// DependenciesOptions word the card; Open counts unfinished blockers.
type DependenciesOptions struct{ Title, BlockedBy, Blocks, None, Open, Clear string }

// Dependencies shows blocked-by and blocks links; cue Open.
func Dependencies(blockedBy, blocks []Link, opened *string, o DependenciesOptions) ui.Element {
	c := ui.Current()
	if opened == nil {
		panic("project: Dependencies needs opened state")
	}
	def(&o.Title, "Dependencies")
	def(&o.BlockedBy, "Blocked by")
	def(&o.Blocks, "Blocks")
	def(&o.None, "None")
	def(&o.Open, "%d blocking")
	def(&o.Clear, "Unblocked")
	open := 0
	for _, group := range [][]Link{blockedBy, blocks} {
		keys := make([]string, len(group))
		for i, link := range group {
			if link.Title == "" || link.Status > Done {
				panic(fmt.Sprintf("project: Dependencies %q has an invalid link %q", o.Title, link.Key))
			}
			keys[i] = link.Key
		}
		unique("Dependencies", keys)
	}
	for _, link := range blockedBy {
		if link.Status != Done {
			open++
		}
	}
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("git-branch", o.Title, func() {
			if open > 0 {
				kit.Chip(fmt.Sprintf(o.Open, open), s.Palette.Danger)
			} else {
				kit.Chip(o.Clear, s.Palette.Success)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2.5), t.Space(2), t.Space(3), t.Space(2)))
		body.Children(func() {
			groups := []struct {
				name, glyph string
				ink         s.Color
				links       []Link
			}{{o.BlockedBy, "octagon-x", s.Palette.Danger, blockedBy}, {o.Blocks, "arrow-right", s.Palette.Accent, blocks}}
			for g, group := range groups {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(g)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(group.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(0, t.Space(1)), s.TextColor(group.ink)).Children(func() {
						glyph(group.glyph, 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(group.name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprint(len(group.links))).Style(s.FontSize(t.Rem(0.7)))
					})
					if len(group.links) == 0 {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.None).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(1), t.Space(1)))
					}
					list := ui.Column().Style(s.Width(s.Fill))
					list.Children(func() {
						for i, link := range group.links {
							c.Key(link.Key)
							// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							b := kit.Press(ui.ButtonBase().Label(link.Key).Role(ui.RoleLink).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(1)), s.Radius(t.Radius)))
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
							// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							nudge := b.AnimateTo("nudge", t.Space(0.75)*unit(b.Hovered()), ui.Snappy)
							kit.Stagger(list, b, i).Children(func() {
								// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
									name, ink := statusLook(t, link.Status)
									// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									glyph(name, 14).Style(s.TextColor(ink))
									// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Muted(link.Key).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
									// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									text := ui.Text(link.Title).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
									if link.Status == Done {
										// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
										// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
										text.Strikethrough().TextColor(s.Palette.TextMuted)
									}
									// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
									glyph("chevron-right", 14).Style(s.TextColor(s.Palette.TextMuted)).Translate(nudge, 0)
								})
							})
							// TODO(mygo 1.0): this handler changes *opened, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
							b.OnClick(func() {
								*opened = link.Key
								root.SetChanged()
								sound.Play(sound.Open)
								kit.Log("Dependencies", "opened")
							})
						}
					})
				})
			}
		})
	})
	return root
}
