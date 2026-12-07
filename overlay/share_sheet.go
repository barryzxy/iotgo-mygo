package overlay

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShareTarget is a label and Lucide icon.
type ShareTarget struct{ Label, Icon string }

// ShareSheetOptions tune a ShareSheet.
type ShareSheetOptions struct {
	Copy, Copied string
}

// ShareSheet offers targets and a link to copy.
func ShareSheet(title, link string, targets []ShareTarget, chosen *int, open *bool, o ShareSheetOptions) ui.Element {
	c := ui.Current()
	if title == "" || link == "" || len(targets) == 0 || chosen == nil || open == nil || *chosen < -1 || *chosen >= len(targets) {
		panic(fmt.Sprintf("overlay: ShareSheet %q needs a link, targets, a choice or -1, and open", title))
	}
	for _, s := range targets {
		if s.Label == "" {
			panic(fmt.Sprintf("overlay: ShareSheet %q targets need labels", title))
		}
		icon.Must(s.Icon)
	}
	def(&o.Copy, "Copy link")
	def(&o.Copied, "Copied")
	t := c.Theme()
	root := ui.Box()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	copied := ui.Local(root, "copied", func() time.Time { return time.Time{} })
	now := c.Now()
	// TODO(mygo 1.0): .IsZero is not in 1.0: see docs/ui/migration.md
	fresh := !copied.IsZero() && now.Sub(*copied) < 1500*time.Millisecond
	if fresh {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
		// TODO(mygo 1.0): .Add is not in 1.0: see docs/ui/migration.md
		c.After(copied.Add(1500 * time.Millisecond).Sub(now))
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if side(open, title, bottom(), style.Transform{Y: t.Space(60)}, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)))
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(3))).FocusGroup(ui.Horizontal).Children(func() {
			for i, s := range targets {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Width(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(s.Label).Style(style.Width(t.Space(18)), style.Padding(t.Space(1)), style.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
						// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Size(t.Space(12), t.Space(12)).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Accent.Alpha(0.12))).Children(func() {
							ui.Icon(icon.Must(s.Icon)).Size(theme.IconSizePx, theme.IconSizePx).Style(style.TextColor(style.Palette.Accent))
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(s.Label).Style(style.FontSize(t.Rem(0.8)), style.SingleLine(true))
					})
				})
				// TODO(mygo 1.0): this handler changes *chosen, *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*chosen, *open = i, false
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("ShareSheet", "shared", "index", i)
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border)).Children(func() {
			kit.Muted(link).Style(style.Grow(1), style.SingleLine(true))
			word := o.Copy
			if fresh {
				word = o.Copied
			}
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(o.Copy).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius)))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Background(b.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
				ui.Text(word).Style(style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
			// TODO(mygo 1.0): this handler changes *copied, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				c.WriteClipboard(link)
				*copied = now
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(1500 * time.Millisecond)
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("ShareSheet", "copied")
			})
		})
	}) {
		root.SetChanged()
	}
	moved(root, *open, "ShareSheet")
	return root
}
