package desktop

import "github.com/egoist/mygo/ui"

// BrightnessHUDOptions name the overlay.
type BrightnessHUDOptions struct{ Label string }

// BrightnessHUD shows brightness, fading after a change. level is a signal: the
// overlay comes back each time the app writes a new one.
func BrightnessHUD(level *ui.Signal[float32], o BrightnessHUDOptions) ui.Element {
	def(&o.Label, "Brightness")
	if level == nil {
		panic("desktop: BrightnessHUD needs a level")
	}
	share("BrightnessHUD", o.Label, level.Peek())
	mark := func() string {
		if level.Get() < 0.5 {
			return "sun"
		}
		return "sun-medium"
	}
	return hud(o.Label, mark, level.Get)
}
