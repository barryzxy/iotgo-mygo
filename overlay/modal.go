package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModalOptions 调整 Modal。
type ModalOptions struct {
	// Close 是那颗关闭按钮的文案。
	Close string
	// Width 是面板的顶宽；给零则按主题的顶宽算。
	Width float32
	// WidthOf 把这一顶宽接成宿主的读数：面板样式跟着它读的信号走，所以拖角缩放
	// 面板这类要连着改宽度的不必把整扇拆了重装（拆了会重放入场动画）。给了它则
	// Width 作废，零值照样按主题的顶宽算。
	WidthOf func() float32
	// Confirm 给对话框那颗行动按钮标文案。
	Confirm string
	// Danger 用告警色调画那颗按钮。
	Danger bool
	// Confirmed 在那颗按钮关掉对话框时运行。
	Confirmed func()
	// Footer 取代默认的那一排按钮。
	Footer func()
	// KeepOpen 在「点蒙层本该把对话框关掉」时把它留住，一份答案还在敲的表单就要
	// 这样。Escape 键、关闭按钮与确认那一排照旧能用。Options 是每帧构建的，所以一个
	// 「填干净了就可以关掉」的对话框是在这里说明这件事的。
	KeepOpen bool
	// Closed 在面板落下来时运行，无论它是从哪条路落下来的。把目标与 open 标志并存着
	// 的宿主就在这里清掉它：关层那一步写的是标志，而装配一轮的视图再也不会重读它去察觉。
	Closed func()
}

// Modal 是一顶带标题的对话框，压在蒙层上缩放着入场。
func Modal(title string, open *bool, o ModalOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: Modal %q needs open and content", title))
	}
	def(&o.Close, "Close")
	t := ui.Untrack(c.Theme)
	width := o.Width
	if width == 0 {
		width = t.Space(110)
	}
	// 封顶宽交给底座去绑：读数原样递下去，面板样式就跟着它读的信号走。宿主报零
	// 时回到主题的顶宽，与 Width 为零同一条口径（底座分不清零是「没给」还是「算出来」）。
	var widthOf func() float32
	if o.WidthOf != nil {
		read := o.WidthOf
		cap := t.Space(110)
		widthOf = func() float32 {
			if v := read(); v != 0 {
				return v
			}
			return cap
		}
	}
	root := ui.Box()
	var openSig *leaving
	openSig = dialog(root, hostOpen(root, open), width, dialogOpts{
		Label:   title,
		WidthOf: widthOf,
		Hold:    func() bool { return o.KeepOpen },
		// Modal 自己用 wireMoved 播开与合两声，底座就别再加一个 Close：
		// Own 让它把收起这一声留给下面那条 moved。
		Own: true,
	}, func() {
		heading(title, o.Close).OnClick(func() {
			openSig.Set(false)
		})
		content()
		switch {
		case o.Footer != nil:
			o.Footer()
		case o.Confirm != "":
			tone := s.Palette.Accent
			if o.Danger {
				tone = s.Palette.Danger
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				primary(o.Confirm, tone, s.Palette.AccentText).OnClick(func() {
					openSig.Set(false)
					if o.Danger {
						sound.Play(sound.Delete)
					} else {
						sound.Play(sound.Tap)
					}
					if o.Confirmed != nil {
						o.Confirmed()
					}
				})
			})
		}
	})
	// 收起只报一次：背板（KeepOpen 时压根不关）、Escape、关闭按钮与确认行都落到
	// openSig 上，由这里统一通知宿主，别在各自的处理器里再 SetChanged 一遍。
	onClosed(openSig.Signal, func() {
		root.SetChanged()
		if o.Closed != nil {
			o.Closed()
		}
	})
	wireMoved(openSig.Signal, "Modal")
	return root
}
