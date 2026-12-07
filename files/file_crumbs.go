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

// FileCrumbsOptions name the crumb menu action.
type FileCrumbsOptions struct{ Open string }

// FileCrumbs shows path crumbs with folder menus; cue Open.
func FileCrumbs(label string, parts []string, at *int, o FileCrumbsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(parts) == 0 || at == nil || *at < 0 || *at >= len(parts) {
		panic(fmt.Sprintf("files: FileCrumbs %q needs a path and a position", label))
	}
	for _, part := range parts {
		if part == "" {
			panic(fmt.Sprintf("files: FileCrumbs %q parts must not be empty", label))
		}
	}
	def(&o.Open, "Open")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(0.5)), s.Align(s.Center)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, part := range parts {
			// Keyed by the path prefix: a new path, new crumbs.
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(fmt.Sprintf("%q", parts[:i+1]))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(0.5)), s.Align(s.Center)).Children(func() {
				if i > 0 {
					// TODO(mygo 1.0): .TextColor(s.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(icon.Must("chevron-right")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
				}
				on := i == *at
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(part).Style(s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)).Checked(on))
				kit.Stagger(root, b, i)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on)), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must("folder")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.NoShrink(true), s.TextColor(s.Palette.Warning))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						txt := ui.Text(part).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
						if on {
							// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
							txt.Bold()
						}
						ch := ui.Icon(icon.Must("chevron-down")).Size(12, 12).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
						// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						ch.Style(ui.LiveOpacity(ch.AnimateTo("hover", 0.4+0.6*unit(b.Hovered()), ui.Snappy)))
					})
				})
				b.Menu(func(m *ui.Menu) {
					if m.Item(o.Open).Chosen() && *at != i {
						*at = i
						root.SetChanged()
						sound.Play(sound.Open)
						kit.Log("FileCrumbs", "opened", "depth", i)
					}
				})
			})
		}
	})
	return root
}
