package choice

import (
	"github.com/egoist/mygo/ui"
)

// SliderOptions tunes a Slider; the native MyGo name for ValueSlider.
type SliderOptions = ValueSliderOptions

// Slider is ValueSlider under MyGo's native name; both stay in sync.
func Slider(label string, value *float64, lo, hi float64, o SliderOptions) ui.Element {
	return ValueSlider(label, value, lo, hi, o)
}
