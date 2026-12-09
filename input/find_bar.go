package input

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FindBarOptions are the 字符串 a FindBar draws; 空 fields fall back to。
// 说明：the English defaults, mirroring ui.FindBar. The library does not translate,。
// so a host passes T() output here and 标签条 reads in the window's language。
type FindBarOptions struct {
	// Placeholder 是the query field's empty text (caller copy)。
	Placeholder string
	// Prev, Next and Done label the 步进 and the Close 按钮。
	Prev, Next, Done string
	// Of 连接position and total in the counter, as "3 of 12"。
	Of string
	// NoMatches 显示when a non-empty query finds nothing (caller copy)。
	NoMatches string
}

// FindBar 是the styled sibling of ui.FindBar：while open is true it draws a query。
// 字段, a 匹配 计数 and previous/next/done buttons; when open is false it。
// paints nothing. The app owns the 搜索: 匹配 计数 the 匹配 of 查询,。
// which 标签条 follows, and 标签条 steps current, from 0, among them. Enter。
// 步进 to the next 匹配, Shift+Enter to the previous, Escape 关闭. Changed。
// reports a 匹配 switch or a new 查询, so the app can。
// 重数 and 滚动 the shown 匹配 into 视图 — the same split。
// 说明：ui.FindBar uses。
//
// Usage:
//
//	found := ui.NewMemo(func() []int { return find(doc.Get(), 查询.Get()) })。
//	input.FindBar(finding, 查询, func() int { return len(found.Get()) }, 匹配)。
func FindBar(open *ui.Signal[bool], query *ui.Signal[string], matches func() int, current *ui.Signal[int], o FindBarOptions) ui.Element {
	c := ui.Current()
	if open == nil || query == nil || current == nil {
		panic("input: FindBar needs open, query and current")
	}
	if matches == nil {
		panic("input: FindBar needs a way to count matches")
	}
	opt := o
	if opt.Placeholder == "" {
		opt.Placeholder = "Find"
	}
	if opt.Prev == "" {
		opt.Prev = "Previous match"
	}
	if opt.Next == "" {
		opt.Next = "Next match"
	}
	if opt.Done == "" {
		opt.Done = "Done"
	}
	if opt.Of == "" {
		opt.Of = "of"
	}
	if opt.NoMatches == "" {
		opt.NoMatches = "No matches"
	}
	t := ui.Untrack(c.Theme)
	// 标签条 comes and goes with open, which a view that 只跑一趟 cannot decide。
	// by itself: the 分支 读取 the signal, as ui.FindBar does。
	root := ui.Box()
	count := ui.NewMemo(matches)
	// step 移动 当前 by delta, wrapping at both ends like the 原生 bar, and。
	// only 报告a change when it actually lands on a different match。
	step := func(delta int) {
		n := count.Peek()
		if n <= 0 {
			return
		}
		next := (current.Peek() + delta + n) % n
		if next != current.Peek() {
			current.Set(next)
			root.SetChanged()
		}
	}
	return root.Children(func() {
		ui.Show(open, func() {
			bar := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Padding(theme.InsetChip.Pad()))
			// 当前 stays a 匹配 as the app recounts。
			ui.Watch(func() [2]int { return [2]int{count.Get(), current.Get()} }, func(now, was [2]int) {
				if n, i := now[0], now[1]; (i >= n && i > 0) || (i < 0 && n > 0) {
					current.Set(max(0, min(i, n-1)))
				}
			})
			bar.Label("Find").Children(func() {
				field := ui.TextInputBase(query)
				field.Placeholder(opt.Placeholder)
				field.Style(s.Grow(1), s.Basis(0), s.Padding(0, t.Space(1)))
				field.Label(opt.Placeholder)
				field.AutoFocus()
				field.OnTextKey(func(k ui.TextKey) bool {
					switch k.Key {
					case ui.KeyEnter:
						if k.Mods&ui.Shift != 0 {
							step(-1)
						} else {
							step(1)
						}
						return true
					case ui.KeyEscape:
						open.Set(false)
						root.SetChanged()
						return true
					}
					return false
				})
				wireChanged(root, field, func() {
					// A new query restarts at the first match, which 标签条 recounts。
					current.Set(0)
				})
				// The counter is a 绑定 over the count and the shown match: read。
				// once as the 行 was made, it would 冻结 at the first 查询. An。
				// 空 查询 has found nothing, and says nothing, as ui.FindBar。
				kit.Muted(func() string {
					n := count.Get()
					switch {
					case query.Get() == "":
						return ""
					case n == 0:
						return opt.NoMatches
					}
					return strconv.Itoa(current.Get()+1) + " " + opt.Of + " " + strconv.Itoa(n)
				}).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				prev := findStepper(opt.Prev, "chevron-up", func() bool { return count.Get() == 0 })
				kit.Click(prev, sound.Tap, func() {
					step(-1)
				})
				next := findStepper(opt.Next, "chevron-down", func() bool { return count.Get() == 0 })
				kit.Click(next, sound.Tap, func() {
					step(1)
				})
				done := findStepper(opt.Done, "x", func() bool { return false })
				kit.Click(done, sound.Close, func() {
					open.Set(false)
					root.SetChanged()
				})
			})
		})
	})
}

// findStepper is one of a FindBar's square icon buttons. Off disables it 无需。
// removing it, so the 行 never 抖动 as 匹配 come and go。
func findStepper(label, glyph string, off func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).
		Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.TextColor(s.Palette.TextMuted)).Disabled(off))
	b.Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	return b
}
