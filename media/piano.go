package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PianoOptions tune a Piano.
type PianoOptions struct {
	// From is the lowest white MIDI key; zero gives C4.
	From int
	// Keys counts white keys; zero gives 14.
	Keys int
	// Height of the keys; zero gives the default.
	Height float32
}

// Piano keys play notes and press down.
func Piano(label string, note *int, o PianoOptions) ui.Element {
	c := ui.Current()
	if o.From == 0 {
		o.From = 60
	}
	if o.Keys == 0 {
		o.Keys = 14
	}
	if label == "" || o.From < 16 || !white(o.From) || o.Keys < 2 {
		panic(fmt.Sprintf("media: Piano %q needs a label, a white lowest key from 16 and two keys", label))
	}
	var whites []int
	for m := o.From; len(whites) < o.Keys; m++ {
		if white(m) {
			whites = append(whites, m)
		}
	}
	top := whites[len(whites)-1]
	if top > 127 {
		panic(fmt.Sprintf("media: Piano %q keys must end by MIDI 127", label))
	}
	chosen("Piano", label, note, -1, top+1)
	if *note >= 0 && *note < o.From {
		panic(fmt.Sprintf("media: Piano %q note must be -1 or on the keys", label))
	}
	t := ui.Untrack(c.Theme)
	size("Piano", label, &o.Height, t.Space(36))
	root := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height)).Label(label)
	sel := host(note)
	n := float32(len(whites))
	var notes []int
	var keys []ui.Element
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			for _, m := range whites {
				notes = append(notes, m)
				keys = append(keys, ui.ButtonBase().Label(named(m)).Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Radius(t.Radius/2), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Key(m))
			}
		})
		for i, m := range whites[:len(whites)-1] {
			if white(m + 1) {
				continue
			}
			notes = append(notes, m+1)
			keys = append(keys, ui.ButtonBase().Label(named(m+1)).Style(s.Position(s.Absolute), s.Top(0), s.Height(s.Percent(62)), s.Left(s.Percent((float32(i+1)-0.3)/n*100)), s.Width(s.Percent(0.6/n*100)), s.Radius(t.Radius/2)).Key(m+1))
		}
	})
	for i, e := range keys {
		m := notes[i]
		// 一击的涟漪：按下补间压深，击键另走一段关键帧，两者取大。
		run := ui.NewSignal(0)
		// Pressed 挂在元素上、自带一条信号，只能在建件时取一次：塞进绑定里
		// 每次重算都会新开一条从头是 false 的信号，按下就永远补不到底。
		pressed := kit.Pressed(e)
		down := ui.AnimateTo(func() float32 { return unit(pressed.Get()) }, ui.Snappy)
		fl := flash(run)
		depth := func() float32 { return max(down.Get(), fl.Get()) }
		// 从主题读：下面要把琴键脸混向强调色，而 Color.Mix 把 palette 符号色
		// 当黑色参与混合，黑键会直接混成一片死黑。
		face := t.Background
		if !white(m) {
			face = t.Text
		}
		onStrike(e, func() {
			run.Set(run.Peek() + 1)
			sel.Set(m)
			root.SetChanged()
			sound.PlayNote(pitch(m))
			kit.Log("Piano", "played", "note", m)
		})
		e.Style(s.Background(func() s.Color { return face.Mix(t.Accent, 0.35*depth()) }), s.Y(func() float32 { return depth() * t.Space(0.75) }))
	}
	return root
}
