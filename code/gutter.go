package code

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GutterOptions word each line's toggle, "%d" taking the line.
type GutterOptions struct {
	Toggle string
}

// Gutter shows code whose line numbers toggle breakpoints.
func Gutter(lang, code string, breakpoints *[]int, o GutterOptions) ui.Element {
	c := ui.Current()
	if code == "" || breakpoints == nil {
		panic("code: Gutter needs code and breakpoints")
	}
	lines := linesOf(code)
	for _, b := range *breakpoints {
		if b < 1 || b > len(lines) {
			panic(fmt.Sprintf("code: Gutter breakpoints must be lines from 1 to %d", len(lines)))
		}
	}
	def(&o.Toggle, "Breakpoint on line %d")
	t := ui.Untrack(c.Theme)
	digits := float32(len(strconv.Itoa(len(lines))))
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(t.Space(2), 0)).
		Role(ui.RoleGroup).Label(lang)
	kit.Arrive(root, s.Transform{}, 0)
	h := newHighlighter(lang)
	state := uint64(0)
	// 断点归宿主；行只读信号，点击写宿主时同时把新表放进信号，
	// 这样行不必等下一次重建就能变色。
	bps := ui.NewSignalFunc(slices.Clone(*breakpoints), slices.Equal)
	root.Children(func() {
		for i, line := range lines {
			n := i + 1

			var spans []ui.Span
			spans, state = h.line(state, line)
			on := func() bool { return slices.Contains(bps.Get(), n) }
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(3), 0, t.Space(1))).Key(n)

			row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0.1 * unit(on())) }, ui.Snappy).Get))
			row.Children(func() {
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Toggle, n)).Checked(on).Style(s.Width(t.Space(2*digits+6)), s.NoShrink(true), s.Padding(0, t.Space(1)), s.Radius(t.Radius)))
				bHot := kit.Hover(b)
				b.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						dot := ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999))
						// 圆点的大小跟断点开关走：动画值在装配时造一次，样式读它。
						k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
						dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(max(unit(on()), 0.35*unit(bHot.Get()))) }, ui.Snappy).Get)).Style(s.ScaleX(func() float32 { return 0.6 + 0.4*k.Get() }), s.ScaleY(func() float32 { return 0.6 + 0.4*k.Get() }))
						num := kit.Numeric(strconv.Itoa(n)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.TextAlign(s.End))
						num.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return s.Palette.TextMuted.Alpha(0.7).Mix(t.Danger, unit(on())) }, ui.Snappy).Get))
					})
				})
				ui.Spans(spans).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.LineHeight(1.6), s.Grow(1), s.MinWidth(0), s.Wrap(true))
				b.OnClick(func() {
					var next []int
					if on() {
						next = slices.DeleteFunc(slices.Clone(bps.Peek()), func(v int) bool { return v == n })
					} else {
						next = append(slices.Clone(bps.Peek()), n)
					}
					*breakpoints = next
					bps.Set(next)
					sound.Play(sound.Toggle)
					kit.Log("Gutter", "breakpoints", "count", len(*breakpoints))
				})
			})
		}
	})
	return root
}
