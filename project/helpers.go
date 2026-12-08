// Package project holds task management components.
package project

import (
	"fmt"
	"hash/fnv"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Task is one project task; Assignee and Due are optional.
type Task struct {
	ID, Title, Assignee, Due string
	Labels                   []string
	Done                     bool
}

// PriorityLevel is a task priority.
type PriorityLevel uint8

const (
	Urgent PriorityLevel = iota
	High
	Medium
	Low
)

// TaskStatus is a task state.
type TaskStatus uint8

const (
	Todo TaskStatus = iota
	Doing
	Done
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

// ptrString 把宿主的 *string 映成一条信号给 1.0 的输入控件用：控件只认信号，
// 组件自己持有这条信号，宿主指针退化成它的一个视图——变化经 Watch 抄回去，
// 界面上（Disabled、样式绑定）读到的都是同一份值。
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("project: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// ptrBool 是 ptrString 的布尔版，给开关用。
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("project: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// ptrInt 是 ptrString 的整数版，给「选中第几个」这类单选值用。
func ptrInt(ptr *int) *ui.Signal[int] {
	if ptr == nil {
		panic("project: nil int state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ int) { *ptr = v })
	return sig
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// percent rounds a share; 100 only when full.
func percent(v float64) int {
	if v < 1 {
		return min(99, int(math.Round(v*100)))
	}
	return int(math.Round(v * 100))
}

func validTask(component string, task Task) {
	if task.ID == "" || task.Title == "" {
		panic(fmt.Sprintf("project: %s has a task %q without ID or title", component, task.ID))
	}
}

func priorityText(level PriorityLevel, urgent, high, medium, low string) string {
	switch level {
	case Urgent:
		return urgent
	case High:
		return high
	case Medium:
		return medium
	default:
		return low
	}
}

func statusText(status TaskStatus, todo, doing, done string) string {
	switch status {
	case Todo:
		return todo
	case Doing:
		return doing
	default:
		return done
	}
}

// priorityLook is a level's icon and ink.
func priorityLook(t *ui.Theme, level PriorityLevel) (string, style.Color) {
	switch level {
	case Urgent:
		return "flame", t.Danger
	case High:
		return "chevrons-up", t.Warning
	case Medium:
		return "equal", t.Accent
	}
	return "chevrons-down", t.TextMuted
}

// statusLook is a status's icon and ink.
func statusLook(t *ui.Theme, status TaskStatus) (string, style.Color) {
	switch status {
	case Doing:
		return "circle-dot", t.Accent
	case Done:
		return "circle-check", t.Success
	}
	return "circle-dashed", t.TextMuted
}

// labelInk colors a label by its name, the same everywhere.
func labelInk(t *ui.Theme, name string) style.Color {
	h := fnv.New32a()
	h.Write([]byte(name))
	return []style.Color{t.Accent, t.Success, t.Warning, t.Danger}[h.Sum32()%4]
}

func progress(value float64, color style.Color) ui.Element {
	return progressOf(func() float64 { return value }, func() style.Color { return color })
}

// progressOf is progress whose fill and ink come from bindings: the bar is
// made once, and a value that moves slides it instead of remaking it.
func progressOf(value func() float64, color func() style.Color) ui.Element {
	c := ui.Current()
	// 装配那一轮读一次只为校验：函数一般念着信号，构建体里不必让它们成为依赖。
	if v := ui.Untrack(value); v < 0 || v > 1 || !finite(v) {
		panic("project: progress must be in [0,1]")
	}
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Overflow(style.Clip), style.Background(style.Palette.SurfaceHover))
	// 1.0 把动画从元素上摘了下来：宽度与颜色各是一条自己跟着目标走的动画值，
	// 绘制回调读它们，元素不再持有「progress」「ink」这样的名字。
	w := ui.AnimateTo(func() float32 { return float32(value()) }, ui.Smooth)
	tint := ui.AnimateColorTo(color, ui.Snappy)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w.Get(), H: r.H}, tint.Get(), 999)
	}))
	return bar
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return kit.Arrive(kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup), style.Transform{Y: t.Space(2)}, 0)
}

// glyph is a small icon in the current text color.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// pill is a choice chip tinted by ink while on; on is read every frame,
// so the chip can follow a signal instead of a value frozen at build time.
func pill(label string, on func() bool, ink style.Color, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1), t.Space(2.5)), style.Radius(999), style.NoShrink(true)).Checked(on))
	bHot := kit.
		Hover(b)

	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(ink.Alpha(0.14), unit(on()))
	}, ui.Snappy).Get))
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(ink, unit(on())) }, ui.Snappy).Get))
	b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(ink, unit(on())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(content)
	})
}

// tile is a tinted rounded icon square.
func tile(name string, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() { glyph(name, 16) })
}

// tag is a small rounded label in ink, as wide as it needs.
func tag(text string, ink style.Color) ui.Element {
	return fitTag(text, ink, func() float32 { return math.MaxFloat32 })
}

// fitTag is a tag at most room wide.
//
// 上限读的是函数而不是数值：装配那一轮卡片还没量过，room 只会是 0，
// 把 0 钉进 MaxWidth 这张标签就永远只有几个像素宽。
func fitTag(text string, ink style.Color, room func() float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	limit := func() float32 { return min(t.Space(40), max(0, room()-t.Space(5.5))) }
	return ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(0.25), t.Space(1.5)), style.Radius(999), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() {
		ui.Box().Style(style.Width(t.Space(1.5)), style.Height(t.Space(1.5))).Style(style.NoShrink(true), style.Radius(999), style.Background(ink))
		ui.Text(text).Style(style.FontSize(t.Rem(0.65)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(limit), style.SingleLine(true))
	})
}

// unique panics when names repeat or are empty.
func unique(component string, names []string) {
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			panic(fmt.Sprintf("project: %s has an empty or repeated %q", component, name))
		}
		seen[name] = true
	}
}
