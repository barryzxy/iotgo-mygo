package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuestStep is one objective of a quest.
type QuestStep struct {
	Text string
	Done bool
}

// Quest is one quest; Text and Reward are optional.
type Quest struct {
	Title, Text, Reward string
	Steps               []QuestStep
}

// QuestsOptions word the log; Track and Untrack take a title.
type QuestsOptions struct{ Title, Track, Untrack, Done, Steps string }

// Quests is a quest log; tracking plays Select.
func Quests(quests []Quest, tracked *string, o QuestsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Quests")
	if tracked == nil || len(quests) == 0 {
		panic(fmt.Sprintf("game: Quests %q needs quests and a tracked title", o.Title))
	}
	titles := make([]string, len(quests))
	for i, q := range quests {
		if len(q.Steps) == 0 {
			panic(fmt.Sprintf("game: Quests %q needs steps", q.Title))
		}
		titles[i] = q.Title
	}
	unique("Quests", titles)
	def(&o.Track, "Track %s")
	def(&o.Untrack, "Stop tracking %s")
	def(&o.Done, "Complete")
	def(&o.Steps, "%d of %d")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("scroll", o.Title, func() { kit.Chip(fmt.Sprint(len(quests)), style.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)))
		list.Children(func() {
			for i, q := range quests {
				done := 0
				for _, s := range q.Steps {
					if s.Done {
						done++
					}
				}
				whole := done == len(q.Steps)
				on := *tracked == q.Title
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(q.Title)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				box := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				box.Border(1, box.AnimateColor("line", t.Border.Mix(t.Accent, unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				box.Background(box.AnimateColor("bg", t.Background.Mix(style.Palette.Accent.Alpha(0.05), unit(on)), ui.Snappy))
				kit.Stagger(list, box, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
						ink := style.Palette.Accent
						if whole {
							ink = style.Palette.Success
						}
						tile("scroll", ink, t.Space(8))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(q.Title).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						if whole {
							kit.Chip(o.Done, style.Palette.Success)
						} else {
							kit.Chip(fmt.Sprintf(o.Steps, done, len(q.Steps)), style.Palette.Accent)
						}
						label := fmt.Sprintf(o.Track, q.Title)
						if on {
							label = fmt.Sprintf(o.Untrack, q.Title)
						}
						b := kit.Press(ui.ButtonBase().Label(label).Size(t.Space(8), t.Space(8)).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.NoShrink(true)).Checked(on))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(style.Palette.Accent.Alpha(0.15), unit(on)), ui.Snappy))
						b.Children(func() {
							g := glyph("map-pin", 16)
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							g.TextColor(g.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(on)), ui.Snappy))
						})
						// TODO(mygo 1.0): this handler changes *tracked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						b.OnClick(func() {
							if on {
								*tracked = ""
							} else {
								*tracked = q.Title
							}
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("Quests", "tracked", "index", i, "on", !on)
						})
					})
					if q.Text != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(q.Text).Style(style.FontSize(t.Rem(0.75)), style.Width(style.Fill), style.Wrap(true))
					}
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
						for _, s := range q.Steps {
							// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
								c.Key(s.Done)
								if s.Done {
									// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
									kit.Arrive(glyph("circle-check", 14).Style(style.TextColor(style.Palette.Success)), style.Transform{Scale: 0.5}, 0)
								} else {
									glyph("circle", 14).Style(style.TextColor(style.Palette.TextMuted))
								}
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								text := ui.Text(s.Text).Style(style.FontSize(t.Rem(0.75)), style.Grow(1), style.MinWidth(0))
								if s.Done {
									// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
									text.TextColor(style.Palette.TextMuted)
								}
							})
						}
					})
					// TODO(mygo 1.0): .Height(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					meter(float32(done)/float32(len(q.Steps)), t.Accent.Mix(t.Success, unit(whole))).Style(style.Height(t.Space(1.25)))
					if q.Reward != "" {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
							glyph("gift", 14).Style(style.TextColor(style.Palette.Warning))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(q.Reward).Style(style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Warning), style.MinWidth(0))
						})
					}
				})
			}
		})
	})
	return root
}
