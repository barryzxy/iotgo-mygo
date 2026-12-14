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

// FindBarOptions 是 FindBar 要画的那些字符串；空字段回落到英文默认值，
// 与 ui.FindBar 一个口径。库本身不做翻译，所以宿主在这里传 T() 的输出，
// 标签条便按窗口的语言读出来。
type FindBarOptions struct {
	// Placeholder 是查询框空着时的提示文字（调用方给的文案）。
	Placeholder string
	// Prev、Next 与 Done 是给步进按钮和关闭按钮贴的标签。
	Prev, Next, Done string
	// Of 在计数器里把位置和总数连起来，比如 "3 of 12"。
	Of string
	// NoMatches 在查询非空却一无所获时显示（调用方给的文案）。
	NoMatches string
}

// FindBar 是 ui.FindBar 的带样式同族：open 为真时它画出一个查询字段、
// 一个匹配计数和上一处/下一处/完成三颗按钮；open 为假时什么都不画。
// 搜索归应用所有：matches 数出 query 的匹配数，标签条跟着它，而标签条
// 在这些匹配里把 current 从 0 起步进。回车步进到下一处匹配，Shift+Enter
// 到上一处，Escape 关闭。Changed 汇报一次匹配切换或一个新查询，好让应用
// 能重新计数、把显示中的那一处匹配滚进视图——这与 ui.FindBar 用的是同一套分工。
//
// Usage:
//
//	found := ui.NewMemo(func() []int { return find(doc.Get(), query.Get()) })
//	input.FindBar(finding, query, func() int { return len(found.Get()) }, match)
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
	// 标签条跟着 open 时隐时现，只跑一趟的视图自己定不了这件事：
	// 由分支去读取信号，ui.FindBar 也是这么做的。
	root := ui.Box()
	count := ui.NewMemo(matches)
	// step 把 current 按 delta 移动，像原生那条栏一样在两头回绕，
	// 只在它确实落到另一处匹配上时才报告变更。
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
			// 应用重新计数时，当前仍得是一处匹配。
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
					// 新查询从第一处匹配重新开始，标签条随之重新计数。
					current.Set(0)
				})
				// 计数器是架在总数与显示中那处匹配上的绑定：若在行做成时读一次，
				// 它就会冻在第一处查询上。空查询什么都没找到，也就什么都不说，
				// 与 ui.FindBar 一样。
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

// findStepper 是 FindBar 那几颗方形图标按钮中的一颗。off 只是把它禁用，
// 而不是把它摘掉，所以这一行不会随匹配的增减而抖动。
func findStepper(label, glyph string, off func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).
		Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.TextColor(s.Palette.TextMuted)).Disabled(off))
	b.Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	return b
}
