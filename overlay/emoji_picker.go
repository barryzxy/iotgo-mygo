package overlay

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Emoji is a character and its searchable name.
type Emoji struct{ Char, Name string }

// EmojiGroup is a titled group of emoji.
type EmojiGroup struct {
	Title string
	Emoji []Emoji
}

// EmojiPickerOptions tune an EmojiPicker.
type EmojiPickerOptions struct {
	Empty string
}

// EmojiPicker is a searchable grid of emoji by group.
func EmojiPicker(label string, groups []EmojiGroup, chosen *string, o EmojiPickerOptions) ui.Element {
	if label == "" || len(groups) == 0 || chosen == nil {
		panic(fmt.Sprintf("overlay: EmojiPicker %q needs groups and a choice", label))
	}
	names, titles := map[string]bool{}, map[string]bool{}
	for _, g := range groups {
		if g.Title == "" || titles[g.Title] || len(g.Emoji) == 0 {
			panic(fmt.Sprintf("overlay: EmojiPicker %q groups need unique titles and emoji", label))
		}
		titles[g.Title] = true
		for _, e := range g.Emoji {
			if e.Char == "" || e.Name == "" || names[e.Name] {
				panic(fmt.Sprintf("overlay: EmojiPicker %q emoji need a character and a unique name", label))
			}
			names[e.Name] = true
		}
	}
	def(&o.Empty, "No emoji found")
	t := ui.Untrack(ui.Current().Theme)
	query := ui.NewSignal("")
	root := ui.Column().Style(style.Width(t.Space(80)), style.Gap(t.Space(2)))
	shown := *chosen
	// The grid lists the groups that match, so it is rebuilt from the query
	// instead of being laid out once at the first keystroke.
	grid := func(q string) {
		ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(t.Space(64))).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
				found := false
				for g, grp := range groups {
					var hits []Emoji
					for _, e := range grp.Emoji {
						if strings.Contains(strings.ToLower(e.Name), q) {
							hits = append(hits, e)
						}
					}
					if len(hits) == 0 {
						continue
					}
					found = true
					ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Key(grp.Title).Children(func() {
						kit.Muted(grp.Title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.75)))
						ui.Row().Style(style.Wrap(true), style.Gap(t.Space(0.5))).FocusGroup(ui.Horizontal).Children(func() {
							for _, e := range hits {
								b := kit.Press(ui.ButtonBase().Label(e.Name).Tooltip(e.Name).Style(style.Width(t.Space(9)), style.Height(t.Space(9)), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))).Key(e.Name)
								bHot := wireHover(b)
								bg := func() style.Color {
									if e.Char == shown {
										return style.Palette.Accent.Alpha(0.16)
									}
									return style.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
								}
								grow := ui.AnimateTo(func() float32 { return unit(bHot.Get()) }, ui.Bouncy)
								b.Style(style.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Children(func() {
									ui.Text(e.Char).Style(style.FontSize(t.Rem(1.3)), style.ScaleX(func() float32 { return 1 + 0.2*grow.Get() }), style.ScaleY(func() float32 { return 1 + 0.2*grow.Get() }))
								})
								b.OnClick(func() {
									*chosen = e.Char
									root.SetChanged()
									sound.Play(sound.Select)
									kit.Log("EmojiPicker", "chose", "group", g)
								})
							}
						})
					})
				}
				if !found {
					kit.Muted(o.Empty).Style(style.Padding(t.Space(3)), kit.Enter).Key("empty")
				}
			})
		})
	}
	root.Children(func() {
		ui.SearchField(query).Label(label).Style(style.Width(style.Fill))
		ui.DynamicOn(query.Get, func(raw string) { grid(strings.ToLower(strings.TrimSpace(raw))) })
	})
	return root
}
