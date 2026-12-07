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
	// Label names the action.
	Label string
}

// PlayButton crosses play and pause icons when toggled.
func PlayButton(playing *bool, o PlayButtonOptions) ui.Element {
	c := ui.Current()
	if playing == nil {
		panic("button: PlayButton needs state")
	}
	if o.Label == "" {
		o.Label = "Play"
	}
	t := c.Theme()
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).
		Checked(*playing))
	root.Children(func() {
		name := "play"
		if *playing {
			name = "pause"
		}
		ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
	// TODO(mygo 1.0): this handler changes *playing, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*playing = !*playing
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("PlayButton", "toggled", "playing", *playing)
	})
	return root
}
