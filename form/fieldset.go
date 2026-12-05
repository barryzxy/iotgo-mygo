package form

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// FieldsetOptions tune a Fieldset.
type FieldsetOptions struct {
	// Disabled disables every field inside.
	Disabled bool
}

// Fieldset frames fields under a legend; it fades in.
func Fieldset(c *ui.Context, legend string, o FieldsetOptions, content func()) ui.Element {
	if legend == "" || content == nil {
		panic("form: Fieldset needs a legend and content")
	}
	t := c.Theme()
	box := ui.Fieldset(c, legend, content).Disabled(o.Disabled).FillWidth().Gap(t.Space(3)).Padding(theme.InsetCard.Pad(c)).
		Radius(t.Radius).Border(1, t.Border)
	return kit.Arrive(box, ui.Pose{Fade: 1}, 0)
}
