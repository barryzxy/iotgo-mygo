package overlay

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Emoji is a character and its searchable name.
type Emoji struct{ Char, Name string }

// EmojiGroup is a titled group of emoji.
type EmojiGroup struct {
	Title string
	Emoji []Emoji
}

// EmojiPickerOptions tune an EmojiPicker.
type EmojiPickerOptions struct {
	// Empty shows when search finds nothing.
	Empty string
}

// EmojiPicker is a searchable grid of emoji by group.
func EmojiPicker(label string, groups []EmojiGroup, chosen *string, o EmojiPickerOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(groups) == 0 || chosen == nil {
		panic(fmt.Sprintf("overlay: EmojiPicker %q needs groups and a choice", label))
	}
	names, titles := map[string]bool{}, map[string]bool{}
	for _, g := range groups {
		if g.Title == "" || titles[g.Title] || len(g.Emoji) == 0 {
			panic(fmt.Sprintf("overlay: EmojiPicker %q groups need unique titles and emoji", label))
		}
		titles[g.Title] = true
		for _, e := range g.Emoji {
			if e.Char == "" || e.Name == "" || names[e.Name] {
				panic(fmt.Sprintf("overlay: EmojiPicker %q emoji need a character and a unique name", label))
			}
			names[e.Name] = true
		}
	}
	def(&o.Empty, "No emoji found")
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(t.Space(80)), style.Gap(t.Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	query := ui.Local(root, "query", func() string { return "" })
	shown := *chosen
	root.Children(func() {
		ui.SearchField(query).Label(label).Style(style.Width(style.Fill))
		q := strings.ToLower(strings.TrimSpace(*query))
		// TODO(mygo 1.0): .MaxHeight(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(t.Space(64))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
				found := false
				for g, grp := range groups {
					var hits []Emoji
					for _, e := range grp.Emoji {
						if strings.Contains(strings.ToLower(e.Name), q) {
							hits = append(hits, e)
						}
					}
					if len(hits) == 0 {
						continue
					}
					found = true
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(grp.Title)
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(grp.Title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.75)))
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Wrap(true), style.Gap(t.Space(0.5))).FocusGroup(ui.Horizontal).Children(func() {
							for _, e := range hits {
								c.Key(e.Name)
								b := kit.Press(ui.ButtonBase().Label(e.Name).Tooltip(e.Name).Size(t.Space(9), t.Space(9)).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
								// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
								bg := style.Palette.SurfaceHover.Alpha(unit(b.Hovered()))
								if e.Char == shown {
									bg = style.Palette.Accent.Alpha(0.16)
								}
								// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
								// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
								b.Background(b.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
									// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									glyph := ui.Text(e.Char).Style(style.FontSize(t.Rem(1.3)))
									// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
									// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
									s := 1 + 0.2*glyph.AnimateTo("grow", unit(b.Hovered()), ui.Bouncy)
									// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
									glyph.Scale(s, s)
								})
								// TODO(mygo 1.0): this handler changes *chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
								b.OnClick(func() {
									*chosen = e.Char
									root.SetChanged()
									sound.Play(sound.Select)
									kit.Log("EmojiPicker", "chose", "group", g)
								})
							}
						})
					})
				}
				if !found {
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
					kit.Muted(c.Key("empty"), o.Empty).Style(style.Padding(t.Space(3))).Transition(kit.Enter)
				}
			})
		})
	})
	return root
}
