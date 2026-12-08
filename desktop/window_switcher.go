package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwitchWindow is an open window: its app, title and icon.
type SwitchWindow struct{ App, Title, Icon string }

// WindowSwitcherOptions word the next button.
type WindowSwitcherOptions struct{ Next string }

// WindowSwitcher is an alt-tab strip; next cycles; cue Tick.
func WindowSwitcher(windows []SwitchWindow, current *int, o WindowSwitcherOptions) (root, next ui.Element) {
	def(&o.Next, "Next window")
	titles := make([]string, len(windows))
	for i, w := range windows {
		if w.Icon == "" || w.App == "" {
			panic(fmt.Sprintf("desktop: WindowSwitcher window %q needs an app and an icon", w.Title))
		}
		titles[i] = w.Title
	}
	unique("WindowSwitcher", titles)
	if len(windows) == 0 || current == nil || *current < 0 || *current >= len(windows) {
		panic(fmt.Sprintf("desktop: WindowSwitcher needs windows and a current one, got %d", len(windows)))
	}
	t := theme()
	at := host(current)
	pick := func(i int) {
		at.Set(i)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("WindowSwitcher", "current", "index", i)
	}
	root = ui.Column().Style(s.Gap(t.Space(3)), s.Padding(t.Space(3)), s.Radius(t.Radius*2), s.Background(t.SurfaceHover.Alpha(0.96)), s.BorderWidth(1), s.BorderColor(t.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)}), s.Align(s.Center)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Scale: 0.95}, 0)
	root.Children(func() {
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.MaxWidth(t.Space(120))).Children(func() {
			ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
				for i, w := range windows {
					on := func() bool { return at.Get() == i }
					b := ui.ButtonBase().Label(w.Title).Checked(on).Style(s.Padding(t.Space(2)), s.Radius(t.Radius*1.5), s.BorderWidth(2), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Alpha(unit(on())) }, ui.Snappy).Get)).Key(strconv.Quote(w.Title))
					bHot := kit.Hover(b)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Border.Alpha(0.5*unit(bHot.Get())).Mix(t.Accent.Alpha(0.12), unit(on()))
					}, ui.Snappy).Get))
					b.Children(func() {
						ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							thumb := ui.Box().Style(s.Width(t.Space(22)), s.Height(t.Space(15))).Style(s.Radius(t.Radius), s.Background(t.Background), s.BorderWidth(1), s.BorderColor(t.Border), s.Align(s.Center), s.Justify(s.Center))
							thumb.Draw(func(p *ui.Painter, r ui.Rect) {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: t.Space(2.5)}, t.SurfaceHover, 0)
								for k := range 3 {
									p.Fill(ui.Rect{X: r.X + t.Space(2), Y: r.Y + t.Space(4) + float32(k)*t.Space(2), W: r.W * (0.7 - 0.15*float32(k)), H: t.Space(0.75)}, t.Border, 999)
								}
							})
							thumb.Children(func() {
								tile(w.Icon, t.Accent, t.Space(8)).Style(s.Background(t.Background), s.BorderWidth(1), s.BorderColor(t.Border))
							})
							ui.Text(w.App).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(22)), s.SingleLine(true))
						})
					})
					b.OnClick(func() {
						if at.Peek() != i {
							pick(i)
						}
					})
				}
			})
		})
		kit.Arrive(kit.Muted(func() string { return windows[at.Get()].Title }).Style(s.FontSize(t.Rem(0.78)), s.MaxWidth(t.Space(100)), s.SingleLine(true)), s.Transform{Y: t.Space(1)}, 0).Key("current")
		next = kit.Press(ui.ButtonBase().Label(o.Next).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999)).Disabled(len(windows) < 2)).Key("next")
		nextHot := kit.Hover(next)
		next.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.Border, unit(nextHot.Get())) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(t.Border))
		next.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Text(o.Next).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				glyph("arrow-right", 12)
			})
		})
		next.OnClick(func() {
			if len(windows) > 1 {
				pick((at.Peek() + 1) % len(windows))
			}
		})
	})
	return root, next
}
