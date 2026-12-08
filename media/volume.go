package media

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VolumeOptions tune a Volume.
type VolumeOptions struct {
	Mute, Unmute string
}

// Volume is a mute speaker and a 0–100 slider.
func Volume(label string, level *float64, o VolumeOptions) ui.Element {
	c := ui.Current()
	def(&o.Mute, "Mute")
	def(&o.Unmute, "Unmute")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
	// 静音前的那一档存在这里，图标、名字与滑杆都读 level 的镜像：谁改了音量，
	// 其余几处跟着走，不必重挂。
	keep := ui.NewSignal(50.0)
	lvl := host(level)
	return root.Children(func() {
		b := kit.Press(ui.ButtonBase().Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)))
		bHot := kit.Hover(b)
		s := choice.ValueSlider(label, level, 0, 100, choice.ValueSliderOptions{Step: 1, Format: "%.0f%%"}).Style(style.Grow(1))
		b.OnClick(func() {
			if l := lvl.Peek(); l > 0 {
				keep.Set(l)
				lvl.Set(0)
			} else {
				lvl.Set(keep.Get())
			}
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Volume", "muted", "on", lvl.Peek() == 0)
		})
		s.OnChange(func() {
			root.SetChanged()
		})
		name := func() string {
			if lvl.Get() == 0 {
				return o.Unmute
			}
			return o.Mute
		}
		b.Label(name).Tooltip(name).Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).
			Children(func() {
				ui.Icon(func() *ui.SVG {
					switch l := lvl.Get(); {
					case l == 0:
						return icon.Must("volume-x")
					case l < 34:
						return icon.Must("volume")
					case l < 67:
						return icon.Must("volume-1")
					}
					return icon.Must("volume-2")
				}).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
	})
}
