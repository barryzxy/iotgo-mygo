package code

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StackTraceOptions word the toggle, "%d" taking the count.
type StackTraceOptions struct {
	More, Less string
}

// frameFold 收放库栈行：进出都折高度，所以尺寸归过渡管。
var frameFold = s.Of(
	s.Enter(s.Collapse(true)),
	s.Exit(s.Collapse(true)),
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true}),
)

// StackTrace shows an error over frames; open shows library frames.
func StackTrace(message string, list []StackFrame, open *bool, o StackTraceOptions) ui.Element {
	c := ui.Current()
	if message == "" || len(list) == 0 || open == nil {
		panic(fmt.Sprintf("code: StackTrace %q needs a message, frames and open", message))
	}
	frames("StackTrace", list)
	def(&o.More, "Show %d library frames")
	def(&o.Less, "Hide library frames")
	// Closed, app frames show; without any, the first does.
	app := slices.ContainsFunc(list, func(f StackFrame) bool { return f.App })
	closed := func(i int) bool { return list[i].App || !app && i == 0 }
	hidden := 0
	for i := range list {
		if !closed(i) {
			hidden++
		}
	}
	t := ui.Untrack(c.Theme)
	// 展开与否归宿主：轮询把宿主的写入搬进来，点击时同时写信号，当场就开。
	shown := live(func() bool { return *open })
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Role(ui.RoleGroup).Label(message)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	var toggle ui.Element
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2.5), t.Space(3)), s.Background(s.Palette.Danger.Alpha(0.08)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must("circle-x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
			ui.Text(message).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.Grow(1), s.MinWidth(0))
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			for i, f := range list {
				if closed(i) {
					kit.Stagger(root, ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3))).Key(i), i).
						Children(func() { frameRow(f) })
					continue
				}
				// 库栈行整行收放：Show 关掉时走 Exit 折高，父亲不用自己算位置。
				ui.Show(func() bool { return shown.Get() }, func() {
					kit.Stagger(root, ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3))).Style(frameFold).Key(i), i).
						Children(func() { frameRow(f) })
				})
			}
		})
		if hidden > 0 {
			// 文案跟着开关走：Read 把两条读法收成一个 getter。
			label := func() string {
				if shown.Get() {
					return o.Less
				}
				return fmt.Sprintf(o.More, hidden)
			}
			toggle = kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(3)), s.BorderColor(s.Palette.
				Border), s.BorderWidth(1, 0, 0, 0)))
			hot := kit.Hover(toggle)
			turn := ui.AnimateTo(func() float32 { return unit(shown.Get()) }, ui.Snappy)
			toggle.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(hot.Get()))
			}, ui.Snappy).Get)).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted)).
						Style(s.Rotate(func() float32 { return 90 * turn.Get() }))
					kit.Muted(label).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			})
		}
	})
	toggle.OnClick(func() {
		if hidden > 0 {
			*open = !*open
			shown.Set(*open)
			sound.Play(sound.Toggle)
			kit.Log("StackTrace", "open", *open, "frames", len(list))
		}
	})
	return root
}

// frameRow shows a frame: package, name, file and line.
func frameRow(f StackFrame) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	dot := s.Palette.Border
	if f.App {
		dot = s.Palette.Accent
	}
	ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(dot))
	pkg, name := splitFunc(f.Func)
	ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		kit.Muted(pkg).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
		fn := ui.Text(name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		if f.App {
			fn.Style(s.FontWeight(s.Bold))
		} else {
			fn.Style(s.TextColor(s.Palette.TextMuted))
		}
	})
	kit.Muted(fmt.Sprintf("%s:%d", f.File, f.Line)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.NoShrink(true))
}

// splitFunc cuts "net/http.(*conn).serve" after its package.
func splitFunc(fn string) (pkg, name string) {
	slash := strings.LastIndex(fn, "/") + 1
	if dot := strings.Index(fn[slash:], "."); dot >= 0 {
		return fn[:slash+dot+1], fn[slash+dot+1:]
	}
	return "", fn
}
