package tmaitools

import (
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageOptions 调工具箱页：文案、三根宽度、右栏插槽与选中的回调。
type PageOptions struct {
	// Words 是页面上的每一句话，留空的字段用英文默认。
	Words PageWords
	// LeftSize 是分节栏宽，ListSize 是工具列表宽，CenterSize 是「列表加面板」
	// 那一大格在最外层三分里的宽——只有右栏开着时它才有意义。
	// 三根都可以留 nil：页面自己拿一份，换工具、开合右栏时拖过的数还在，
	// 整页重装配则回到默认。要让它跨过路由留存（存进配置）就递宿主自己的指针，
	// 口径同 layout.ScrollArea 的 State。
	LeftSize, ListSize, CenterSize *float32
	// Right 是宿主挂在最右的那一栏：本应用的侧栏、笔记、日志。给 nil 就没有第四栏，
	// 那条工具条连同开合那颗一起省掉——所以想让右栏可用，必须把插槽交出来。
	Right func()
	// RightOpen 绑右栏的开合，默认合上：一进来就摆四栏，操作员先要找的是工具，
	// 不是宿主自己的侧栏。留 nil 由页面自己记这一个数。
	RightOpen *bool
	// OnPick 在选中的工具换件时调用，宿主拿它同步路由或记「最近使用」。
	// 页面刚装配那一轮不算一次选择，所以它不会平白响一声。
	OnPick func(tool Tool, section Section)
}

// Page 画一整页工具箱：左栏分节、中栏工具列表、右边面板区，最右是宿主自己的侧栏。
//
// Usage:
//
//	page := tmaitools.Page(&a.toolSection, &a.toolName, groups,
//		tmaitools.PageOptions{Words: tmaitools.PageWords{Title: "Toolbox"}})
//
// groups 是宿主的目录：本包不自带目录（那要接同层够不到的 code 面板），宿主
// 自己拼 Group，或取 toolkit.Builtin() 那份现成的。
//
// section 与 tool 是宿主的两根指针：「在看哪一节」「在用哪件」是路由状态，
// 页面重装配、宿主存档、从别处跳进来都要读同一个数，所以不归库管。空着的
// section 当场填成目录的第一节；tool 跟着分节走（见下）。
//
// 三栏都能拖：分节栏与「列表加面板」之间的柄在 layout.TriPane 里，列表与面板
// 之间的柄在里面的 SplitPane 里。整棵树只装配一轮，换分节、换工具、改搜索词、
// 开合右栏各自由自己的信号重画那一块——搜索时列表重排，但面板区不动，
// 因为人一边搜一边看的那件工具不该被搜索结果换掉。
func Page(section *string, tool *string, groups []Group, o PageOptions) ui.Element {
	c := ui.Current()
	if section == nil || tool == nil {
		panic("tmaitools: Page needs the section and tool pointers to bind")
	}
	check(groups)
	if *section == "" {
		*section = allSections(groups)[0].ID
	}
	w := o.Words.withDefaults()
	t := ui.Untrack(c.Theme)

	// 三根宽度住在闭包抓住的局部量里：Page 只装配一轮，而 TriPane 与里面的
	// SplitPane 会随右栏开合重画，抓住的数因此活得过分栏那一次重建。
	left, listW, center := o.LeftSize, o.ListSize, o.CenterSize
	if left == nil {
		left = new(float32)
		*left = t.Space(54) // 与 form.SettingsPage 的分类栏同宽，库里只该有一种侧栏
	}
	if listW == nil {
		listW = new(float32)
		*listW = t.Space(52) // 参考实现的 260 DIP：放得下「按位与掩码计算器」这一类名称
	}
	if center == nil {
		center = new(float32) // 留 0，layout.TriPane 首帧按窗口宽与 RightDefault 播种
	}

	// 选中读的是宿主指针，但页面要跟着它重画，所以经 kit.MirrorPtr 镜像成信号，
	// 口径同 form.SettingsPage 的 category：宿主在别处写指针，下一帧这里就跟上。
	pick := kit.MirrorPtr(section)
	chosen := kit.MirrorPtr(tool)
	// 搜索词不是宿主的状态：它是这一页的临时输入，页面拆掉它就没了。
	query := ui.NewSignal("")
	// 右栏开合同理——宿主不关心就自己记一个数，关心的话镜像它那份，
	// 免得白搭一条 16ms 的轮询链在无人的指针上。
	sideOn := ui.NewSignal(false)
	if o.RightOpen != nil {
		sideOn = kit.MirrorPtr(o.RightOpen)
	}

	// 目录换了、指针空着、或宿主从别处选中了一件不在这节的工具：非搜索态把选中
	// 挪到当前分节的第一件，面板区因此从不空着。搜索态不动它——人搜的就是别节那件，
	// 挪走等于把他要的东西换成另一件。写在 Watch 的 apply 里而不是绘制中途，
	// 是因为绘制里改状态会让这一轮与下一轮的读数错开。
	ui.Watch(func() string {
		id := chosen.Get()
		if NormalizeQuery(query.Get()) != "" {
			return id
		}
		sec, _ := sectionByID(groups, pick.Get())
		for _, tl := range sec.Tools {
			if tl.ID == id {
				return id
			}
		}
		if len(sec.Tools) == 0 {
			return id
		}
		return sec.Tools[0].ID
	}, func(id, _ string) {
		if id != "" {
			chosen.Set(id)
		}
	})

	// 清掉搜索词后把左栏挪回选中那件所属的分节：人在搜索结果里点了别节的工具，
	// 回到列表时那一节该亮着，否则看着像「刚点的东西凭空没了」。
	// 用 kit.WhenMoved 而不是 ui.Watch：Watch 在登记那一趟就跑一次 apply，
	// 每轮重装配都会把左栏按当前选中改一遍，宿主刚设的节就被覆盖了。
	kit.WhenMoved(query.Get, func(now, _ string) {
		if NormalizeQuery(now) != "" {
			return
		}
		if sec, ok := sectionOwning(groups, chosen.Peek()); ok && sec.ID != pick.Peek() {
			pick.Set(sec.ID)
		}
	})

	if o.OnPick != nil {
		kit.WhenMoved(chosen.Get, func(id, _ string) {
			if tl, sec, ok := toolByID(groups, id); ok {
				o.OnPick(tl, sec)
			}
		})
	}

	pickSection := func(sec Section) {
		pick.Set(sec.ID)
		if len(sec.Tools) > 0 {
			chosen.Set(sec.Tools[0].ID)
		}
		// 搜索词最后清：清它会触发上面那条「挪回所属分节」，先把这一节与第一件定下，
		// 它再来改就改不动人刚点的那一节了。
		query.Set("")
	}
	pickTool := func(hit Hit) {
		chosen.Set(hit.Tool.ID)
		if hit.Cross {
			// 跨节命中点下去，左栏跟着挪到它那一档：搜索结果会随下一次输入消失，
			// 人留下的该是「这件工具住在哪儿」。
			pick.Set(hit.Section.ID)
		}
	}
	toggleSide := func() {
		open := !sideOn.Peek()
		if open {
			// layout.TriPane 的要求：合上再打开时把中栏宽清回 0，它才会按右栏的
			// 期望宽重新播种，否则右栏会停在工具条那一条的宽度上。
			*center = 0
		}
		sideOn.Set(open)
	}

	root := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
	root.Children(func() {
		// 右栏的开合换了 TriPane 的格子结构（多一栏、柄量的是哪一格都变），
		// 所以整棵三分跟着它重装；左栏与列表的宽度在上头，重装不收它们。
		ui.DynamicOn(sideOn.Get, func(open bool) {
			var rail func()
			if o.Right != nil {
				rail = func() { sideRail(w, open, toggleSide) }
			}
			layout.TriPane(layout.TriPaneOptions{
				Left:       func() { catPane(w, groups, pick, pickSection) },
				LeftSize:   left,
				LeftOpen:   true,
				Center:     func() { centerPane(w, groups, pick, query, chosen, listW, pickTool) },
				CenterSize: center,
				Right:      o.Right,
				RightOpen:  open && o.Right != nil,
				RightRail:  rail,
				RailWidth:  t.Space(13),
			})
		})
	})
	return root
}

// catPane 是左栏：页名、然后是每个大分类一段，段里一行一个分节。
//
// 分类标题只在它真带着分节时画：一个 Group 只写 Tools 时标题与那一行分节名同字，
// 读起来像同一句话被写了两遍——目录允许那种简写（见 Group.sections）。
func catPane(w PageWords, groups []Group, pick *ui.Signal[string], choose func(Section)) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(t.Space(3)),
		s.Background(s.Palette.Text.Alpha(0.035)), s.Padding(theme.InsetCard.Pad())).Children(func() {
		if w.Title != "" {
			ui.Text(w.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)))
		}
		layout.ScrollArea(layout.ScrollAreaOptions{}, func() {
			ui.DynamicOn(pick.Get, func(id string) {
				ui.Column().Key("tmaitools-sections").Style(s.Width(s.Fill), s.Gap(t.Space(3))).
					FocusGroup(ui.Vertical).Label(w.NavLabel).Children(func() {
					for _, g := range groups {
						ui.Column().Key("tmaitools-group-"+g.ID).Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).
							Label(g.Name).Children(func() {
							if len(g.Sections) > 0 {
								ui.Text(g.Name).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
									s.FontWeight(s.Bold), s.FontSize(t.Rem(0.72)), s.TextColor(s.Palette.TextMuted))
							}
							for _, sec := range g.sections() {
								sectionButton(sec, sec.ID == id, func() { choose(sec) })
							}
						})
					}
				})
			})
		}).Style(s.Grow(1), s.MinHeight(0))
	})
}

// centerPane 是中栏那一大格：工具列表与它右边的面板区，中间一根柄。
func centerPane(w PageWords, groups []Group, pick, query, chosen *ui.Signal[string], listW *float32, choose func(Hit)) {
	split := layout.SplitPane(listW,
		func() { listPane(w, groups, pick, query, chosen, choose) },
		func() { mainPane(w, groups, chosen) })
	// 参考实现把列表栏钉在 200 到 420 DIP：窄了工具名整行截断，宽了面板区还没
	// 起步就被挤掉。下限另受内核那条「每格至少 40 DIP」兜底，写再小也不生效。
	split.Limits(ui.SplitLimits{FirstMin: 200, FirstMax: 420}).Key("tmaitools-list-split")
	split.Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))
}

// listPane 是工具列表：抬头一句说明在看什么、搜索框、然后是可点的行。
func listPane(w PageWords, groups []Group, pick, query, chosen *ui.Signal[string], choose func(Hit)) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(t.Space(2)),
		s.Padding(theme.InsetRow.Pad())).Children(func() {
		// 抬头与列表订同一对信号，所以一起包进来：计数、副行与行集必须同源，
		// 分两次订阅就会有一帧报「3 件」而下列出 5 行。
		ui.DynamicOn(query.Get, func(q string) {
			ui.DynamicOn(pick.Get, func(id string) {
				hits := List(groups, id, q)
				searching := NormalizeQuery(q) != ""
				ui.Column().Key("tmaitools-list-head").Style(s.Width(s.Fill), s.Shrink(0),
					s.Gap(t.Space(1.5))).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(2))).
						Children(func() {
							ui.Text(w.ListTitle).Style(s.Grow(1), s.MinWidth(0), s.FontWeight(s.Bold),
								s.SingleLine(true), s.Ellipsis("…"))
							ui.Text(say(w.Count, len(hits))).Style(s.Shrink(0), s.FontSize(t.Rem(0.72)),
								s.TextColor(s.Palette.TextMuted))
						})
					// 搜索框用内核那一只：词是这一页的临时状态，不住在宿主指针里，
					// input.SearchField 反而要为此多养一个 *string（form.SettingsPage 同理）。
					ui.SearchField(query).Placeholder(w.SearchPlaceholder).Label(w.SearchLabel)
					sub := ""
					if searching {
						sub = w.SearchSub
					} else if sec, ok := sectionByID(groups, id); ok {
						sub = sec.Name
					}
					ui.Text(sub).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
						s.FontSize(t.Rem(0.72)), s.TextColor(s.Palette.TextMuted))
				})
				body := layout.ScrollArea(layout.ScrollAreaOptions{Gap: t.Space(0.5)}, func() {
					ui.DynamicOn(chosen.Get, func(sel string) {
						switch {
						case len(hits) > 0:
							ui.Column().Key("tmaitools-tools").Style(s.Width(s.Fill)).
								FocusGroup(ui.Vertical).Label(w.ListTitle).Children(func() {
								for _, hit := range hits {
									toolRow(hit, hit.Tool.ID == sel, func() { choose(hit) })
								}
							})
						case searching:
							// 两种空态说两件事：搜不到是「这个词没有」，本节没有是「这一档还空着」，
							// 合成一句就会让人以为工具被删了。
							feedback.EmptyState("search-x", w.SearchEmpty, "", "")
						default:
							feedback.EmptyState("inbox", w.SectionEmpty, "", "")
						}
					})
				})
				body.Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
			})
		})
	})
}

// mainPane 是面板区：把选中的那件工具的 Build 摆上去。
func mainPane(w PageWords, groups []Group, chosen *ui.Signal[string]) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(s.Fill)).Children(func() {
		ui.DynamicOn(chosen.Get, func(id string) {
			tl, _, ok := toolByID(groups, id)
			if !ok || tl.Build == nil {
				feedback.EmptyState("toolbox", w.MainEmpty, "", "")
				return
			}
			if tl.Fill {
				// Fill 把面板区整个交给工具：外面再套一层滚动条，工具自己的虚拟表
				// 或画布就与它打架，两处都想吃滚轮。
				tl.Build()
				return
			}
			layout.ScrollArea(layout.ScrollAreaOptions{Pad: s.Pad(theme.InsetCard.Pad())}, func() {
				tl.Build()
			}).Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Width(s.Fill))
		})
	})
}

// sideRail 是最右那条工具条：只有开合右栏这一颗。
//
// 条宽取 Page 给的 RailWidth，颗取 t.Space(9)，剩下的都是留白——多塞一颗
// 「关闭」会和它做同一件事，而工具条在栏合着时是唯一还亮着的那一列。
func sideRail(w PageWords, open bool, toggle func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetChip.Pad())).
		Children(func() { railToggle(w, open, toggle) })
}
