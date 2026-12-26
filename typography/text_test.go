package typography

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestTextTransitions(t *testing.T) {
	// 每个件都要拿到「同一条信号」而不是一个字符串：1.0 的视图只装配一轮，
	// 传死字符串的话改 text 变量根本到不了元素，交叉淡入也就没东西可淡。
	cases := []struct {
		name  string
		want  string
		build func(*ui.Signal[string]) ui.Element
	}{
		{"Title", "second", func(t *ui.Signal[string]) ui.Element { return Title(t) }},
		{"Subtitle", "second", func(t *ui.Signal[string]) ui.Element { return Subtitle(t) }},
		{"Paragraph", "second", func(t *ui.Signal[string]) ui.Element { return Paragraph(t) }},
		{"Caption", "second", func(t *ui.Signal[string]) ui.Element { return Caption(t) }},
		{"Overline", "SECOND", func(t *ui.Signal[string]) ui.Element { return Overline(t) }},
		{"InlineCode", "second", func(t *ui.Signal[string]) ui.Element { return InlineCode(t) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text := ui.NewSignal("first")
			tt := uitest.Open(t, func() { tc.build(text) }, 300, 200)
			text.Set("second")
			tt.Frame()
			settles(t, tt, tc.name)
			if !tt.HasText(tc.want) || tt.HasText("first") || tt.HasText("FIRST") {
				t.Errorf("texts %q", tt.Texts())
			}
		})
	}
}

func TestHeading(t *testing.T) {
	tt := appears(t, func() {
		ui.Column().Children(func() {
			Heading("Highest", 1)
			Heading("Lowest", 6)
		})
	}, 300, 200)
	tt.Advance(300 * time.Millisecond)
	if find(t, tt, "Highest").H <= find(t, tt, "Lowest").H {
		t.Error("heading levels did not change size")
	}
	for _, level := range []int{0, 7} {
		panics(t, "Heading level", func() { ui.Render(func() { Heading("Bad", level) }, 10, 10, 1) })
	}
}

func TestTextArrivals(t *testing.T) {
	cases := []struct {
		name  string
		build func(string) ui.Element
	}{
		{"Display", Display},
		{"Lead", Lead},
		{"Eyebrow", Eyebrow},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 这三件都是 kit.Arrive 的入场件，1.0 只在件「出现」时播，所以要 appears。
			tt := appears(t, func() { tc.build("Words") }, 300, 200)
			settles(t, tt, tc.name)
			find(t, tt, "Words")
		})
	}
}

func TestLabel(t *testing.T) {
	text := ui.NewSignal("Email")
	tt := appears(t, func() {
		Label(text, LabelOptions{Required: true})
	}, 300, 200)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("*") {
		t.Error("required mark missing")
	}
	text.Set("Account")
	tt.Frame()
	settles(t, tt, "Label text")
	find(t, tt, "Account")
}
