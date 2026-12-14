package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// MarkdownEditorOptions 调整 MarkdownEditor。
type MarkdownEditorOptions struct {
	// Placeholder 是调用方给的文案。
	Placeholder string
}

// MarkdownEditor 编辑 Markdown，旁边是交叉淡入淡出的预览。
func MarkdownEditor(source *string, o MarkdownEditorOptions) ui.Element {
	c := ui.Current()
	if source == nil {
		panic("input: MarkdownEditor needs a source")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Write Markdown"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start))
	sig_source := ptrString(source)
	last := ui.NewSignal(*source)
	previous := ui.NewSignal(*source)
	// 淡入在源文字一动时把旧的渲染换出、新的换入。
	fade := ui.NewAnimated(1, ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})
	ui.Watch(func() string { return sig_source.Get() }, func(text, was string) {
		if text == was {
			return
		}
		previous.Set(was)
		last.Set(text)
		fade.Jump(0)
		fade.Animate(1, ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})
	})
	return root.Children(func() {
		editor := ui.TextAreaBase(sig_source)
		editor.Placeholder(o.Placeholder)
		editor.Style(s.Grow(1), s.Basis(0), s.MinHeight(t.Rem(10)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		editor.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
		})
		preview := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinHeight(t.Rem(10)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface))
		preview.Children(func() {
			current := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			current.Style(ui.LiveOpacity(fade))
			current.Children(func() { markdown.View(last, nil) })
			// 被换下的那份渲染只在交叉淡入还跑着时才站着。
			ui.Show(func() bool { return fade.Get() < 1 }, func() {
				old := ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
				old.Style(ui.LiveOpacity(func() float32 { return 1 - fade.Get() }))
				old.Children(func() { markdown.View(previous, nil) })
			})
		})
	})
}
