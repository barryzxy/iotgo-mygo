package shell

import (
	"github.com/barryzxy/iotgo-mygo/feedback"
)

// drawToasts hosts the window's toast stack, clearing a header it would sit under.
func drawToasts(o feedback.ToasterOptions, header float32) {
	if o.Placement&feedback.ToastTop != 0 {
		o.Inset += header
	}
	feedback.Toaster(o)
}

// SetToasts changes toast placement without a new window or toast stack.
func (f *Frame) SetToasts(o feedback.ToasterOptions) {
	f.options.Toasts = o
	f.refresh()
}
