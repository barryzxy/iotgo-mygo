package button

import (
	"github.com/egoist/mygo/ui"
)

// LoadingButtonOptions tune a LoadingButton.
type LoadingButtonOptions struct {
	// Icon is the idle glyph, gone once spinning.
	Icon string
	// Variant swaps the quiet surface for another.
	Variant ButtonVariant
	// Full stretches the button across its row.
	Full bool
	// Dense trims the padding for toolbars.
	Dense bool
}

// LoadingButton shows a spinner and disables while busy.
func LoadingButton(c *ui.Context, label string, busy bool, o LoadingButtonOptions) ui.Element {
	variant := o.Variant
	if variant == 0 {
		variant = ButtonQuiet
	}
	return Button(c, label, ButtonOptions{Variant: variant, Icon: o.Icon, Busy: busy, Full: o.Full, Dense: o.Dense})
}
