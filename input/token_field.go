package input

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TokenFieldOptions 调整 TokenField。
type TokenFieldOptions struct {
	// Placeholder 是调用方给的文案。
	Placeholder string
}

// TokenField 用回车或逗号把草稿变成药丸加进去。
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
	// revised 数的是每颗药丸的增删；那一行药丸由它重绘，
	// 因为标签的切片不是信号能装下的东西。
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
					chip.Style(s.Gap(t.Space(1)), s.Padding(t.Space(1), t.Space(2)), s.Radius(999), s.Background(theme.AccentSoft()), s.TextColor(s.Palette.Accent))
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
