package shop

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Question is one customer question and its answer, if any.
type Question struct {
	Text, Answer string
}

// QandAOptions word the list; Q and A mark each pair.
type QandAOptions struct{ Placeholder, Ask, Empty, None, Q, A string }

// QandA lists answered questions and asks new ones; cue Send.
func QandA(questions *[]Question, draft *string, o QandAOptions) (root, ask ui.Element) {
	c := ui.Current()
	if questions == nil || draft == nil {
		panic("shop: QandA needs questions and a draft")
	}
	def(&o.Placeholder, "Ask a question")
	def(&o.Ask, "Ask")
	def(&o.Empty, "No answers yet")
	def(&o.None, "No questions yet. Be the first to ask.")
	def(&o.Q, "Q")
	def(&o.A, "A")
	t := ui.Untrack(c.Theme)
	// 草稿与问题表都住信号：草稿框直接绑定 draftSig，提问后表随信号重建。
	draftSig := ptrString(draft)
	qs := ui.NewSignalFunc(slices.Clone(*questions), slices.Equal[[]Question])
	ui.WatchFunc(qs.Get, func(v, _ []Question) { *questions = v }, slices.Equal[[]Question])
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup)
	mark := func(letter string, ink s.Color) {
		ui.Text(letter).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink), s.TextAlign(s.Center), s.Width(t.Space(5)), s.NoShrink(true), s.Padding(t.Space(0.5), 0), s.Radius(t.Space(1)), s.Background(ink.Alpha(0.12)))
	}
	// submit 由回车与点击 Ask 共用：读草稿、追加一问、清空草稿并配音。
	submit := func() {
		text := strings.TrimSpace(draftSig.Peek())
		if text == "" {
			return
		}
		qs.Set(append(slices.Clone(qs.Peek()), Question{Text: text}))
		draftSig.Set("")
		sound.Play(sound.Send)
		kit.Log("QandA", "asked", "runes", utf8.RuneCountInString(text))
	}
	root.Children(func() {
		list := ui.Column().Key("list").Style(s.Width(s.Fill))
		list.Children(func() {
			// 问题表会增长，用 ui.Dynamic 随信号重跑，还原旧的整表重建。
			ui.Dynamic(func() {
				items := qs.Get()
				if len(items) == 0 {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), 0), s.TextColor(s.Palette.TextMuted)).Children(func() {
						ui.Icon(icon.Must("message-square-text")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
						ui.Text(o.None).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					})
					return
				}
				seen := map[string]int{}
				for i, q := range items {
					if strings.TrimSpace(q.Text) == "" {
						panic("shop: QandA questions need text")
					}
					key := fmt.Sprintf("%q#%d", q.Text, seen[q.Text])
					seen[q.Text]++
					row := ui.Column().Key(key).Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5), 0), s.BorderColor(s.Palette.Border.Alpha(unit(i < len(items)-1))), s.BorderWidth(0, 0, 1, 0))
					kit.Stagger(list, row, i).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Children(func() {
							mark(o.Q, s.Palette.Accent)
							ui.Text(q.Text).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Grow(1), s.MinWidth(0))
						})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Children(func() {
							mark(o.A, s.Palette.TextMuted)
							if q.Answer == "" {
								kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
							} else {
								ui.Text(q.Answer).Style(s.FontSize(t.Rem(0.85)), s.LineHeight(1.5), s.Grow(1), s.MinWidth(0))
							}
						})
					})
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Key("ask-form").Children(func() {
			in := ui.TextInput(draftSig)
			in.Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Grow(1))
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || strings.TrimSpace(k.Text()) == "" {
					return false
				}
				submit()
				return true
			})
			ask = addButton(o.Ask).Disabled(func() bool { return strings.TrimSpace(draftSig.Get()) == "" })
			ask.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must("send-horizontal")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					ui.Text(o.Ask).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			// 点击 Ask 与回车共用 submit；ask 在本轮 build 里才拿到句柄，故在此挂 OnClick。
			ask.OnClick(submit)
		})
	})
	return root, ask
}
