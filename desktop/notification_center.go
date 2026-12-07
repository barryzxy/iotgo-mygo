package desktop

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DesktopNote is one notification.
type DesktopNote struct {
	ID, App, Icon, Title, Text string
	Time                       time.Time
}

// NotificationCenterOptions word the panel; Time is a layout.
type NotificationCenterOptions struct{ Title, Clear, Empty, Time string }

// NotificationCenter lists notifications by app; clear cues Delete.
func NotificationCenter(notes []DesktopNote, o NotificationCenterOptions) (root, clear ui.Element) {
	c := ui.Current()
	def(&o.Title, "Notifications")
	def(&o.Clear, "Clear all")
	def(&o.Empty, "No notifications")
	def(&o.Time, "15:04")
	ids := make([]string, len(notes))
	var apps []string
	for i, n := range notes {
		if strings.TrimSpace(n.App) == "" || n.Icon == "" || strings.TrimSpace(n.Title) == "" {
			panic(fmt.Sprintf("desktop: NotificationCenter note %q needs an app, an icon and a title", n.ID))
		}
		ids[i] = n.ID
		if !slices.Contains(apps, n.App) {
			apps = append(apps, n.App)
		}
	}
	unique("NotificationCenter", ids)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{X: t.Space(4)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			clear = kit.Press(ui.ButtonBase().Label(o.Clear).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999)).Disabled(len(notes) == 0))
			clear.Background(clear.AnimateColor("bg", t.Background.Mix(t.Border, unit(clear.Hovered())), ui.Snappy))
			clear.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Clear).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
			})
			if clear.Clicked() {
				sound.Play(sound.Delete)
				kit.Log("NotificationCenter", "cleared", "count", len(notes))
			}
		})
		if len(notes) == 0 {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(8), 0)).Children(func() {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph("bell-off", 24).Style(s.TextColor(s.Palette.TextMuted)), s.Transform{Scale: 0.7}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
			})
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		groups := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
		groups.Children(func() {
			for gi, app := range apps {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(app))
				var mine []DesktopNote
				for _, n := range notes {
					if n.App == app {
						mine = append(mine, n)
					}
				}
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				g := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				kit.Stagger(groups, g, gi).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(0, t.Space(1))).Children(func() {
						glyph(mine[0].Icon, 14).Style(s.TextColor(s.Palette.TextMuted))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(app).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						kit.Chip(strconv.Itoa(len(mine)), s.Palette.TextMuted)
					})
					for _, n := range mine {
						c.Key(strconv.Quote(n.ID))
						// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Shadow(s.Palette.Text.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start), s.Padding(t.Space(3)), s.Radius(t.Radius*1.5), s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.Palette.
							Text.Alpha(0.06)})).Children(func() {
							tile(n.Icon, s.Palette.Accent, t.Space(8))
							// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
								// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Text(n.Title).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
									if !n.Time.IsZero() {
										// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
										// TODO(mygo 1.0): .MaxWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
										kit.Muted(n.Time.Format(o.Time)).Style(s.FontSize(t.Rem(0.68)), s.NoShrink(true), s.MaxWidth(t.Space(20)), s.SingleLine(true))
									}
								})
								if n.Text != "" {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Muted(n.Text).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.MaxLines(2), s.Wrap(true))
								}
							})
						})
					}
				})
			}
		})
	})
	return root, clear
}
