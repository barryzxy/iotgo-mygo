package overlay

import (
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// asking 决定一行式对话框怎么读数、怎么发送。
type asking struct {
	component, title, label, cancel, submit string
	rename                                  bool
	// submitted 只在提交那条路上跑，而且跑在草稿落进宿主的值、对话框开始退场之后：
	// 装配一轮的视图再也不会重读它传进去的指针，所以提交一次重命名是回调的活，
	// 不是下一轮构建的活。
	submitted func()
	// closed 在面板落下来之后跑一次，无论它是从哪条路落下来的。把目标与 open 标志
	// 并存着的宿主会在这次调用里把它清掉：关层是内核干的事，装配一轮的视图
	// 自己永远注意不到那个标志翻了。
	closed func()
}

// ask 是一行式对话框，把一份草稿提交出去。
func ask(a asking, value *string, open *bool) (root, send ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root = ui.Box()
	draft := ui.NewSignal(*value)
	submitOK := func() bool {
		// 用 Get 而不是 Peek：这个判断挂在发送按钮的 Disabled 属性上，而属性只在它
		// 跟着自己读到的信号重算的地方才重算——拿 Peek 读草稿，按钮就会冻结在
		// 对话框建好那一刻草稿里的值上。
		d := strings.TrimSpace(draft.Get())
		return d != "" && (!a.rename || d != *value)
	}
	var openSig *leaving
	// 提交只报一次：值先落到宿主，再经 openSig 收起，通知由这里发出，别在
	// onClosed 那边再来一遍（1.0 的 SetChanged 每次都跑 OnChange，会多一次）。
	doSubmit := func() {
		*value = draft.Get()
		openSig.Choose()
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log(a.component, "submitted", "length", len(*value))
		if a.submitted != nil {
			a.submitted()
		}
	}
	openSig = dialog(root, hostOpen(root, open), t.Space(100), dialogOpts{Label: a.title}, func() {
		ui.Text(a.title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		inp := ui.TextInputBase(draft)
		inp.Label(a.label)
		if a.rename {
			// 选区标出的是正在重命名的那个名字，也就是草稿起步时宿主的值，
			// 而不是上一次被取消的会话余下的东西。
			end := utf8.RuneCountInString(*value)
			if dot := strings.LastIndex(*value, "."); dot > 0 {
				end = utf8.RuneCountInString((*value)[:dot])
			}
			inp.SetTextSelection(0, end)
		}
		inp.AutoFocus()
		inp.OnSubmit(func() {
			if submitOK() {
				doSubmit()
			}
		})
		inp.Style(s.Width(s.Fill))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			// 取消也走 kit.Click：库按钮的 cue 装在同一个 onClick 槽位上，谁直接
			// 调 .OnClick 谁就把它的轻响顶掉了。
			kit.Click(button.Ghost(a.cancel), sound.Tap, func() {
				openSig.Choose()
				root.SetChanged()
			})
			send = primary(a.submit, s.Palette.Accent, s.Palette.AccentText).Disabled(func() bool { return !submitOK() })
			send.OnClick(func() {
				if submitOK() {
					doSubmit()
				}
			})
		})
	})
	// 每次打开都从宿主此刻拿着的值起步：草稿是对话框自己的，所以一次被取消的
	// 会话绝不会泄漏到下一次里。
	ui.Watch(openSig.Get, func(v, _ bool) {
		if v {
			draft.Set(*value)
		}
	})
	// 三条收起的路各报一次：提交与取消在上面的处理器里，dim 与 Escape 由底座报。
	// closed 接在底座的收起沿上：提交那一路也会经过它，宿主的清理要写得幂等。
	moved(openSig.Signal, a.component, nil, a.closed)
	return root, send
}
