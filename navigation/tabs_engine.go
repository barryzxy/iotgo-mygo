package navigation

import (
	"cmp"
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tabLook picks a bar's appearance only.
type tabLook uint8

const (
	lookLine tabLook = iota
	lookBar
	lookCard
	lookSegment
	lookHighlight
)

// tabAxis sets orientation and indicator edge.
type tabAxis uint8

const (
	axisTop tabAxis = iota
	axisBottom
	axisLeft
	axisRight
)

// tabJust aligns tabs across the main axis.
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

// tabFlow picks one overflow policy.
type tabFlow uint8

const (
	flowScroll tabFlow = iota
	flowWrap
	flowNone
)

// tabSize scales padding through theme spacing.
type tabSize uint8

const (
	sizeMedium tabSize = iota
	sizeSmall
	sizeLarge
)

// tabItem is one tab with optional content.
type tabItem struct {
	Label    string
	Icon     *ui.SVG
	Badge    string
	Tooltip  string
	Disabled bool
	NoClose  bool
}

// tabWords holds host strings for operation buttons.
type tabWords struct{ Close, Add, More string }

// tabsConfig holds data and builders, never elements.
type tabsConfig struct {
	look tabLook
	axis tabAxis
	just tabJust
	flow tabFlow
	size tabSize
	// label names the tablist; blank leaves it unnamed.
	label       string
	gap         *float32
	scroll      *ui.ScrollState
	keepBars    bool
	closable    bool
	addable     bool
	addDisabled bool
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
	// onChanged, onClosed and onAdded report the user's actions; in the run-once
	// view there is no polled result flag to read after the pass, so the facades
	// hand their host callbacks straight to the engine.
	onChanged func(selected int)
	onClosed  func(i int)
	onAdded   func()
	words     tabWords
}

// tabsResult elements live one build round.
type tabsResult struct {
	root, list ui.Element
}

// tabsState persists across frames, never an element. The shadow index and the
// menu open flag are signals so the native widgets bind to them; the scroll
// is a
// shared or internal ui.ScrollState; the rest are last-round caches for the
// reveal-on-select pass.
type tabsState struct {
	shadow       *ui.Signal[int]
	menuOpen     *ui.Signal[bool]
	scroll       *ui.ScrollState
	lastSelected int
	lastCount    int
	lastContent  ui.Rect
	lastAxis     tabAxis
	lastWidth    float32
	lastHeight   float32
	warm         bool
}

// drawTabs runs TabsBase through a shadow index.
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
	s := &tabsState{shadow: ui.NewSignal(*selected), menuOpen: ui.NewSignal(false), lastSelected: -1, lastCount: -1}
	if cfg.scroll != nil {
		s.scroll = cfg.scroll
	} else {
		s.scroll = ui.NewScrollState()
	}
	res := tabsResult{root: root}
	var view ui.Element
	tabs := make([]ui.Element, len(items))
	// One cue and one host callback per switch taken, and a veto honoured: a click
	// on a tab, an arrow key through TabsBase and a pick out of the overflow
	// menu
	// all move the shadow signal, so they land in this one branch and the bars
	// built on the engine need not each remember to add it.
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
			// Revert to the committed index. The guard above (to == *selected)
			// ends the ping-pong this Set would otherwise start with TabsBase.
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
			// The bar names itself here, not in each facade: a host drawing
			// TabBar directly gets the same accessible tablist as the named
			// bars, and a blank label leaves the list unnamed.
			if cfg.label != "" {
				res.list.Label(cfg.label)
			}
			tabConfigureList(res.list, view.LayoutBounds(), cfg)
			res.list.Children(func() {
				for i, item := range items {
					tab := parts.Tab().Label(item.Label).Disabled(item.Disabled).Key(i)
					tabs[i] = tab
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
						// RoleTab is a leaf; the button stays a sibling.
						button := ui.ButtonBase().Key(fmt.Sprintf("close-%d", i)).Disabled(item.Disabled)
						tabOperation(button, tabCloseSym, fmt.Sprintf(cfg.words.Close, item.Label), cfg)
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
					tabPaintItem(tab, i, s, cfg)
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
			button.OnClick(func() {
				if cfg.onAdded != nil {
					cfg.onAdded()
				}
			})
		}
		if cfg.flow == flowScroll && tabOverflowing(s, cfg) {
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

// tabClampIndex keeps -1 for an empty list.
func tabClampIndex(i, n int) int {
	if n == 0 {
		return -1
	}
	return max(0, min(i, n-1))
}

// vertical reports a top-to-bottom axis.
func (a tabAxis) vertical() bool { return a == axisLeft || a == axisRight }

// compactAdd keeps the add button after tabs.
func (cfg tabsConfig) compactAdd() bool {
	return cfg.addable && cfg.just == justifyStart && cfg.tabLayout == nil && cfg.flow != flowWrap
}

// tabBuildSlot gives each bar slot stable identity.
func tabBuildSlot(key string, build func()) {
	c := ui.Current()
	if build == nil {
		return
	}
	ui.Row().Key(key).Style(style.NoShrink(true), style.AlignSelf(style.Center), style.Gap(ui.Untrack(c.Theme).Space(1))).Children(func() { build() })
}

// tabConfigureList separates axis limits from content.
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

// tabConfigureItem presets flex before overrides.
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

// tabBuildContent draws icon, label and badge.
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

// tabBuildMore keeps native menu keyboard semantics. The check on each entry
// follows the shadow signal, and picking one moves the shadow, so the reveal,
// the sound and the host callback all run through the same Watch in drawTabs.
func tabBuildMore(s *tabsState, items []tabItem, cfg tabsConfig) {
	c := ui.Current()
	m := ui.MenuBase(s.menuOpen)
	tabOperation(m.Trigger.Key("more"), tabMoreSym, cfg.words.More, cfg)
	m.Popup(func(panel ui.Element) {
		t := ui.Untrack(c.Theme)
		panel.Style(style.Padding(t.Space(1))).Style(style.Radius(t.Radius)).Style(style.Background(style.Palette.Surface)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		ui.ScrollView().Key("menu-scroll").Style(style.MaxHeight(320), style.MinWidth(160)).Children(func() {
			for i, item := range items {
				checked := ui.NewSignal(s.shadow.Peek() == i)
				ui.Watch(func() bool { return s.shadow.Get() == i }, func(v, _ bool) { checked.Set(v) })
				entry := m.CheckItem(checked).Disabled(item.Disabled).
					Label(fmt.Sprintf("%s: %s", cfg.words.More, item.Label)).Style(style.Padding(t.Space(1.5), t.Space(2))).Style(style.Radius(t.Radius)).Key(i)
				entry.Children(func() {
					ui.Text("✓").Style(style.Width(t.Space(4)), style.NoShrink(true), style.Opacity(func() float32 {
						if s.shadow.Get() == i {
							return 1
						}
						return 0
					}))
					ui.Text(item.Label).Style(style.SingleLine(true))
				})
				entry.OnClick(func() {
					if !item.Disabled {
						s.shadow.Set(i)
					}
				})
			}
		})
	})
}
