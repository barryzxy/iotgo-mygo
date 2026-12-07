package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TitleTabsOptions word the new-tab button.
type TitleTabsOptions struct{ New string }

// TitleTabs are tabs in a title bar; cue Select.
func TitleTabs(tabs []string, picked *int, o TitleTabsOptions) (root, add ui.Element) {
	c := ui.Current()
	def(&o.New, "New tab")
	unique("TitleTabs", tabs)
	if len(tabs) == 0 || picked == nil || *picked < 0 || *picked >= len(tabs) {
		panic(fmt.Sprintf("desktop: TitleTabs needs tabs and a picked one, got %d tabs", len(tabs)))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.End), s.Padding(t.Space(1.5), t.Space(2), 0, t.Space(2)), s.Background(s.Palette.
		SurfaceHover), s.BorderColor(s.Palette.
		Border), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleTabList)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	root.Children(func() {
		lights(true)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.End))
		strip.Children(func() {
			for i, name := range tabs {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(name))
				on := i == *picked
				// TODO(mygo 1.0): .MaxWidth(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.ButtonBase().Label(name).Role(ui.RoleTab).Checked(on).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MaxWidth(t.Space(48)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius, t.Radius, 0, 0))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.SurfaceHover.Mix(t.Border, 0.4*unit(b.Hovered())).Mix(t.Background, unit(on)), ui.Snappy))
				b.Children(func() {
					ink := t.TextMuted.Mix(t.Text, unit(on))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(b.AnimateColor("ink", ink, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.78)), s.TextColor(b.AnimateColor("ink", ink, ui.Snappy)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*picked = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("TitleTabs", "picked", "index", i)
				}
			}
		})
		c.Key("add")
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		add = kit.Press(ui.ButtonBase().Label(o.New).Style(s.NoShrink(true), s.Padding(t.Space(1.5)), s.Margin(0, 0, t.Space(1), 0), s.Radius(999)))
		add.Background(add.AnimateColor("bg", s.Palette.Border.Alpha(0.6*unit(add.Hovered())), ui.Snappy))
		add.Children(func() { glyph("plus", 14).Style(s.TextColor(s.Palette.TextMuted)) })
		if add.Clicked() {
			sound.Play(sound.Tap)
			kit.Log("TitleTabs", "new tab")
		}
	})
	return root, add
}
