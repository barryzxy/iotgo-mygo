package game

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MemoryOptions word the game; Turns, if set, counts cards turned.
type MemoryOptions struct {
	Moves, Done, Hidden string
	Columns             int
	Turns               *int
}

// Memory turns cards to find pairs; cues Swipe, Success.
func Memory(faces []string, matched *[]bool, o MemoryOptions) ui.Element {
	c := ui.Current()
	def(&o.Moves, "%d moves")
	if matched == nil || len(faces) < 4 || len(faces)%2 == 1 || len(*matched) != len(faces) || o.Columns < 0 ||
		o.Turns != nil && *o.Turns < 0 {
		panic(fmt.Sprintf("game: Memory needs an even count of at least 4 faces and a matched flag each, got %d", len(faces)))
	}
	count := map[string]int{}
	for _, f := range faces {
		count[f]++
	}
	// Card order keeps the named face stable.
	for _, f := range faces {
		if f == "" || count[f] != 2 {
			panic(fmt.Sprintf("game: Memory face %q appears %d times, not twice", f, count[f]))
		}
	}
	for i := range faces {
		if (*matched)[i] && !(*matched)[pair(faces, i)] {
			panic(fmt.Sprintf("game: Memory card %d is matched without its pair", i))
		}
	}
	def(&o.Done, "All pairs in %d moves")
	def(&o.Hidden, "Card %d")
	if o.Columns == 0 {
		o.Columns = 4
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() []int { return nil })
	moves := ui.Local(root, "moves", func() int { return 0 })
	shut := ui.Local(root, "shut", func() time.Time { return time.Time{} })
	now := c.Now()
	if len(*open) == 2 && !now.Before(*shut) {
		*open = nil
	}
	if len(*open) == 2 {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
		c.After(shut.Sub(now))
	}
	done := true
	for _, m := range *matched {
		done = done && m
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("brain", 16).Style(s.TextColor(s.Palette.Accent))
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(done)
			if done {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(fmt.Sprintf(o.Done, *moves), s.Palette.Success), s.Transform{Scale: 0.7}, 0)
			} else {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Moves, *moves)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			}
		})
		// TODO(mygo 1.0): .Columns(o.Columns) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)))
		grid.Children(func() {
			for i, f := range faces {
				up := (*matched)[i] || slices.Contains(*open, i)
				label := fmt.Sprintf(o.Hidden, i+1)
				if up {
					label = f
				}
				b := kit.Press(ui.ButtonBase().Label(label).Style(s.AspectRatio(0.8), s.Radius(t.Radius)).Disabled((*matched)[i])).Key(i)
				ink := s.Palette.Accent
				if (*matched)[i] {
					ink = s.Palette.Success
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(b.Hovered())).Mix(t.Background, unit(up)) }, ui.Snappy).Get))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(ink, unit(up)) }, ui.Snappy).Get))
				kit.Stagger(grid, b, i).Children(func() {
					content := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Key(up)
					content.Children(func() {
						if up {
							glyph(f, 24).Style(s.TextColor(ink))
						} else {
							// TODO(mygo 1.0): .TextColor(s.Palette.AccentText.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							glyph("sparkles", 16).Style(s.TextColor(s.Palette.AccentText.Alpha(0.6)))
						}
					})
					// The face swaps edge-on, like a turned card.
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					k := content.Keyframes("turn", []ui.Keyframe{{Value: 0}, {At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					content.Style(s.ScaleX(max(0.05, k)), s.ScaleY(1))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if !up && len(*open) < 2 && !(*matched)[i] {
						*open = append(*open, i)
						cue := sound.Swipe
						if len(*open) == 2 {
							*moves++
							a, z := (*open)[0], (*open)[1]
							if faces[a] == faces[z] {
								(*matched)[a], (*matched)[z] = true, true
								*open = nil
								cue = sound.Success
								root.SetChanged()
							} else {
								*shut = now.Add(800 * time.Millisecond)
							}
						}
						if o.Turns != nil && *o.Turns < math.MaxInt {
							*o.Turns++
							root.SetChanged()
						}
						sound.Play(cue)
						kit.Log("Memory", "turned", "card", i, "moves", *moves)
					}
				})
			}
		})
	})
	return root
}

// pair is the other card showing face i.
func pair(faces []string, i int) int {
	for j, f := range faces {
		if j != i && f == faces[i] {
			return j
		}
	}
	return -1
}
