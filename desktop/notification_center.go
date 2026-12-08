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
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{X: t.Space(4)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			clear = kit.Press(ui.ButtonBase().Label(o.Clear).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999)).Disabled(len(notes) == 0))
			clear.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.Border, unit(clear.Hovered())) }, ui.Snappy).Get))
			clear.Children(func() {
				ui.Text(o.Clear).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
			})
			clear.OnClick(func() {
				sound.Play(sound.Delete)
				kit.Log("NotificationCenter", "cleared", "count", len(notes))
			})
		})
		if len(notes) == 0 {
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(8), 0)).Children(func() {
				kit.Arrive(glyph("bell-off", 24).Style(s.TextColor(s.Palette.TextMuted)), s.Transform{Scale: 0.7}, 0)
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
			})
			return
		}
		groups := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
		groups.Children(func() {
			for gi, app := range apps {
				c.Key(strconv.Quote(app))
				var mine []DesktopNote
				for _, n := range notes {
					if n.App == app {
						mine = append(mine, n)
					}
				}
				g := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				kit.Stagger(groups, g, gi).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(0, t.Space(1))).Children(func() {
						glyph(mine[0].Icon, 14).Style(s.TextColor(s.Palette.TextMuted))
						kit.Muted(app).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						kit.Chip(strconv.Itoa(len(mine)), s.Palette.TextMuted)
					})
					for _, n := range mine {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start), s.Padding(t.Space(3)), s.Radius(t.Radius*1.5), s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.Palette.
							Text.Alpha(0.06)})).Children(func() {
							tile(n.Icon, s.Palette.Accent, t.Space(8))
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
									ui.Text(n.Title).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
									if !n.Time.IsZero() {
										kit.Muted(n.Time.Format(o.Time)).Style(s.FontSize(t.Rem(0.68)), s.NoShrink(true), s.MaxWidth(t.Space(20)), s.SingleLine(true))
									}
								})
								if n.Text != "" {
									kit.Muted(n.Text).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.MaxLines(2), s.Wrap(true))
								}
							})
						}).Key(strconv.Quote(n.ID))
					}
				})
			}
		})
	})
	return root, clear
}
