package overlay

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Notice is one notification.
type Notice struct {
	Title, Text string
	Unread      bool
}

// NoticeGroup is a titled group of notices.
type NoticeGroup struct {
	Title   string
	Notices []Notice
}

// NotificationPanelOptions tune a NotificationPanel.
type NotificationPanelOptions struct {
	// Empty shows when there are no notices.
	Empty string
}

// NotificationPanel is a bell opening grouped notices.
func NotificationPanel(label string, groups []NoticeGroup, open *bool, o NotificationPanelOptions) ui.Element {
	c := ui.Current()
	if label == "" || open == nil {
		panic(fmt.Sprintf("overlay: NotificationPanel %q needs open", label))
	}
	unread, total := 0, 0
	for _, g := range groups {
		if g.Title == "" {
			panic(fmt.Sprintf("overlay: NotificationPanel %q groups need titles", label))
		}
		for _, n := range g.Notices {
			total++
			if n.Unread {
				unread++
			}
		}
	}
	def(&o.Empty, "You're all caught up")
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	root.Children(func() {
		bell := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		bell.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(*open || bell.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("bell")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			if unread > 0 {
				badge := ui.Box().Style(s.Position(s.Absolute), s.Top(t.Space(0.5)), s.InsetEnd(t.Space(0.5)), s.Padding(0, t.Space(1)), s.Radius(999), s.Background(s.Palette.
					Danger), s.TextColor(s.Palette.
					AccentText), s.FontSize(t.Rem(0.65))).Key("count")
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(badge, s.Transform{Scale: 0.4}, 0).Children(func() {
					kit.Numeric(strconv.Itoa(unread)).Style(s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
				})
			}
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		bell.OnClick(func() {
			*open = !*open
			root.SetChanged()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ui.PopoverBase(bell, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Width(t.Space(84))).Style(s.Padding(theme.InsetCard.Pad())).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
				if total == 0 {
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(s.Padding(t.Space(3)))
					return
				}
				for g, grp := range groups {
					if len(grp.Notices) == 0 {
						continue
					}
					kit.Muted(grp.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)), s.Padding(t.Space(1), t.Space(2))).Key(g)
					for i, n := range grp.Notices {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Start), s.Radius(t.Radius)).Children(func() {
							// TODO(mygo 1.0): .Margin(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Margin(t.Space(1.5), 0, 0, 0), s.NoShrink(true), s.Radius(999))
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
							dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(unit(n.Unread)) }, ui.Snappy).Get))
							// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
								ui.Text(n.Title).Style(s.FontWeight(s.Bold))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(n.Text).Style(s.FontSize(t.Rem(0.85)))
							})
						}).Key(fmt.Sprint(g, "/", i))
					}
				}
			})
		}).Dismissed() {
			root.SetChanged()
		}
	})
	if opened, _ := moved(root, *open, "NotificationPanel"); opened {
		sound.Play(sound.Open)
	}
	return root
}
