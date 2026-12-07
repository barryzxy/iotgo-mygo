package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectAction is a bulk selection action.
type SelectAction uint8

// Bulk actions.
const (
	SelectNone SelectAction = iota
	SelectDownload
	SelectDelete
	SelectClear
)

// SelectBarOptions word the bar; Format takes the count.
type SelectBarOptions struct {
	Format, Download, Delete, Clear string
}

// SelectBar is a selection count with actions; cue Tap.
func SelectBar(count int, action *SelectAction, o SelectBarOptions) ui.Element {
	c := ui.Current()
	if count <= 0 || action == nil || *action > SelectClear {
		panic(fmt.Sprintf("files: SelectBar needs a positive count and a known action, got %d", count))
	}
	def(&o.Format, "%d selected")
	def(&o.Download, "Download")
	def(&o.Delete, "Delete")
	def(&o.Clear, "Clear")
	t := c.Theme()
	bg, fg := inverse(t)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Center), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(2)), s.Radius(999), s.Background(bg), s.TextColor(fg), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).
		Label(fmt.Sprintf(o.Format, count))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(4), Scale: 0.96}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(2), 0, 0)).Children(func() {
			ui.Icon(icon.Must("square-check")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Accent))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf(o.Format, count).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		// TODO(mygo 1.0): .Background(fg.Alpha(0.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Size(1, t.Space(5)).Style(s.Background(fg.Alpha(0.2)))
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, it := range []struct {
			name, glyph string
			action      SelectAction
			ink         s.Color
		}{{o.Download, "download", SelectDownload, fg}, {o.Delete, "trash-2", SelectDelete, t.Danger.Mix(fg, 0.25)}, {o.Clear, "x", SelectClear, fg}} {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(it.action)
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(it.name).Style(s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(999)))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Background(b.AnimateColor("bg", fg.Alpha(0.12*unit(b.Hovered())), ui.Snappy)).TextColor(it.ink)
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must(it.glyph)).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(it.name).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): this handler changes *action, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*action = it.action
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("SelectBar", "action", "action", int(it.action), "count", count)
			})
		}
	})
	return root
}

// inverse is the dark bar palette, falling back per field.
func inverse(t *ui.Theme) (bg, fg s.Color) {
	bg, fg = t.Inverse, t.InverseText
	if bg.A == 0 {
		bg = t.Text
	}
	if fg.A == 0 {
		fg = t.Background
	}
	return bg, fg
}
