package shell

import (
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/egoist/mygo/ui"
)

// drawToasts hosts the window's toast stack, clearing a header it would sit under.
func drawToasts(c *ui.Context, o feedback.ToasterOptions, header float32) {
	if o.Placement&feedback.ToastTop != 0 {
		o.Inset += header
	}
	feedback.Toaster(c, o)
}

// SetToasts changes toast placement without a new window or toast stack.
func (f *Frame) SetToasts(o feedback.ToasterOptions) {
	f.options.Toasts = o
	f.refresh()
}
