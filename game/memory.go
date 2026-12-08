package game

import (
	"fmt"
	"math"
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
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// 翻开的两张牌与步数住进信号：牌面、标题都跟着它们重建。
	first := ui.NewSignal(-1)
	second := ui.NewSignal(-1)
	mv := ui.NewSignal(0)
	// 错对过 800 毫秒盖回去：第二张落下才排这一次，盖完自己清干净。
	ui.Effect(func() {
		if second.Get() < 0 {
			return
		}
		ui.OnCleanup(c.After(800*time.Millisecond, func() {
			if second.Peek() < 0 {
				return
			}
			first.Set(-1)
			second.Set(-1)
		}))
	})
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("brain", 16).Style(s.TextColor(s.Palette.Accent))
			ui.DynamicOn(mv.Get, func(int) {
				done := true
				for _, m := range *matched {
					done = done && m
				}
				if done {
					kit.Arrive(kit.Chip(fmt.Sprintf(o.Done, mv.Peek()), s.Palette.Success), s.Transform{Scale: 0.7}, 0).Key(true)
				} else {
					kit.Numeric(fmt.Sprintf(o.Moves, mv.Peek())).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true}).Key(false)
				}
			})
		})
		grid := ui.Box().Style(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)))
		grid.Children(func() {
			for i, f := range faces {
				// 一张牌只在翻开或配齐时重建：牌面在侧边转过去，
				// 也因此只演这一张，不连带整桌。
				up := func() bool {
					a, b := first.Get(), second.Get()
					return (*matched)[i] || a == i || b == i
				}
				key := func() [2]bool {
					face := up()
					return [2]bool{face, (*matched)[i]}
				}
				ui.DynamicOn(key, func(k [2]bool) {
					face, got := k[0], k[1]
					label := fmt.Sprintf(o.Hidden, i+1)
					if face {
						label = f
					}
					b := kit.Press(ui.ButtonBase().Label(label).Style(s.AspectRatio(0.8), s.Radius(t.Radius)).Disabled(got)).Key(i)
					bHot := kit.Hover(b)
					ink := s.Palette.Accent
					if got {
						ink = t.Success
					}
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())).Mix(t.Background, unit(face)) }, ui.Snappy).Get))
					b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(ink, unit(face)) }, ui.Snappy).Get))
					kit.Stagger(grid, b, i).Children(func() {
						content := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Key(face)
						// 牌面在侧边翻过去：这一支新生时从零宽展开。
						turn := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
						content.Style(s.ScaleX(func() float32 { return max(0.05, turn.Get()) }), s.ScaleY(1))
						content.Children(func() {
							if face {
								glyph(f, 24).Style(s.TextColor(ink))
							} else {
								glyph("sparkles", 16).Style(s.TextColor(s.Palette.AccentText.Alpha(0.6)))
							}
						})
					})
					b.OnClick(func() {
						if (*matched)[i] || second.Peek() >= 0 || first.Peek() == i || second.Peek() == i {
							return
						}
						cue := sound.Swipe
						if a := first.Peek(); a >= 0 {
							second.Set(i)
							mv.Set(mv.Peek() + 1)
							if faces[a] == faces[i] {
								(*matched)[a], (*matched)[i] = true, true
								first.Set(-1)
								second.Set(-1)
								cue = sound.Success
							}
						} else {
							first.Set(i)
						}
						if o.Turns != nil && *o.Turns < math.MaxInt {
							*o.Turns++
						}
						root.SetChanged()
						sound.Play(cue)
						kit.Log("Memory", "turned", "card", i, "moves", mv.Peek())
					})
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
