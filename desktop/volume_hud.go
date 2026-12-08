package desktop

import "github.com/egoist/mygo/ui"

// VolumeHUDOptions mute the sound and name the overlay.
type VolumeHUDOptions struct {
	Muted bool
	Label string
}

// VolumeHUD shows the volume, fading after a change. level is a signal: the
// overlay comes back each time the app writes a new one.
func VolumeHUD(level *ui.Signal[float32], o VolumeHUDOptions) ui.Element {
	def(&o.Label, "Volume")
	if level == nil {
		panic("desktop: VolumeHUD needs a level")
	}
	share("VolumeHUD", o.Label, level.Peek())
	mark := func() string {
		switch {
		case o.Muted || level.Get() == 0:
			return "volume-x"
		case level.Get() < 0.5:
			return "volume-1"
		}
		return "volume-2"
	}
	// 静音时条子也要归零，所以档位读的是「画出来用」的那个值。
	look := func() float32 {
		if o.Muted {
			return 0
		}
		return level.Get()
	}
	return hud(o.Label, mark, look)
}
