package desktop

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LaunchApp is an app in the launcher grid.
type LaunchApp struct{ Name, Icon, Category string }

// LauncherOptions word the search.
type LauncherOptions struct{ Placeholder, Empty string }

// Launcher is an app grid filtered by query; cue Select.
func Launcher(apps []LaunchApp, query, picked *string, o LauncherOptions) ui.Element {
	c := ui.Current()
	def(&o.Placeholder, "Search apps")
	def(&o.Empty, "No apps match")
	names := make([]string, len(apps))
	for i, a := range apps {
		if a.Icon == "" {
			panic(fmt.Sprintf("desktop: Launcher app %q needs an icon", a.Name))
		}
		names[i] = a.Name
	}
	unique("Launcher", names)
	if query == nil || picked == nil {
		panic("desktop: Launcher needs a query and a picked app")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := window().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		frame := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
		frame.Children(func() {
			glyph("search", 16).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInputBase(query).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.FontSize(t.Rem(0.86)), s.Grow(1), s.MinWidth(0))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			in.OnChange(func() {
				root.SetChanged()
				kit.Log("Launcher", "query", "runes", utf8.RuneCountInString(*query))
			})
		})
		q := strings.TrimSpace(*query)
		var shown []LaunchApp
		for _, a := range apps {
			lo, _ := kit.IndexFold(a.Name, q)
			lc, _ := kit.IndexFold(a.Category, q)
			if q == "" || lo >= 0 || lc >= 0 {
				shown = append(shown, a)
			}
		}
		if len(shown) == 0 {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(8), 0)).Children(func() {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph("search-x", 24).Style(s.TextColor(s.Palette.TextMuted)), s.Transform{Scale: 0.7}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
			})
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(s.Columns(s.Repeat(4, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)))
		grid.Children(func() {
			for i, a := range shown {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(a.Name))
				on := a.Name == *picked
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(a.Name).Checked(on).Style(s.Padding(t.Space(2), t.Space(1)), s.Radius(t.Radius*1.5), s.Align(s.Center)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on))
				}, ui.Snappy).Get))
				kit.Stagger(grid, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.MinWidth(0)).Children(func() {
						tile(a.Icon, s.Palette.Accent, t.Space(12)).Style(s.Radius(t.Radius * 2))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(a.Name).Style(s.FontSize(t.Rem(0.74)), s.MinWidth(0), s.MaxWidth(t.Space(22)), s.TextAlign(s.Center), s.SingleLine(true))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if !on {
						*picked = a.Name
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Launcher", "picked")
					}
				})
			}
		})
	})
	return root
}
