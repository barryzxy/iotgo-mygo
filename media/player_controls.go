package media

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Repeat is a player's repeat mode.
type Repeat uint8

const (
	RepeatOff Repeat = iota
	RepeatAll
	RepeatOne
	repeatCount
)

// PlayerControlsOptions tune a PlayerControls.
type PlayerControlsOptions struct {
	Previous, Next, Shuffle, Repeat, Play string
}

// PlayerControls has previous, play, next, shuffle and repeat.
func PlayerControls(label string, playing, shuffle *bool, repeat *Repeat, o PlayerControlsOptions) (root, prev, next ui.Element) {
	c := ui.Current()
	if label == "" || playing == nil || shuffle == nil || repeat == nil || *repeat >= repeatCount {
		panic(fmt.Sprintf("media: PlayerControls %q needs a label and play, shuffle and repeat state", label))
	}
	def(&o.Previous, "Previous")
	def(&o.Next, "Next")
	def(&o.Shuffle, "Shuffle")
	def(&o.Repeat, "Repeat")
	def(&o.Play, "Play")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(mygostyle.Gap(t.Space(2)), mygostyle.Align(mygostyle.Center)).Label(label)
	mode := func(name string) ui.Element {
		return kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(mygostyle.Width(t.Space(9)), mygostyle.Height(t.Space(9))).Style(mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Radius(999)))
	}
	var sh, rp ui.Element
	root.Children(func() {
		sh = mode(o.Shuffle)
		prev = round(o.Previous, "skip-back", t.Space(9))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(mygostyle.AlignSelf(mygostyle.Center)).OnChange(func() {
			root.SetChanged()
		})
		next = round(o.Next, "skip-forward", t.Space(9))
		rp = mode(o.Repeat)
	})
	sh.OnClick(func() {
		*shuffle = !*shuffle
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("PlayerControls", "shuffle", "on", *shuffle)
	})
	rp.OnClick(func() {
		*repeat = (*repeat + 1) % repeatCount
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("PlayerControls", "repeat", "mode", int(*repeat))
	})
	for _, s := range []string{"previous", "next"} {
		b := prev
		if s == "next" {
			b = next
		}
		kit.Click(b, sound.Toggle, func() {
			kit.Log("PlayerControls", s)
		})
	}
	style := func(b ui.Element, on bool, glyph string) {
		fg, bg := mygostyle.Palette.TextMuted, mygostyle.Palette.SurfaceHover.Alpha(unit(b.Hovered()))
		if on {
			fg, bg = mygostyle.Palette.Accent, mygostyle.Palette.Accent.Alpha(0.12)
		}
		b.Checked(on).Style(mygostyle.TextColor(ui.AnimateColorTo(func() mygostyle.Color { return fg }, ui.Snappy).Get)).Style(mygostyle.Background(ui.AnimateColorTo(func() mygostyle.Color { return bg }, ui.Snappy).Get)).
			Children(func() {
				ui.Icon(icon.Must(glyph)).Style(mygostyle.Width(theme.IconSizePx), mygostyle.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
	}
	style(sh, *shuffle, "shuffle")
	if *repeat == RepeatOne {
		style(rp, true, "repeat-1")
	} else {
		style(rp, *repeat == RepeatAll, "repeat")
	}
	return root, prev, next
}
