package navigation

import (
	"cmp"
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tabLook 仅选择栏的外观。
type tabLook uint8

const (
	lookLine tabLook = iota
	lookBar
	lookCard
	lookSegment
	lookHighlight
)

// tabAxis 设置方向和指示器边缘。
type tabAxis uint8

const (
	axisTop tabAxis = iota
	axisBottom
	axisLeft
	axisRight
)

// tabJust 将制表符与主轴对齐。
type tabJust uint8

const (
	justifyStart tabJust = iota
	justifyCenter
	justifyEnd
	justifyBetween
	justifyAround
	justifyEvenly
	justifyFill
)

// tabFlow 选择一种溢出策略。
type tabFlow uint8

const (
	flowScroll tabFlow = iota
	flowWrap
	flowNone
)

// tabSize 通过主题间距缩放填充。
type tabSize uint8

const (
	sizeMedium tabSize = iota
	sizeSmall
	sizeLarge
)

// tabItem 是一个带有可选内容的选项卡。
type tabItem struct {
	Label    string
	Icon     *ui.SVG
	Badge    string
	Tooltip  string
	Disabled bool
	NoClose  bool
}

// tabWords 保存操作按钮的主机字符串。
type tabWords struct{ Close, Add, More string }

// tabsConfig 保存数据和构建器，而不是元素。
type tabsConfig struct {
	look tabLook
	axis tabAxis
	just tabJust
	flow tabFlow
	size tabSize
	// label 是 tablist; blank leaves it unnamed 的文案。
	label       string
	gap         *float32
	scroll      *ui.ScrollState
	keepBars    bool
	closable    bool
	addable     bool
	addDisabled bool
	addMenu     func(*ui.Menu)
	moreExtra   func(*ui.Menu)
	noSlide     bool
	tabStyle    func(tab ui.Element, index int, selected bool)
	layout      func(root ui.Element)
	tabLayout   func(tab ui.Element, i int)
	prefix      func()
	suffix      func()
	leading     func(i int, size float32)
	trailing    func(i int, size float32)
	menu        func(i int) func(*ui.Menu)
	beforeLeave func(from, to int) bool
	// onChanged、onClosed 和 onAdded 报告用户的操作；在运行一次
	// 查看通过后没有要读取的轮询结果标志，因此外观
	// 将它们的主机回调直接交给引擎。
	onChanged func(selected int)
	onClosed  func(i int)
	onAdded   func()
	words     tabWords
}

// tabsResult 元素存在于一轮构建中。
type tabsResult struct {
	root, list ui.Element
}

// tabsState 跨帧持久存在，而不是元素。影子下标是信号，原生控件绑它；
// scroll 是共享或内部的 ui.ScrollState；其余是上一轮缓存，供揭示所选那一趟用。
type tabsState struct {
	shadow       *ui.Signal[int]
	scroll       *ui.ScrollState
	lastSelected int
	lastCount    int
	lastContent  ui.Rect
	lastAxis     tabAxis
}

// drawTabs 运行TabsBase through a shadow index。
func drawTabs(selected *int, items []tabItem, cfg tabsConfig) tabsResult {
	c := ui.Current()
	if selected == nil {
		panic("navigation: tabs need a selected pointer")
	}
	def(&cfg.words.Close, "Close %s")
	def(&cfg.words.Add, "Add tab")
	def(&cfg.words.More, "More tabs")
	*selected = tabClampIndex(*selected, len(items))
	root := ui.Row().Style(style.NoShrink(true), style.MinWidth(0), style.MinHeight(0), style.Align(style.Center))
	if cfg.axis.vertical() {
		root.Style(style.Direction(style.Vertical))
	}
	root.Style(style.Gap(ui.Untrack(c.Theme).Space(1)))
	if cfg.layout != nil {
		cfg.layout(root)
	}
	s := &tabsState{shadow: ui.NewSignal(*selected), lastSelected: -1, lastCount: -1}
	if cfg.scroll != nil {
		s.scroll = cfg.scroll
	} else {
		s.scroll = ui.NewScrollState()
	}
	res := tabsResult{root: root}
	var view ui.Element
	tabs := make([]ui.Element, len(items))
	// One cue and one 宿主回调 per switch taken, and a veto honoured: a click。
	// on a 标签, an 箭头 key through TabsBase and a pick out of the 溢出。
	// menu
	// all move the shadow signal, so they land in this one branch and 标签条s。
	// 构建 on the 引擎 need not each remember to add it。
	//
	// kit.WhenMoved 而不是 ui.Watch：影子位是按宿主的 selected 播种的，装配那一趟它俩相等，
	// 今天靠「to == *selected」恰好挡得住；比上一趟是不靠这个巧合——换种子、加档位都可能
	// 让装配那一趟看起来像刚切了一次页签，而那一声与那一次 onChanged 都没人做过。
	kit.WhenMoved(s.shadow.Get, func(to, _ int) {
		if to == *selected {
			return
		}
		if to < 0 || to >= len(items) || items[to].Disabled {
			s.shadow.Set(*selected)
			return
		}
		if cfg.beforeLeave != nil && !cfg.beforeLeave(*selected, to) {
			// Revert to the 已提交索引. The guard above (to == *selected)。
			// 说明：ends the ping-pong this Set would otherwise start with TabsBase。
			s.shadow.Set(*selected)
			if *selected >= 0 && *selected < len(tabs) {
				tabs[*selected].Focus()
			}
			return
		}
		*selected = to
		sound.Play(sound.Select)
		if cfg.onChanged != nil {
			cfg.onChanged(to)
		}
	})
	root.Children(func() {
		tabBuildSlot("prefix", cfg.prefix)
		view = tabViewport(s, cfg)
		view.Children(func() {
			parts := ui.TabsBase(s.shadow)
			res.list = parts.List.Key("list")
			// 标签条 names itself here, not in each facade: a host drawing。
			// TabBar directly gets the same 可访问 tablist as the named。
			// bars, and a blank label leaves the 列表 unnamed。
			if cfg.label != "" {
				res.list.Label(cfg.label)
			}
			tabConfigureList(res.list, view.LayoutBounds(), cfg)
			res.list.Children(func() {
				for i, item := range items {
					tab := parts.Tab().Label(item.Label).Disabled(item.Disabled).Key(i)
					tabs[i] = tab
					// OnHover 只有一个槽位：悬停信号在这里接一次，抬色与关闭叉叉
					// 共用；各接各的会把先接的那份顶掉。
					hot := wireHover(tab)
					tabConfigureItem(tab, i, cfg)
					if cfg.menu != nil {
						tab.ContextMenu(cfg.menu(i))
					}
					tab.Tooltip(cmp.Or(item.Tooltip, item.Label))
					var closeSlot ui.Element
					tab.Children(func() {
						tabBuildContent(item, i, cfg)
						if cfg.closable && !item.NoClose {
							size := tabOperationSize(cfg)
							closeSlot = ui.Box().Key("close-slot").Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
						}
					})
					if cfg.closable && !item.NoClose {
						// RoleTab 是leaf; the button stays a sibling。
						button := ui.ButtonBase().Key(fmt.Sprintf("close-%d", i)).Disabled(item.Disabled)
						tabOperation(button, tabCloseSym, fmt.Sprintf(cfg.words.Close, item.Label), cfg)
						// 叉叉只在指针落在标签或按钮上（或键盘聚焦）时浮现：槽位常驻，
						// 标签宽度不随悬停跳动；透明不挡点击，无障碍名字也一直在。
						btnHot := wireHover(button)
						button.Style(style.Opacity(func() float32 {
							if hot.Get() || btnHot.Get() {
								return 1
							}
							return 0
						}), style.Focused(style.Opacity(1)), ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Snappy}))
						tabPlaceClose(button, closeSlot, res.list, s.scroll)
						button.OnClick(func() {
							if cfg.onClosed != nil {
								cfg.onClosed(i)
							}
						})
						tab.OnShortcut(0, ui.KeyDelete, func() {
							if !item.Disabled && cfg.onClosed != nil {
								cfg.onClosed(i)
							}
						})
					}
					tabPaintItem(tab, i, s, cfg, hot)
				}
			})
			tabReserveOverflow(res.list, tabs, cfg)
			if len(tabs) > 0 {
				tabPaintEdge(res.list, tabs, s, cfg)
			}
		})
		if cfg.addable {
			button := ui.ButtonBase().Key("add").Disabled(cfg.addDisabled)
			tabOperation(button, tabAddSym, cfg.words.Add, cfg)
			if cfg.addMenu != nil {
				// 宿主给了菜单，「+」就是菜单触发器（RoleMenuButton），不再直加。
				button.PopoverMenuButton(cfg.addMenu)
			} else {
				button.OnClick(func() {
					if cfg.onAdded != nil {
						cfg.onAdded()
					}
				})
			}
		}
		if cfg.flow == flowScroll {
			tabBuildMore(s, items, cfg)
		}
		if cfg.compactAdd() && cfg.suffix != nil {
			ui.Spacer().Key("after-actions").Style(style.MinWidth(0), style.MinHeight(0))
		}
		tabBuildSlot("suffix", cfg.suffix)
	})
	tabUpdateViewport(s, view, res.list, tabs, cfg)
	return res
}

// tabClampIndex 保持-1 for an empty list。
func tabClampIndex(i, n int) int {
	if n == 0 {
		return -1
	}
	return max(0, min(i, n-1))
}

// vertical 报告a top-to-bottom axis。
func (a tabAxis) vertical() bool { return a == axisLeft || a == axisRight }

// compactAdd 保持the add button after tabs。
func (cfg tabsConfig) compactAdd() bool {
	return cfg.addable && cfg.just == justifyStart && cfg.tabLayout == nil && cfg.flow != flowWrap
}

// tabBuildSlot 提供each bar slot stable identity。
func tabBuildSlot(key string, build func()) {
	c := ui.Current()
	if build == nil {
		return
	}
	ui.Row().Key(key).Style(style.NoShrink(true), style.AlignSelf(style.Center), style.Gap(ui.Untrack(c.Theme).Space(1))).Children(func() { build() })
}

// tabConfigureList 分离axis limits from content。
func tabConfigureList(list ui.Element, room ui.Rect, cfg tabsConfig) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	gap := t.Space(1)
	if cfg.gap != nil {
		gap = max(0, *cfg.gap)
	}
	list.Style(style.Gap(gap)).Style(style.Align(style.Stretch)).Style(style.MinWidth(0)).Style(style.MinHeight(0))
	if cfg.axis.vertical() {
		list.Style(style.Direction(style.Vertical)).FocusGroup(ui.Vertical).Style(style.Width(style.Fill))
		if cfg.just == justifyFill || cfg.tabLayout != nil || cfg.flow == flowWrap {
			list.Style(style.Height(style.Percent(100)))
		} else if !cfg.compactAdd() {
			list.Style(style.MinHeight(style.Percent(100)))
		}
	} else {
		if cfg.just == justifyFill || cfg.tabLayout != nil || cfg.flow == flowWrap {
			list.Style(style.Width(style.Percent(100)))
		} else if !cfg.compactAdd() {
			list.Style(style.MinWidth(style.Percent(100)))
		}
	}
	if cfg.flow == flowScroll && !cfg.compactAdd() {
		if cfg.axis.vertical() && room.H > 0 {
			if cfg.just == justifyFill || cfg.tabLayout != nil {
				list.Style(style.Height(room.H))
			} else {
				list.Style(style.MinHeight(room.H))
			}
		} else if !cfg.axis.vertical() && room.W > 0 {
			if cfg.just == justifyFill || cfg.tabLayout != nil {
				list.Style(style.Width(room.W))
			} else {
				list.Style(style.MinWidth(room.W))
			}
		}
	}
	align := []style.Alignment{style.Start, style.Center, style.End, style.SpaceBetween, style.SpaceAround, style.SpaceEvenly}
	if int(cfg.just) < len(align) {
		list.Style(style.Justify(align[cfg.just]))
	}
	if cfg.flow == flowWrap {
		list.Style(style.Wrap(true))
	}
	if cfg.look == lookSegment {
		list.Style(style.Padding(t.Space(.5))).Style(style.Radius(t.Radius)).Style(style.Background(style.Palette.Text.Alpha(.06)))
	}
}

// tabConfigureItem 预设flex before overrides。
func tabConfigureItem(tab ui.Element, i int, cfg tabsConfig) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	scale := cfg.scale()
	tab.Style(style.Padding(t.Space(1.5)*scale, t.Space(3)*scale)).Style(style.Gap(t.Space(1.5))).Style(style.Radius(t.Radius)).Style(style.Shrink(0)).Style(style.Align(style.Center)).Style(style.Justify(style.Center))
	if cfg.just == justifyFill {
		tab.Style(style.Grow(1)).Style(style.Basis(0)).Style(style.Shrink(1)).Style(style.MinWidth(0)).Style(style.MinHeight(0))
	}
	if cfg.tabLayout != nil {
		cfg.tabLayout(tab, i)
	}
}

// tabBuildContent 绘制icon, label and badge。
func tabBuildContent(item tabItem, i int, cfg tabsConfig) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	size := t.Space(3.5) * cfg.scale()
	if cfg.leading != nil {
		ui.Row().Key("leading").Style(style.NoShrink(true)).Children(func() { cfg.leading(i, size) })
	} else if item.Icon != nil {
		ui.Icon(item.Icon).Key("icon").Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
	}
	text := ui.Text(item.Label).Key("label").Style(style.FontSize(size), style.SingleLine(true))
	if cfg.just == justifyFill || cfg.tabLayout != nil {
		text.Style(style.Grow(1)).Style(style.MinWidth(0))
	} else {
		text.Style(style.Shrink(0))
	}
	if cfg.trailing != nil {
		ui.Row().Key("trailing").Style(style.NoShrink(true)).Children(func() { cfg.trailing(i, size) })
	} else if item.Badge != "" {
		ui.Text(item.Badge).Key("badge").Style(style.NoShrink(true), style.FontSize(size*.85), style.Padding(0, t.Space(1)), style.Radius(t.Radius), style.Background(style.Palette.
			Text.Alpha(.08)))
	}
}

// tabBuildMore 列出全部标签供溢出时跳转，宿主还能在末尾追加自己的条目。
// 视图只装配一轮，挂载那趟还没有布局、MaxX 是 0：按钮必须始终建出来，
// 显隐交给读滚动范围的反应式 Hidden，窗口拉窄的那一帧它才真的出现。
// 条目跟着影子信号打勾，选中走 drawTabs 里同一条 Watch，揭示、提示音与
// 宿主回调因此都不用在这里再记一遍。
func tabBuildMore(s *tabsState, items []tabItem, cfg tabsConfig) {
	button := ui.ButtonBase().Key("more")
	tabOperation(button, tabMoreSym, cfg.words.More, cfg)
	button.PopoverMenuButton(func(m *ui.Menu) {
		at := s.shadow.Get()
		for i, item := range items {
			m.Item(item.Label).Checked(at == i).Disabled(item.Disabled).OnClick(func() {
				if !item.Disabled {
					s.shadow.Set(i)
				}
			})
		}
		if cfg.moreExtra != nil {
			m.Separator()
			cfg.moreExtra(m)
		}
	})
	track := tabScrollState(s, cfg)
	button.Hidden(func() bool {
		if cfg.axis.vertical() {
			return track.MaxY() <= .5
		}
		return track.MaxX() <= .5
	})
}
