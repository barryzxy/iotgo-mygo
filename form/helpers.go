// Package form 是表单布局、字段与整表组件。
package form

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// primary 是强调色按钮，其表单会播放提示音。
func primary(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(3.5)), style.Radius(t.Radius))).
		Style(style.TextColor(style.Palette.AccentText))
	bHot := kit.Hover(b)
	pressed := kit.Pressed(b)
	// 颜色读两个信号，悬停与按下可重绘按钮面，
	// 无需表单再造这颗按钮。
	bg := func() style.Color {
		switch {
		case pressed.Get():
			return style.Palette.AccentPressed
		case bHot.Get():
			return style.Palette.AccentHover
		}
		return style.Palette.Accent
	}
	return b.Style(style.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
}

// plain 是次要按钮，其表单会播放提示音。
func plain[V ui.StringValue](label V) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius)))
	bHot := kit.Hover(b)
	bg := func() style.Color {
		if bHot.Get() {
			return style.Palette.Surface
		}
		return style.Palette.Surface.Alpha(0)
	}
	return b.Style(style.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
}

// cross 是移除按钮，其表单会播放提示音。
func cross(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
	bHot := kit.Hover(b)
	ink := func() style.Color {
		if bHot.Get() {
			return style.Palette.Danger
		}
		return style.Palette.TextMuted
	}
	return b.Style(style.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get)).Children(func() {
		ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
	})
}

// def 把空字符串字段设成英文默认文案。
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// blank 报告 s 是否只含空白。
func blank(s string) bool { return strings.TrimSpace(s) == "" }

// when 在 bad 时返回 msg，否则返回空串。
func when(bad bool, msg string) string {
	if bad {
		return msg
	}
	return ""
}

// ptrValue 把调用方指针镜像成控件可写的信号：
// 编辑落回指针，应用在外部的写入稍后也会进视图，因 1.0 视图只装配一次。
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("form: nil " + what + " state")
	}
	sig := ui.NewSignal(*ptr)
	last, alive := *ptr, true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(sig.Get, func(v, _ T) { *ptr, last = v, v })
	// 轮询是回写通道：已装配视图收不到应用自己的写入，
	// 表单销毁时轮询停止。
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := *ptr; v != last && v != sig.Peek() {
			sig.Set(v)
		}
	})
	return sig
}

// ptrString 镜像调用方字符串，供文本输入与选择器使用。
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrList 镜像调用方切片，表单控件原位改写切片：
// 每次编辑落回调用方切片，外部写入下一帧进信号。
func ptrList[T comparable](ptr *[]T) *ui.Signal[[]T] {
	if ptr == nil {
		panic("form: nil list state")
	}
	sig := ui.NewSignalFunc(slices.Clone(*ptr), slices.Equal)
	last, alive := slices.Clone(*ptr), true
	ui.OnCleanup(func() { alive = false })
	ui.WatchFunc(sig.Get, func(v, _ []T) { last, *ptr = slices.Clone(v), slices.Clone(v) }, slices.Equal)
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := slices.Clone(*ptr); !slices.Equal(v, last) {
			last = v
			sig.Set(v)
		}
	})
	return sig
}

// ptrInt 镜像调用方 int，供计数与所选下标使用。
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// ptrBool 镜像调用方 bool，供开关与勾选使用。
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrFloat 镜像调用方 float64，数字输入用 float64。
func ptrFloat(ptr *float64) *ui.Signal[float64] { return ptrValue(ptr, "float64") }

// ptrTime 镜像调用方时刻，供日期时间输入使用。
func ptrTime(ptr *time.Time) *ui.Signal[time.Time] { return ptrValue(ptr, "time") }

// mirror 在控件写回指针后把指针抄进信号，
// 供在指针上自持信号的控件使用。
func mirror[T any](sig *ui.Signal[T], ptr *T) func() {
	return func() { sig.Set(*ptr) }
}

// entry 是 FieldGroup，焦点离开后才显示校验问题。
func entry(label string, problem func() string, build func() ui.Element) ui.Element {
	// 视图只跑一次，离开时刻由处理程序记入信号，
	// 错误文案跟着信号走。
	left := ui.NewSignal(false)
	f := ui.Field(label, func() {
		in := build()
		in.OnFocusLeave(func() { left.Set(true) })
	}).Style(style.Width(style.Fill))
	f.Error(func() string {
		if !left.Get() {
			return ""
		}
		return problem()
	})
	return f.Element
}

// rows 在 n 变化时为每行保留稳定 key。
type rows struct {
	ids  []int
	next int
}

// keys 返回 n 个行 key，外部改动后重新编号。
func (r *rows) keys(n int) []int {
	if len(r.ids) != n {
		r.ids = r.ids[:0]
		for range n {
			r.ids = append(r.ids, r.next)
			r.next++
		}
	}
	return r.ids
}

// add 为新增末行追加一个 key。
func (r *rows) add() {
	r.ids = append(r.ids, r.next)
	r.next++
}

// reset 清空全部 key，下次 keys(n) 会为每行重新发号。
func (r *rows) reset() { r.ids = r.ids[:0] }

// at 返回 key 在行中的下标，已删则 -1。
func (r *rows) at(key int) int {
	for i, id := range r.ids {
		if id == key {
			return i
		}
	}
	return -1
}

// rowMotion 让行自上方滑入，移除时折叠滑出。
func rowMotion() []style.Attr {
	d := ui.Untrack(ui.Current().Theme).Space(2)
	return []style.Attr{
		style.Enter(style.Y(-d), style.Opacity(0)),
		style.Exit(style.Y(-d), style.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true}),
	}
}

// bar 是底部按钮行，隐藏时滑出父级裁剪区外。
func bar(shown func() bool, lead func(), back, ahead string) (backButton, aheadButton ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(theme.InsetCard.Pad()), style.Background(style.Palette.
		Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Disabled(func() bool { return !shown() })
	// 表单变脏条上移，变净条下移。姿势每帧跟 shown 标志走，
	// 不为标志重建整行：父级新得的行会播进入动画，
	// 调用方若重建条会换父级从而误入场。
	row.Style(style.Dynamic(func() style.Attr {
		at := style.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Pose: true, Opacity: true}))
		if !shown() {
			// 父级裁剪，条下移一整条高度即可藏起，
			// 装配时测不到盒高，盒高为零。
			at = style.Of(at, style.TranslatePercent(0, 100), style.Opacity(0))
		}
		return at
	}))
	row.Children(func() {
		ui.Box().Style(style.Grow(1)).Children(lead)
		backButton = plain(back)
		aheadButton = primary(ahead)
	})
	return backButton, aheadButton
}

// drop 只保留拖入的第一个文件并播放 Drop 提示音。
func drop(path *ui.Signal[string], files []string, name string) {
	if len(files) == 0 {
		return
	}
	path.Set(files[0])
	sound.Play(sound.Drop)
	kit.Log(name, "dropped", "count", len(files))
}
