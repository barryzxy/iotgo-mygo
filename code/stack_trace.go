package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StackTraceOptions word the toggle, "%d" taking the count.
type StackTraceOptions struct {
	More, Less string
}

var frameFold = ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Collapse: true}, Exit: &ui.Motion{Collapse: true}}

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
	t := c.Theme()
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
				if !*open && !closed(i) {
					continue
				}
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3))).Transition(frameFold).Key(i)
				kit.Stagger(root, row, i).Children(func() { frameRow(f) })
			}
		})
		if hidden > 0 {
			label := fmt.Sprintf(o.More, hidden)
			if *open {
				label = o.Less
			}
			toggle = kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(3)), s.BorderColor(s.Palette.
				Border), s.BorderWidth(1, 0, 0, 0)))
			toggle.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(toggle.Hovered())) }, ui.Snappy).Get)).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ch := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
					ch.Style(s.Rotate(90 * ch.AnimateTo("turn", unit(*open), ui.Snappy)))
					kit.Muted(label).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			})
		}
	})
	toggle.OnClick(func() {
		if hidden > 0 {
			*open = !*open
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("StackTrace", "open", *open, "frames", len(list))
		}
	})
	return root
}

// frameRow shows a frame: package, name, file and line.
func frameRow(f StackFrame) {
	c := ui.Current()
	t := c.Theme()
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
