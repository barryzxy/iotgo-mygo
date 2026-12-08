package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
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
	// OnPrevious and OnNext run when the user skips; nil only plays the cue.
	OnPrevious, OnNext func()
}

// PlayerControls has previous, play, next, shuffle and repeat.
func PlayerControls(label string, playing, shuffle *bool, repeat *Repeat, o PlayerControlsOptions) ui.Element {
	c := ui.Current()
	if label == "" || playing == nil || shuffle == nil || repeat == nil || *repeat >= repeatCount {
		panic(fmt.Sprintf("media: PlayerControls %q needs a label and play, shuffle and repeat state", label))
	}
	def(&o.Previous, "Previous")
	def(&o.Next, "Next")
	def(&o.Shuffle, "Shuffle")
	def(&o.Repeat, "Repeat")
	def(&o.Play, "Play")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Label(label)
	// 开合与模式都读宿主字段，按下那一刻换成什么由 host 带回这里。
	shOn, mode := host(shuffle), host(repeat)
	repeatBtn := func() ui.Element {
		return kit.Press(ui.ButtonBase().Label(o.Repeat).Tooltip(o.Repeat).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
	}
	var sh, rp, prev, next ui.Element
	root.Children(func() {
		sh = kit.Press(ui.ButtonBase().Label(o.Shuffle).Tooltip(o.Shuffle).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
		prev = round(o.Previous, "skip-back", t.Space(9))
		button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(s.AlignSelf(s.Center)).OnChange(func() {
			root.SetChanged()
		})
		next = round(o.Next, "skip-forward", t.Space(9))
		rp = repeatBtn()
	})
	sh.OnClick(func() {
		shOn.Set(!shOn.Peek())
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("PlayerControls", "shuffle", "on", shOn.Peek())
	})
	rp.OnClick(func() {
		m := Repeat((int(mode.Peek()) + 1) % int(repeatCount))
		mode.Set(m)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("PlayerControls", "repeat", "mode", int(m))
	})
	kit.Click(prev, sound.Toggle, o.OnPrevious)
	kit.Click(next, sound.Toggle, o.OnNext)
	tint := func(b ui.Element, on func() bool) {
		// The helper runs once per control, so the hover signal belongs here: a
		// signal made inside a binding would be re-registered on every frame.
		bHot := kit.Hover(b)
		b.Checked(on).Style(
			s.TextColor(ui.AnimateColorTo(func() s.Color {
				if on() {
					return s.Palette.Accent
				}
				return s.Palette.TextMuted
			}, ui.Snappy).Get),
			s.Background(ui.AnimateColorTo(func() s.Color {
				if on() {
					return s.Palette.Accent.Alpha(0.12)
				}
				return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
			}, ui.Snappy).Get),
		)
	}
	tint(sh, func() bool { return shOn.Get() })
	tint(rp, func() bool { return mode.Get() != RepeatOff })
	ghost := func(e ui.Element, glyph func() string) {
		e.Children(func() {
			// 图标随模式换脸：repeat 与 repeat-1 是两支字形，用键切换。
			ui.DynamicOn(glyph, func(g string) {
				ui.Icon(icon.Must(g)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
		})
	}
	ghost(sh, func() string { return "shuffle" })
	ghost(rp, func() string {
		if mode.Get() == RepeatOne {
			return "repeat-1"
		}
		return "repeat"
	})
	return root
}
