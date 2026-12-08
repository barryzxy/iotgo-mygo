package code

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlameLine is one line of blame.
type BlameLine struct {
	Author, Text string
	At           time.Time
}

// BlameOptions tune a Blame.
type BlameOptions struct {
	// Lang highlights the code; empty leaves it plain.
	Lang      string
	FormatAge func(age time.Duration) string
}

// Blame shows code beside who changed each line and when.
func Blame(label string, lines []BlameLine, o BlameOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(lines) == 0 {
		panic(fmt.Sprintf("code: Blame %q needs a label and lines", label))
	}
	oldest, newest := lines[0].At, lines[0].At
	for _, l := range lines {
		if l.Author == "" || l.At.IsZero() {
			panic(fmt.Sprintf("code: Blame %q needs an author and time in every line", label))
		}
		if l.At.Before(oldest) {
			oldest = l.At
		}
		if l.At.After(newest) {
			newest = l.At
		}
	}
	if o.FormatAge == nil {
		o.FormatAge = age
	}
	t := ui.Untrack(c.Theme)
	span := newest.Sub(oldest)
	h := newHighlighter(o.Lang)
	state := uint64(0)
	digits := float32(len(strconv.Itoa(len(lines))))
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, l := range lines {
			var spans []ui.Span
			spans, state = h.line(state, l.Text)
			first := i == 0 || lines[i-1].Author != l.Author || !lines[i-1].At.Equal(l.At)
			heat := float32(1)
			if span > 0 {
				heat = float32(l.At.Sub(oldest)) / float32(span)
			}
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(3), 0, 0)).Key(i)
			if first && i > 0 {
				row.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
			}
			kit.Stagger(root, row, i).Children(func() {
				// 热度是按行算出来的定值：行是入参，装配一次即定，不必挂信号。
				ui.Box().Style(s.Width(3), s.Height(s.Fill), s.NoShrink(true), s.Background(s.Palette.Accent.Alpha(0.15+0.85*heat)))
				ui.Row().Style(s.Width(t.Space(36)), s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.75), 0)).Children(func() {
					if !first {
						return
					}
					display.Avatar(l.Author, nil).Style(s.Width(t.Space(5)), s.Height(t.Space(5)), s.FontSize(t.Rem(0.55)), s.NoShrink(true))
					ui.Text(l.Author).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Muted(o.FormatAge(c.Now().Sub(l.At))).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
				})
				kit.Numeric(strconv.Itoa(i+1)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted.Alpha(0.7)), s.Width(t.Space(2*digits)), s.NoShrink(true), s.TextAlign(s.End))
				ui.Spans(spans).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.LineHeight(1.6), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		}
	})
	return root
}
