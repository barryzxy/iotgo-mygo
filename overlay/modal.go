package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModalOptions 调整 Modal。
type ModalOptions struct {
	// Close 是 close button 的文案。
	Close string
	// Width 是the panel's cap；the theme's when zero。
	Width float32
	// WidthOf 把这一顶宽接成宿主的读数：面板样式跟着它读的信号走，所以拖角缩放
	// 面板这类要连着改宽度的不必把整扇拆了重装（拆了会重放入场动画）。给了它则
	// Width 作废，零值照样按主题的顶宽算。
	WidthOf func() float32
	// Confirm labels 对话框's action button。
	Confirm string
	// Danger 绘制that button in the danger tone。
	Danger bool
	// Confirmed 运行when that button closes the dialog。
	Confirmed func()
	// Footer 替换the default button row。
	Footer func()
	// KeepOpen holds 对话框 up when a click on the dim would put it。
	// 说明：away, as a form whose answers are still being typed wants. The Escape。
	// key, the Close 按钮 and the confirm 行 still work. Options are。
	// 构建 每 帧, so a 对话框 that may be put away once it is 干净。
	// 说明：says that here。
	KeepOpen bool
	// Closed runs when 面板 came down, by any of the ways down. A。
	// 宿主 that 保持 a target 旁侧 the open 标志 清除 it here: the。
	// 关闭 写入 the 标志, and a 视图 装配 once never re-读取。
	// 说明：it to notice。
	Closed func()
}

// Modal 是titled dialog scaling in over a dim。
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
