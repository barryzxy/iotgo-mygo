package code

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Branch is a branch and its distance from its base.
type Branch struct {
	Name          string
	Ahead, Behind int
}

// BranchPickerOptions are the copy knobs of BranchPicker.
type BranchPickerOptions struct {
	Placeholder, Empty, Current string
}

// BranchPicker lists branches to search and pick; cue Select.
func BranchPicker(label string, branches []Branch, current *int, query *string, o BranchPickerOptions) (root, field ui.Element) {
	c := ui.Current()
	if label == "" || len(branches) == 0 || current == nil || query == nil || *current < 0 || *current >= len(branches) {
		panic(fmt.Sprintf("code: BranchPicker %q needs branches and bound values", label))
	}
	seen := map[string]bool{}
	for _, b := range branches {
		if b.Name == "" || seen[b.Name] || b.Ahead < 0 || b.Behind < 0 {
			panic(fmt.Sprintf("code: BranchPicker %q needs unique names and counts not below zero", label))
		}
		seen[b.Name] = true
	}
	def(&o.Placeholder, "Search branches")
	def(&o.Empty, "No branches match")
	def(&o.Current, "current")
	t := ui.Untrack(c.Theme)
	// 查询与命中行：SearchField 直接编辑信号，Watch 把结果写回宿主并重算命中表。
	// 命中表是切片，配 slices.Equal 才不会被每轮询都当成新值。
	querySig := ui.NewSignal(*query)
	hits := ui.NewSignalFunc(matchBranches(branches, *query), slices.Equal)
	ui.Watch(querySig.Get, func(q, _ string) {
		*query = q
		hits.Set(matchBranches(branches, q))
	})
	// 当前分支归宿主：轮询搬进信号，点击时同时写回。
	cur := live(func() int { return *current })
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			field = ui.SearchField(querySig).Placeholder(o.Placeholder).Style(s.Grow(1))
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleList).Children(func() {
			shown := 0
			ui.For(hits.Get, func(i int) int { return i }, func(i int) {
				b := branches[i]
				lo, hi := kit.IndexFold(b.Name, strings.TrimSpace(querySig.Peek()))
				on := func() bool { return i == cur.Get() }
				row := kit.Press(ui.ButtonBase().Label(b.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(b.Name)
				rowHot := kit.Hover(row)

				kit.Stagger(root, row, shown)
				shown++
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(on()))
				}, ui.Snappy).Get))
				row.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must("git-branch")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx), s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								if on() {
									return s.TextColor(s.Palette.Accent)
								}
								return s.TextColor(s.Palette.TextMuted)
							}))
						ui.Spans(kit.Marked(t, b.Name, lo, hi)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if b.Ahead > 0 {
							kit.Numeric("↑"+strconv.Itoa(b.Ahead)).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Success), s.NoShrink(true))
						}
						if b.Behind > 0 {
							kit.Numeric("↓"+strconv.Itoa(b.Behind)).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Warning), s.NoShrink(true))
						}
						// 当前分支的胶标跟着选中走：Show 收掉时随 Exit 退场。
						ui.Show(on, func() {
							kit.Chip(o.Current, s.Palette.Accent).Style(kit.Enter)
						})
					})
				})
				row.OnClick(func() {
					if !on() {
						*current = i
						cur.Set(i)
						sound.Play(sound.Select)
						kit.Log("BranchPicker", "selected", "index", i)
					}
				})
			})
			ui.Show(func() bool { return len(hits.Get()) == 0 }, func() {
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(4))).Style(kit.Enter).Children(func() {
					ui.Icon(icon.Must("search-x")).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
			})
		})
	})
	return root, field
}

// matchBranches lists the indexes whose names hold q, case-folded.
func matchBranches(branches []Branch, query string) []int {
	q := strings.TrimSpace(query)
	var hits []int
	for i, b := range branches {
		if lo, _ := kit.IndexFold(b.Name, q); q == "" || lo >= 0 {
			hits = append(hits, i)
		}
	}
	return hits
}
