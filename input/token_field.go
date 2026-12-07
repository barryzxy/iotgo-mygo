package input

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TokenFieldOptions tune a TokenField.
type TokenFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// TokenField adds chips with Enter or comma.
func TokenField(tags *[]string, draft *string, o TokenFieldOptions) ui.Element {
	c := ui.Current()
	if tags == nil || draft == nil {
		panic("input: TokenField needs tags and draft")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Add tag"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() int { return 0 })
	pendingText := ui.Local(root, "pendingText", func() string { return "" })
	add := func(text string) {
		tag := strings.TrimSpace(text)
		if tag == "" {
			return
		}
		*tags = append(*tags, tag)
		*draft = ""
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("TokenField", "added", "count", len(*tags))
	}
	remove := func() {
		if len(*tags) == 0 {
			return
		}
		*tags = (*tags)[:len(*tags)-1]
		root.SetChanged()
		sound.Play(sound.Delete)
		kit.Log("TokenField", "removed", "count", len(*tags))
	}
	return root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(*tags) > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Children(func() {
				for i, tag := range *tags {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					chip := ui.Row().Key(i).Style(s.Gap(t.Space(1)), s.Padding(t.Space(1), t.Space(2)), s.Radius(999), s.Background(s.Palette.
						Accent.Alpha(0.12)), s.TextColor(s.Palette.
						Accent))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(chip, s.Transform{Scale: 0.7}, 0).Children(func() { ui.Text(tag) })
				}
			})
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("input")
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(draft).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		in.OnTextKey(func(k ui.TextKey) bool {
			switch {
			case k.Key == ui.KeyEnter:
				*pendingText = k.Text()
				k.SetText("")
				*pending = 1
				return true
			case k.Key == ui.KeyBackspace && k.Text() == "":
				*pending = 2
				return true
			default:
				return false
			}
		})
		if *pending == 1 {
			add(*pendingText)
			*pendingText = ""
		} else if *pending == 2 {
			remove()
		}
		*pending = 0
		if changed(root, in) && strings.HasSuffix(*draft, ",") {
			add(strings.TrimSuffix(*draft, ","))
		}
	})
}
