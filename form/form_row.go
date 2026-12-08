package form

import (
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/egoist/mygo/ui"
)

// FormRow sets fields side by side, stacking them when narrow.
func FormRow(fields []func()) ui.Element {
	if len(fields) == 0 {
		panic("form: FormRow needs fields")
	}
	// 断点宽度按装配时的主题算一次：字段的多少不会随窗口主题变，
	// 而 c.Theme() 在视图体里读会被 mygo vet 拦下。
	t := ui.Untrack(ui.Current().Theme)
	return layout.Responsive(float32(len(fields))*t.Rem(14), fields)
}
