package shell

import (
	"github.com/barryzxy/iotgo-mygo/feedback"
)

// drawToasts hosts the window's toast stack, clearing a header it would sit under.
//
// ToasterOptions.Inset 是个普通 float32，绑不了，所以头部高度按一次性读数问一次：
// 标题栏或字号真变了，得靠 SetToasts 再装配一轮才跟得上。
func drawToasts(o feedback.ToasterOptions, g chrome) {
	if o.Placement != nil && o.Placement()&feedback.ToastTop != 0 {
		o.Inset += max(48, g.bar.Peek().Height, bodyTheme().Rem(3))
	}
	feedback.Toaster(o)
}

// SetToasts changes toast placement without a new window or toast stack.
func (f *Frame) SetToasts(o feedback.ToasterOptions) {
	f.options.Toasts = o
	f.toastGen.Set(f.toastGen.Peek() + 1)
}
