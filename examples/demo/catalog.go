package main

import (
	_ "embed"
	"fmt"
	"reflect"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// catalogRaw 是 tools/demogen 生成的符号目录：一行一条，制表符分六列
// （类别、包、名字、签名或字段、文档首行、首参或结果）。
//
//go:embed catalog.txt
var catalogRaw string

// entry 是目录里的一行。kind 取 C 组件、F 函数、T 类型、K 常量。
type entry struct {
	kind, pkg, name, detail, doc, tail string
}

const catalogCap = 240

var (
	entries    []entry
	byPkg      = map[string][]entry{}
	constNames = map[string][]string{}
	pkgKinds   = map[string]map[string]int{}
)

func init() {
	for _, line := range strings.Split(catalogRaw, "\n") {
		cols := strings.Split(line, "\t")
		if len(cols) < 6 {
			continue
		}
		e := entry{cols[0], cols[1], cols[2], cols[3], cols[4], cols[5]}
		entries = append(entries, e)
		byPkg[e.pkg] = append(byPkg[e.pkg], e)
		if pkgKinds[e.pkg] == nil {
			pkgKinds[e.pkg] = map[string]int{}
		}
		pkgKinds[e.pkg][e.kind]++
		if e.kind == "K" {
			constNames[e.pkg] = append(constNames[e.pkg], e.name)
		}
	}
}

// enumSuffixes 是常量命名里常见的类型后缀：PresenceStatus 的档位叫 PresenceOnline，
// DockSide 的档位叫 DockLeft。去掉后缀得到的前缀就能数出档位数量。
var enumSuffixes = []string{"Status", "Side", "Spot", "Kind", "Level", "Condition", "Variant", "Mode", "State", "Size", "Type", "Direction", "Position"}

// enumBase 削掉类型名尾缀，得到常量族的共同前缀。
func enumBase(name string) string {
	for _, cut := range enumSuffixes {
		if len(name) > len(cut) && strings.HasSuffix(name, cut) {
			return strings.TrimSuffix(name, cut)
		}
	}
	return name
}

// enumCount 数出一个具名整数类型有几档。目录里的常量行是唯一线索；数不出来就返回
// 0，调用方固定取第一档——iota 的第一档永远合法。
func enumCount(t reflect.Type) int {
	base := enumBase(t.Name())
	n := 0
	for _, name := range constNames[shortPkg(t.PkgPath())] {
		if len(name) > len(base) && strings.HasPrefix(name, base) {
			n++
		}
	}
	return n
}

// enumText 从常量名里推一个具名字符串枚举的合法值。库里的约定是常量值等于
// 去掉类型前缀后的小写名（GlowRotate = "rotate"、BlurTop = "top"），所以目录里
// 数得出常量族就照着推；数不出来返回 false，交回普通样例文本。
func enumText(t reflect.Type, a at) (string, bool) {
	base := enumBase(t.Name())
	var got []string
	for _, name := range constNames[shortPkg(t.PkgPath())] {
		if len(name) > len(base) && strings.HasPrefix(name, base) {
			got = append(got, strings.ToLower(name[len(base):]))
		}
	}
	if len(got) == 0 {
		return "", false
	}
	return got[a.pick()%len(got)], true
}

// shortPkg 把反射给出的全路径收成包名，用来对齐目录里的 pkg 列。
func shortPkg(path string) string {
	if i := strings.LastIndexByte(path, '/'); i >= 0 {
		return path[i+1:]
	}
	return path
}

// kindBadge 把目录行的类别映射成角标文字与语义色。
var kindBadge = map[string]struct {
	text    string
	variant display.BadgeVariant
}{
	"C": {"组件", display.BadgeAccent},
	"F": {"函数", display.BadgeSuccess},
	"T": {"类型", display.BadgeNeutral},
	"K": {"常量", display.BadgeWarning},
}

// catalogPage 是目录页：搜索时列出命中，否则列出选中包，都没选就看包的规模。
func (a *App) catalogPage() {
	c := ui.Current()
	t := c.Theme()
	q := strings.TrimSpace(a.query)
	var list []entry
	switch {
	case q != "":
		for _, e := range entries {
			if len(list) >= catalogCap {
				break
			}
			if hits(e, q) {
				list = append(list, e)
			}
		}
	case a.nav > 0 && a.nav <= len(a.pkgs):
		list = byPkg[a.pkgs[a.nav-1]]
	}
	ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		layout.PageHeader("符号目录", layout.PageHeaderOptions{
			Subtitle: a.catalogHint(q, len(list)),
		}).Style(style.NoShrink(true))
		layout.ScrollArea(layout.ScrollAreaOptions{}, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
				if q == "" && a.nav == 0 {
					a.pkgOverview()
					return
				}
				for _, e := range list {
					a.catalogRow(e, q)
				}
			})
		}).Style(style.Grow(1), style.MinHeight(0))
	})
}

// catalogHint 说明这次看到的是什么范围，以及为什么可能被截断。
func (a *App) catalogHint(q string, n int) string {
	if q != "" {
		return fmt.Sprintf("匹配 %q 的前 %d 条（目录共 %d 行）", q, n, len(entries))
	}
	if a.nav > 0 && a.nav <= len(a.pkgs) {
		return fmt.Sprintf("%s 包的全部导出符号", a.pkgs[a.nav-1])
	}
	return "选中左侧的包看它的符号，或直接搜索"
}

// hits 让搜索覆盖名字、签名与说明：只按名字搜的话，中文说明就白写了。
func hits(e entry, q string) bool {
	s := strings.ToLower(e.pkg + " " + e.name + " " + e.detail + " " + e.doc)
	return strings.Contains(s, strings.ToLower(q))
}

// pkgOverview 列出每个包的规模，顺带说明四类条目各是什么。
func (a *App) pkgOverview() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
		for _, k := range []string{"C", "F", "T", "K"} {
			display.Badge(kindBadge[k].text, display.BadgeOptions{Variant: kindBadge[k].variant})
		}
	})
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for _, p := range a.pkgs {
		counts := pkgKinds[p]
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2)), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border), style.Radius(t.Radius), style.Background(style.Palette.
			Surface)).Children(func() {
			display.Tag(p, display.TagOptions{Icon: pkgIcons[p]})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf("组件 %d · 函数 %d · 类型 %d · 常量 %d",
				counts["C"], counts["F"], counts["T"], counts["K"])).Style(style.FontSize(t.Rem(0.85)))
		})
	}
}

// catalogRow 是一行符号：类别角标、名字（命中处加粗）、签名与说明。
func (a *App) catalogRow(e entry, q string) {
	c := ui.Current()
	t := c.Theme()
	meta := kindBadge[e.kind]
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)), style.Padding(t.Space(1.5), t.Space(2)), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border), style.Radius(t.Radius), style.Background(style.Palette.
		Surface)).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			display.Badge(meta.text, display.BadgeOptions{Variant: meta.variant})
			lo, hi := kit.IndexFold(e.name, q)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Spans(kit.Marked(t, e.name, lo, hi)).Style(style.Font(theme.MonoFont()), style.FontSize(t.Rem(0.92)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(e.pkg).Style(style.FontSize(t.Rem(0.8)))
		})
		if e.detail != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(e.detail).Style(style.Font(theme.MonoFont()), style.FontSize(t.Rem(0.78)), style.TextColor(style.Palette.
				TextMuted))
		}
		if e.doc != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(e.doc).Style(style.FontSize(t.Rem(0.82)), style.Wrap(true))
		}
	})
}
