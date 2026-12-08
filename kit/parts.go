package kit

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stagger arrives a row, staggered by its index.
//
// 旧实现用 ui.Local 记住列表「出生」的时刻，只在这一秒内排队进场；1.0 删了 ui.Local，
// 而列表元素的装配时刻本来就只有第一次会跑到，于是排队退化成按下标算延迟：前八行依次
// 晚 40ms，第九行起不再等，追加的行因此也不会突然排队进场。
//
// 另有一条 1.0 的脾气值得知道：进场过渡只发给「这一轮新进来的那根分支」，嵌在分支里的
// 孙节点不会各自再走一遍。整块内容随父节点一起出现时，被 Stagger 的行其实不动。
func Stagger(list, row ui.Element, i int) ui.Element {
	c := ui.Current()
	delay := time.Duration(min(i, 8)) * 40 * time.Millisecond
	return Arrive(row, s.Transform{Y: c.Theme().Space(1)}, delay)
}

// CardHead is a card's title row: icon, title, then trailing.
func CardHead(glyph, title string, trailing func()) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.BorderColor(s.Palette.
		Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx),
			s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		if trailing != nil {
			trailing()
		}
	})
}

// Chip is a small tinted pill; new text cross-fades.
//
// text is a string value: a word that comes from state the caller keeps moving
// (a count, a total) is handed a function or a signal, because the pill is
// made
// once and only a binding can follow what changed after it.
func Chip[V ui.StringValue](text V, ink s.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	pill := ui.Row().Style(s.NoShrink(true), s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(ink.Alpha(0.12)))
	return pill.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
	})
}
