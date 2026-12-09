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

// asking 是how a one-line dialog reads and sends。
type asking struct {
	component, title, label, cancel, submit string
	rename                                  bool
	// 提交 runs on the 提交 path 仅, after the 草稿 landed in the。
	// host's value and 对话框 began to leave: a view assembled once。
	// never re-读取 the pointers it passed in, so committing a 重命名 is。
	// the 回调's job, not the next build's。
	submitted func()
	// closed 只跑一趟 面板 came down, whichever way it came down. A。
	// 宿主 that 保持 a target 旁侧 the open 标志 cleans it up on this。
	// call: the 关闭 is the kernel's, and a 视图 装配 once would。
	// never notice the 标志 翻转 on its own。
	closed func()
}

// ask 是a one-line dialog submitting a draft。
func ask(a asking, value *string, open *bool) (root, send ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root = ui.Box()
	draft := ui.NewSignal(*value)
	submitOK := func() bool {
		// Get 而非 than Peek: the check 跟随 on the send 按钮's 禁用。
		// 说明：attribute, and an attribute re-evaluates only where it follows the。
		// signals it 读取 — a Peeked 草稿 would 冻结 the 按钮 shut at。
		// the value the draft had when 对话框 was built。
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
			// The selection marks the name being renamed, which is 宿主's。
			// 值 the 草稿 starts from 而非 than whatever a 取消。
			// 会话 left behind。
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
	// Each opening starts from what 宿主 holds now: the draft is 对话框's。
	// own, so a 取消 会话 never 泄漏 into the next one。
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
