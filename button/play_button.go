package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlayButtonOptions tune a PlayButton.
type PlayButtonOptions struct {
	Label string
}

// PlayButton toggles play and pause icons.
func PlayButton(playing *bool, o PlayButtonOptions) ui.Element {
	c := ui.Current()
	if playing == nil {
		panic("button: PlayButton needs state")
	}
	if o.Label == "" {
		o.Label = "Play"
	}
	t := ui.Untrack(c.Theme)
	on := ptrBool(playing)
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10)))).
		Checked(func() bool { return on.Get() })
	root.Children(func() {
		ui.Icon(func() *ui.SVG {
			if on.Get() {
				return icon.Must("pause")
			}
			return icon.Must("play")
		}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
	root.OnClick(func() {
		togglePtr(on, playing)
		// 1.0 里值控件自己的 OnChange 要靠 SetChanged 交给外面：不喊这一声，
		// 宿主挂在按钮上的 OnChange 永远收不到播放状态变了。
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("PlayButton", "toggled", "playing", on.Get())
	})
	return root
}
