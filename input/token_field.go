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
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	// revised counts every chip added or dropped; the row of chips is redrawn
	// from it, since a slice of tags is not something a signal can hold.
	revised := ui.NewSignal[int](0)
	sig_draft := ptrString(draft)
	add := func(text string) {
		tag := strings.TrimSpace(text)
		if tag == "" {
			return
		}
		*tags = append(*tags, tag)
		sig_draft.Set("")
		revised.Set(revised.Peek() + 1)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("TokenField", "added", "count", len(*tags))
	}
	remove := func() {
		if len(*tags) == 0 {
			return
		}
		*tags = (*tags)[:len(*tags)-1]
		revised.Set(revised.Peek() + 1)
		root.SetChanged()
		sound.Play(sound.Delete)
		kit.Log("TokenField", "removed", "count", len(*tags))
	}
	return root.Children(func() {
		ui.Dynamic(func() {
			revised.Get() // the row is redrawn when a chip is added or dropped
			if len(*tags) == 0 {
				return
			}
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Children(func() {
				for i, tag := range *tags {
					chip := ui.Row().Key(i)
					chip.Style(s.Gap(t.Space(1)), s.Padding(t.Space(1), t.Space(2)), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
					kit.Arrive(chip, s.Transform{Scale: 0.7}, 0).Children(func() { ui.Text(tag) })
				}
			})
		})
		in := ui.TextInput(sig_draft)
		in.Placeholder(o.Placeholder)
		in.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		in.Key("input")
		in.OnTextKey(func(k ui.TextKey) bool {
			switch {
			case k.Key == ui.KeyEnter:
				add(k.Text())
				k.SetText("")
				return true
			case k.Key == ui.KeyBackspace && k.Text() == "":
				remove()
				return true
			default:
				return false
			}
		})
		wireChanged(root, in, func() {
			if strings.HasSuffix(sig_draft.Peek(), ",") {
				add(strings.TrimSuffix(sig_draft.Peek(), ","))
			}
		})
	})
}
