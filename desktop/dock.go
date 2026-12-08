package desktop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DockApp is a dock app; a positive Badge shows.
type DockApp struct {
	Name, Icon string
	Running    bool
	Badge      int
}

// Dock magnifies under the pointer; clicks report; cue Tap.
func Dock(apps []DockApp, opened *string) ui.Element {
	c := ui.Current()
	names := make([]string, len(apps))
	for i, a := range apps {
		if a.Icon == "" || a.Badge < 0 {
			panic(fmt.Sprintf("desktop: Dock app %q needs an icon and a badge of 0 or more", a.Name))
		}
		names[i] = a.Name
	}
	unique("Dock", names)
	if len(apps) == 0 || opened == nil {
		panic("desktop: Dock needs apps and an opened name")
	}
	t := theme()
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.End), s.Padding(t.Space(1.5)), s.Radius(t.Space(4)), s.Background(t.
		SurfaceHover), s.BorderWidth(1), s.BorderColor(t.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.12)})).Role(ui.RoleToolbar)
	kit.Arrive(root, s.Transform{Y: t.Space(4)}, 0)
	hot := make([]*ui.Signal[bool], len(apps))
	// at 是这一刻指针下的格子：放大按它算距离，读数只发生在绘制期。
	at := func() int {
		for i, h := range hot {
			if h != nil && h.Get() {
				return i
			}
		}
		return -1
	}
	root.Children(func() {
		for i, a := range apps {
			b := ui.ButtonBase().Label(a.Name).Style(s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Start)).Style(s.Width(t.Space(11)), s.Height(t.Space(13))).Style(s.Origin(0.5, 1)).Key(strconv.Quote(a.Name))
			hot[i] = kit.Hover(b)
			grow := ui.AnimateTo(func() float32 {
				near := at()
				if near < 0 {
					return 1
				}
				switch max(i-near, near-i) {
				case 0:
					return 1.35
				case 1:
					return 1.15
				}
				return 1
			}, ui.Snappy)
			// 点击后弹一下：一次定时把 up 放下，高度由 bouncy 的动画跟。
			up := ui.NewSignal(false)
			lift := ui.AnimateTo(func() float32 { return -t.Space(3) * unit(up.Get()) }, ui.Bouncy)
			b.Style(ui.LivePose(ui.AnimatedPose{Scale: grow, Y: lift}))
			b.Children(func() {
				ui.Box().Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Children(func() {
					tile(a.Icon, t.Accent, t.Space(11)).Style(s.Background(t.Background), s.BorderWidth(1), s.BorderColor(t.Border), s.Radius(t.Radius*2))
					if a.Badge > 0 {
						ui.Box().Style(s.Position(s.Absolute), s.Right(-t.Space(1.5)), s.Top(-t.Space(1.5)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(t.Danger)).Style(s.Width(t.Space(5.5)), s.Height(t.Space(4))).
							Children(func() {
								ui.Text(strconv.Itoa(min(a.Badge, 99))).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.TextColor(t.AccentText), s.NoShrink(true), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
							})
					}
				})
				ui.Box().Style(s.Width(t.Space(1)), s.Height(t.Space(1))).Style(s.Margin(t.Space(0.75), 0, 0, 0), s.Radius(999), s.Background(t.Text.Alpha(0.6*unit(a.Running))))
			})
			b.OnClick(func() {
				*opened = a.Name
				up.Set(true)
				c.After(180*time.Millisecond, func() { up.Set(false) })
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Dock", "opened", "index", i)
			})
		}
	})
	return root
}
