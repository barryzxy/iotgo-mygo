package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Severity is a problem's level.
type Severity uint8

// Problem severities.
const (
	ProbError Severity = iota
	ProbWarning
	severityCount
)

// Problem is one error or warning.
type Problem struct {
	Severity Severity
	File     string
	Line     int
	Message  string
}

// ProblemsOptions word a line, "%d" taking the number.
type ProblemsOptions struct {
	Line string
}

// Problems lists errors and warnings by file under their tallies.
func Problems(label string, problems []Problem, selected *int, o ProblemsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(problems) == 0 || selected == nil || *selected < -1 || *selected >= len(problems) {
		panic(fmt.Sprintf("code: Problems %q needs a label, problems and a choice or -1", label))
	}
	var count [severityCount]int
	for _, p := range problems {
		if p.Severity >= severityCount || p.File == "" || p.Line < 1 || p.Message == "" {
			panic(fmt.Sprintf("code: Problems %q needs a severity, a file, a line and a message", label))
		}
		count[p.Severity]++
	}
	def(&o.Line, "Ln %d")
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill), s.Padding(0, 0, t.Space(1), 0)).Role(ui.RoleList).Label(label)
	// 选中项归宿主：live 把宿主的写入搬进来，点击时同时写指针与信号。
	sel := live(func() int { return *selected })
	var order []string
	byFile := map[string][]int{}
	for i, p := range problems {
		if _, ok := byFile[p.File]; !ok {
			order = append(order, p.File)
		}
		byFile[p.File] = append(byFile[p.File], i)
	}
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			tally := func(glyph string, ink s.Color, n int) {
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(ink)).Children(func() {
					ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					kit.Numeric(strconv.Itoa(n)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			}
			tally("circle-x", s.Palette.Danger, count[ProbError])
			tally("triangle-alert", s.Palette.Warning, count[ProbWarning])
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).FocusGroup(ui.Vertical).Children(func() {
			k := 0
			for _, file := range order {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					k = problemGroup(root, file, byFile[file], problems, selected, sel, o.Line, k)
				}).Key(file)
			}
		})
	})
}

// problemGroup builds a file's rows; it returns the stagger.
func problemGroup(root ui.Element, file string, rows []int, problems []Problem, selected *int, sel *ui.Signal[int], line string, k int) int {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2), t.Space(0.5), t.Space(2))).Children(func() {
		ui.Icon(icon.Must(glyphFor(file))).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
		ui.Text(file).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
		kit.Numeric(strconv.Itoa(len(rows))).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.Padding(0, t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Surface))
	})
	seen := map[string]int{}
	for _, i := range rows {
		p := problems[i]
		key := ident(seen, fmt.Sprintf("%d %d %q", p.Severity, p.Line, p.Message))
		problemRow(root, i, k, key, p, selected, sel, line)
		k++
	}
	return k
}

// problemRow builds one selectable problem row.
func problemRow(root ui.Element, i, k int, key string, p Problem, selected *int, sel *ui.Signal[int], line string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	on := func() bool { return sel.Get() == i }
	glyph, ink := "triangle-alert", s.Palette.Warning
	if p.Severity == ProbError {
		glyph, ink = "circle-x", s.Palette.Danger
	}
	b := kit.Press(ui.ButtonBase().Label(p.Message).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2), t.Space(1.25), t.Space(6)), s.Radius(t.Radius)).Checked(on)).Key(key)
	bHot := kit.Hover(b)
	kit.Stagger(root, b, k)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(on()))
	}, ui.Snappy).Get))
	b.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(ink))
			ui.Text(p.Message).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Numeric(fmt.Sprintf(line, p.Line)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		})
	})
	b.OnClick(func() {
		if !on() {
			*selected = i
			sel.Set(i)
			sound.Play(sound.Select)
			kit.Log("Problems", "selected", "index", i)
		}
	})
}
