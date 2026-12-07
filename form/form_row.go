package form

import (
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/egoist/mygo/ui"
)

// FormRow sets fields side by side, stacking them when narrow.
func FormRow(fields []func()) ui.Element {
	c := ui.Current()
	if len(fields) == 0 {
		panic("form: FormRow needs fields")
	}
	return layout.Responsive(float32(len(fields))*c.Theme().Rem(14), fields)
}
