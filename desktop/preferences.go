package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PrefTab is a preferences pane's name and icon.
type PrefTab struct{ Name, Icon string }

// Preferences is a window of icon tabs; cue Select.
func Preferences(tabs []PrefTab, picked *int, body func()) ui.Element {
	c := ui.Current()
	names := make([]string, len(tabs))
	for i, tb := range tabs {
		if tb.Icon == "" {
			panic(fmt.Sprintf("desktop: Preferences tab %q needs an icon", tb.Name))
		}
		names[i] = tb.Name
	}
	unique("Preferences", names)
	if len(tabs) == 0 || picked == nil || *picked < 0 || *picked >= len(tabs) || body == nil {
		panic(fmt.Sprintf("desktop: Preferences needs tabs, a picked one and a body, got %d tabs", len(tabs)))
	}
	t := c.Theme()
	root := window().Role(ui.RoleGroup)
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			titleBar(tabs[*picked].Name, true, nil)
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Role(ui.RoleTabList).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Padding(0, t.Space(3), t.Space(2), t.Space(3))).Children(func() {
					for i, tb := range tabs {
						// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
						c.Key(strconv.Quote(tb.Name))
						on := i == *picked
						// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b := kit.Press(ui.ButtonBase().Label(tb.Name).Role(ui.RoleTab).Checked(on).Style(s.NoShrink(true), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						b.Background(b.AnimateColor("bg", s.Palette.Border.Alpha(0.5*unit(b.Hovered())).Mix(t.Border, unit(on)), ui.Snappy))
						ink := t.TextMuted.Mix(t.Accent, unit(on))
						b.Children(func() {
							// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
								// TODO(mygo 1.0): .TextColor(b.AnimateColor("ink", ink, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								glyph(tb.Icon, 20).Style(s.TextColor(b.AnimateColor("ink", ink, ui.Snappy)))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.Accent, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(tb.Name).Style(s.FontSize(t.Rem(0.7)), s.TextColor(t.Text.Mix(t.Accent, unit(on))), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
							})
						})
						// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
						if b.Clicked() && !on {
							*picked = i
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("Preferences", "pane", "index", i)
						}
					}
				})
			})
		})
		c.Key(strconv.Quote(tabs[*picked].Name))
		// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(5))), s.Transform{Y: t.Space(1)}, 0).Children(body)
	})
	return root
}
