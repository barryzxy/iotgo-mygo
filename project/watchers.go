package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WatchersOptions word the toggle; You joins the avatars while watching.
type WatchersOptions struct{ Watch, Watching, You, One, Many, None string }

// Watchers toggles watching and shows avatars; cue Toggle.
func Watchers(people []string, watching *bool, o WatchersOptions) ui.Element {
	c := ui.Current()
	if watching == nil {
		panic("project: Watchers needs watching state")
	}
	def(&o.Watch, "Watch")
	def(&o.Watching, "Watching")
	def(&o.You, "You")
	def(&o.One, "1 watcher")
	def(&o.Many, "%d watchers")
	def(&o.None, "No watchers yet")
	unique("Watchers", append([]string{o.You}, people...))
	t := ui.Untrack(c.Theme)
	// 1.0 的视图只装配一次，宿主的 *bool 退成一条信号：头像、计数与按钮都念它，
	// 开关一拨就整块跟着换，而不是像旧写法那样等下一轮重建。
	on := ptrBool(watching)
	names := func() []string {
		if on.Get() {
			return append([]string{o.You}, people...)
		}
		return people
	}
	count := func() string {
		switch n := len(names()); {
		case n == 1:
			return o.One
		case n > 1:
			return fmt.Sprintf(o.Many, n)
		}
		return o.None
	}
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)))
	root.Children(func() {
		// 头像组每次重做：人数与名单都随开关走，重做的是那几个圆点，不碰焦点。
		ui.Dynamic(func() {
			if list := names(); len(list) > 0 {
				display.AvatarGroup(list, display.AvatarGroupOptions{Max: 4})
			}
		})
		kit.Muted(count).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		b := kit.Press(ui.ButtonBase().Label(func() string {
			if on.Get() {
				return o.Watching
			}
			return o.Watch
		}).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.NoShrink(true)).Checked(on.Get)).Key("toggle")
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.14), unit(on.Get()))
		}, ui.Snappy).Get))
		b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on.Get())) }, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			// 图标与文字随开关重做；包在按钮里面，按钮本身不动，焦点也就还在。
			ui.Dynamic(func() {
				mark, text := "eye", o.Watch
				if on.Get() {
					mark, text = "eye-off", o.Watching
				}
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					kit.Arrive(glyph(mark, 14), s.Transform{Scale: 0.6}, 0)
					ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
		})
		b.OnClick(func() {
			on.Set(!on.Peek())
			sound.Play(sound.Toggle)
			kit.Log("Watchers", "toggled", "watching", on.Peek())
		})
	})
	return root
}
