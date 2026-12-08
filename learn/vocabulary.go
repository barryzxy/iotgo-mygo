package learn

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Word is a term; Tone is Hz, 0 for none.
type Word struct {
	Term, Reading, Meaning, Example string
	Tone                            float64
}

// VocabularyOptions word the list; Played, if set, counts tones.
type VocabularyOptions struct {
	Title, Count, Listen string
	Played               *int
}

// Vocabulary lists words; a row opens its example; cue Tap.
//
// 展开哪一行与「刚听过」都是信号：展开列由 layout.Collapse 读信号开合，
// 播放键的高亮和喇叭的弹跳跟 fresh 走，300ms 后自己落回去。
func Vocabulary(words []Word, open *int, o VocabularyOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Vocabulary")
	if open == nil || len(words) == 0 || *open < -1 || *open >= len(words) || o.Played != nil && *o.Played < 0 {
		panic(fmt.Sprintf("learn: Vocabulary %q needs words and an open row in range", o.Title))
	}
	terms := make([]string, len(words))
	for i, w := range words {
		if strings.TrimSpace(w.Meaning) == "" || w.Tone != 0 && !(w.Tone >= 20 && w.Tone <= 20000) {
			panic(fmt.Sprintf("learn: Vocabulary %q needs a meaning and a tone of 0 or 20–20000 Hz", w.Term))
		}
		terms[i] = w.Term
	}
	unique("Vocabulary", terms)
	def(&o.Count, "%d words")
	def(&o.Listen, "Listen to %s")
	t := ui.Untrack(c.Theme)
	openAt := ptrInt(open)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("languages", o.Title, func() { kit.Chip(fmt.Sprintf(o.Count, len(words)), style.Palette.Accent) })
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2)))
		list.Children(func() {
			for i, w := range words {
				on := func() bool { return openAt.Get() == i }
				item := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius)).Key(strconv.Quote(w.Term))
				item.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.Accent.Alpha(0.07), unit(on())) }, ui.Snappy).Get))
				kit.Stagger(list, item, i).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
						b := kit.Press(ui.ButtonBase().Label(w.Term).Style(style.Grow(1), style.MinWidth(0), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius), style.Align(style.Stretch)).Checked(on))
						bHot := kit.Hover(
							b)

						b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
							return t.Background.Alpha(0).Mix(t.SurfaceHover, unit(bHot.Get() && !on()))
						}, ui.Snappy).Get))
						b.Children(func() {
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
								ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
									ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
										ui.Text(w.Term).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(t.Space(36)), style.SingleLine(true))
										if w.Reading != "" {
											kit.Muted(w.Reading).Style(style.FontSize(t.Rem(0.72)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
										}
									})
									kit.Muted(w.Meaning).Style(style.FontSize(t.Rem(0.78)), style.Width(style.Fill), style.Wrap(true))
								})
								// 1.0 里转角是样式属性，绑在「这一行开着」的读数上。
								glyph("chevron-down", 16).Style(style.TextColor(style.Palette.TextMuted), style.Rotate(func() float32 { return 180 * unit(on()) }))
							})
						})
						b.OnClick(func() {
							if on() {
								openAt.Set(-1)
							} else {
								openAt.Set(i)
							}
							sound.Play(sound.Tap)
							kit.Log("Vocabulary", "opened", "row", openAt.Peek())
						})
						if w.Tone == 0 {
							return
						}
						// 刚按过的那一下亮 300ms：一个信号加一次性定时器，不挂在元素上计时。
						fresh := ui.NewSignal(false)
						s := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Listen, w.Term)).Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.NoShrink(true))).Key("listen")
						sHot := kit.Hover(s)
						s.Style(style.Background(ui.AnimateColorTo(func() style.Color {
							return t.Accent.Alpha(0.1).Mix(t.Accent.Alpha(0.22), unit(sHot.Get() || fresh.Get()))
						}, ui.Snappy).Get))
						s.Style(style.TextColor(style.Palette.Accent))
						s.Children(func() {
							g := glyph("volume-2", 16)
							k := ui.AnimateTo(func() float32 { return 1 + 0.25*unit(fresh.Get()) }, ui.Bouncy)
							g.Style(style.Scale(k.Get), style.ScaleY(k.Get))
						})
						s.OnClick(func() {
							fresh.Set(true)
							c.After(300*time.Millisecond, func() { fresh.Set(false) })
							sound.PlayNote(w.Tone)
							if o.Played != nil && *o.Played < math.MaxInt {
								*o.Played++
							}
							kit.Log("Vocabulary", "listened", "row", i)
						})
					})
					layout.Collapse(func() bool { return on() && w.Example != "" }, func() {
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(0, t.Space(3), t.Space(2.5), t.Space(3))).Children(func() {
							ui.Box().Style(style.Width(t.Space(0.75)), style.Height(style.Fill), style.Radius(999), style.Background(style.Palette.Accent.Alpha(0.5)))
							ui.Text(w.Example).Style(style.FontSize(t.Rem(0.78)), style.TextColor(t.Text.Mix(t.TextMuted, 0.3)), style.Grow(1), style.MinWidth(0))
						})
					})
				})
			}
		})
	})
	return root
}
