package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SavedPrompt is one prompt of a PromptLibrary.
type SavedPrompt struct {
	Title, Body, Tag string
}

// PromptLibraryOptions tune a PromptLibrary.
type PromptLibraryOptions struct {
	Placeholder, Empty string
}

// PromptLibrary searches saved prompts; a click selects one.
func PromptLibrary(label string, prompts []SavedPrompt, query *string, chosen *int, o PromptLibraryOptions) (root, field ui.Element) {
	c := ui.Current()
	if label == "" || len(prompts) == 0 || query == nil || chosen == nil || *chosen < -1 || *chosen >= len(prompts) {
		panic(fmt.Sprintf("agent: PromptLibrary %q needs a label, prompts, a query and a choice or -1", label))
	}
	seen := map[string]bool{}
	for _, p := range prompts {
		if p.Title == "" || p.Body == "" || seen[p.Title] {
			panic(fmt.Sprintf("agent: PromptLibrary %q prompts need unique titles and a body", label))
		}
		seen[p.Title] = true
	}
	def(&o.Placeholder, "Search prompts")
	def(&o.Empty, "No prompts match")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		field = input.SearchField(query, input.SearchFieldOptions{Placeholder: o.Placeholder})
		q := strings.ToLower(strings.TrimSpace(*query))
		var hits []int
		for i, p := range prompts {
			hay := strings.ToLower(p.Title + "\n" + p.Body + "\n" + p.Tag)
			if q == "" || strings.Contains(hay, q) {
				hits = append(hits, i)
			}
		}
		// TODO(mygo 1.0): .MaxHeight(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
			if len(hits) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				empty := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(6)))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(empty, s.Transform{}, 0).Children(func() {
					ui.Icon(icon.Must("search-x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty)
				})
				return
			}
			for n, i := range hits {
				p := prompts[i]
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(p.Title)
				on := i == *chosen
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(p.Title).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Align(s.Start), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(b, s.Transform{Y: t.Space(1)}, time.Duration(n)*25*time.Millisecond)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				bg := s.Palette.SurfaceHover.Alpha(unit(b.Hovered()))
				if on {
					bg = s.Palette.Accent.Alpha(0.1)
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must("message-square-text")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
						ui.Text(p.Title).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
						if p.Tag != "" {
							tag(p.Tag)
						}
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(p.Body).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if !on {
						*chosen = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("PromptLibrary", "selected", "index", i)
					}
				})
			}
		})
	})
	return root, field
}
