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
	t := c.Theme()
	size("Piano", label, &o.Height, t.Space(36))
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height)).Label(label)
	n := float32(len(whites))
	var notes []int
	var keys []ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			for _, m := range whites {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(m)
				notes = append(notes, m)
				keys = append(keys, ui.ButtonBase().Label(named(m)).Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Radius(t.Radius/2), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border)))
			}
		})
		for i, m := range whites[:len(whites)-1] {
			if white(m + 1) {
				continue
			}
			c.Key(m + 1)
			notes = append(notes, m+1)
			// TODO(mygo 1.0): .LeftPercent((float32(i+1) - 0.3) / n * 100) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.LeftPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .WidthPercent(0.6 / n * 100) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			keys = append(keys, ui.ButtonBase().Label(named(m+1)).Style(s.Position(s.Absolute), s.Top(0), s.Height(s.Percent(62)), s.Left(s.Percent(
				(float32(i+1)-0.3)/n*100)), s.Width(s.Percent(
				0.6/n*100)), s.Radius(t.Radius/2)))
		}
	})
	for i, e := range keys {
		m := notes[i]
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		run := ui.Local(e, "run", func() int { return 0 })
		if strike(e) {
			*run++
			*note = m
			root.SetChanged()
			sound.PlayNote(pitch(m))
			kit.Log("Piano", "played", "note", m)
		}
		depth := max(e.AnimateTo("down", unit(e.Pressed()), ui.Snappy), flash(e, *run))
		face := s.Palette.Background
		if !white(m) {
			face = s.Palette.Text
		}
		e.Background(face.Mix(t.Accent, 0.35*depth)).Translate(0, depth*t.Space(0.75))
	}
	return root
}
