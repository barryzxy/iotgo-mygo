package navigation

import (
	"cmp"
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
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
	prefix      func(c *ui.Context)
	suffix      func(c *ui.Context)
	leading     func(c *ui.Context, i int, size float32)
	trailing    func(c *ui.Context, i int, size float32)
	menu        func(i int) func(*ui.Menu)
	beforeLeave func(from, to int) bool
	words       tabWords
}

// tabsResult elements live one build round.
type tabsResult struct {
	root, list ui.Element
	changed    bool
	closed     int
	added      bool
}

// tabsState persists across frames, never an element.
type tabsState struct {
	shadow       int
	menuOpen     bool
	scroll       ui.ScrollState
	lastSelected int
	lastCount    int
	lastContent  ui.Rect
	lastAxis     tabAxis
	lastWidth    float32
	lastHeight   float32
	warm         bool
}

// drawTabs runs TabsBase through a shadow index.
func drawTabs(c *ui.Context, selected *int, items []tabItem, cfg tabsConfig) tabsResult {
	if selected == nil {
		panic("navigation: tabs need a selected pointer")
	}
	def(&cfg.words.Close, "Close %s")
	def(&cfg.words.Add, "Add tab")
	def(&cfg.words.More, "More tabs")
	*selected = tabClampIndex(*selected, len(items))
	before := *selected
	root := ui.Row(c).Shrink(0).MinWidth(0).MinHeight(0).AlignItems(ui.Center)
	if cfg.axis.vertical() {
		root.Column()
	}
	root.Gap(c.Theme().Space(1))
	if cfg.layout != nil {
		cfg.layout(root)
	}
	s := ui.Local(root, "tabs-state", func() tabsState { return tabsState{lastSelected: -1, lastCount: -1} })
	s.shadow = before
	res := tabsResult{root: root, closed: -1}
	var view ui.Element
	tabs := make([]ui.Element, len(items))
	root.Children(func() {
		tabBuildSlot(c, "prefix", cfg.prefix)
		view = tabViewport(c, s, cfg)
		view.Children(func() {
			parts := ui.TabsBase(c.Key("list"), &s.shadow, len(items))
			res.list = parts.List
			// The bar names itself here, not in each facade: a host drawing
			// TabBar directly gets the same accessible tablist as the named
			// bars, and a blank label leaves the list unnamed.
			if cfg.label != "" {
				res.list.Label(cfg.label)
			}
			tabConfigureList(c, parts.List, view.LayoutBounds(), cfg)
			parts.List.Children(func() {
				for i, item := range items {
					c.Key(i)
					tab := parts.Tab(i).Label(item.Label).Disabled(item.Disabled)
					tabs[i] = tab
					tabConfigureItem(c, tab, i, cfg)
					if cfg.menu != nil {
						tab.ContextMenu(cfg.menu(i))
					}
					tab.Tooltip(cmp.Or(item.Tooltip, item.Label))
					var closeSlot ui.Element
					tab.Children(func() {
						tabBuildContent(c, item, i, cfg)
						if cfg.closable && !item.NoClose {
							size := tabOperationSize(c, cfg)
							closeSlot = ui.Box(c.Key("close-slot")).Size(size, size).Shrink(0)
						}
					})
					if cfg.closable && !item.NoClose {
						// RoleTab is a leaf; the button stays a sibling.
						button := ui.ButtonBase(c.Key(fmt.Sprintf("close-%d", i))).Disabled(item.Disabled)
						tabOperation(c, button, tabCloseSym, fmt.Sprintf(cfg.words.Close, item.Label), cfg)
						tabPlaceClose(c, button, closeSlot, parts.List)
						if button.Clicked() {
							res.closed = i
						}
					}
					if cfg.closable && !item.NoClose && !item.Disabled && tab.Focused() && tab.Shortcut(0, ui.KeyDelete) {
						res.closed = i
					}
				}
			})
			tabReserveOverflow(c, parts.List, tabs, cfg)
		})
		if cfg.addable {
			button := ui.ButtonBase(c.Key("add")).Disabled(cfg.addDisabled)
			tabOperation(c, button, tabAddSym, cfg.words.Add, cfg)
			res.added = button.Clicked()
		}
		if cfg.flow == flowScroll && tabOverflowing(s, cfg) {
			tabBuildMore(c, s, items, cfg)
		} else {
			s.menuOpen = false
		}
		if cfg.compactAdd() && cfg.suffix != nil {
			ui.Spacer(c.Key("after-actions")).MinWidth(0).MinHeight(0)
		}
		tabBuildSlot(c, "suffix", cfg.suffix)
	})
	if res.closed >= 0 {
		// A close never changes the selection.
		s.shadow = before
	}
	if s.shadow != before && s.shadow >= 0 && s.shadow < len(items) && !items[s.shadow].Disabled {
		if cfg.beforeLeave == nil || cfg.beforeLeave(before, s.shadow) {
			*selected = s.shadow
			res.changed = true
			// One cue per switch taken, played where the switch is taken.
			// A click on a tab, an arrow key through TabsBase and a pick
			// out of the overflow menu all land in this one branch, so the
			// bars built on the engine need not each remember to add it -
			// and a host calling TabBar directly is not left silent.
			sound.Play(sound.Select)
		} else if before >= 0 {
			// Return focus when a switch is rejected.
			tabs[before].Focus()
		}
		c.Invalidate()
	}
	s.shadow = *selected
	for i, tab := range tabs {
		tab.Checked(i == *selected)
		tabPaintItem(c, tab, i == *selected, cfg)
		if cfg.tabStyle != nil {
			cfg.tabStyle(tab, i, i == *selected)
		}
	}
	if *selected >= 0 {
		tabPaintEdge(c, res.list, tabs[*selected], cfg)
	}
	tabUpdateViewport(c, s, view, res.list, tabs, *selected, cfg)
	// One changed mark for whatever the user did to the bar, so a host
	// polling the root reads the same events the callbacks report.
	if res.changed || res.closed >= 0 || res.added {
		root.SetChanged()
	}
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
func tabBuildSlot(c *ui.Context, key string, build func(*ui.Context)) {
	if build == nil {
		return
	}
	ui.Row(c.Key(key)).Shrink(0).AlignSelf(ui.Center).Gap(c.Theme().Space(1)).Children(func() { build(c) })
}

// tabConfigureList separates axis limits from content.
func tabConfigureList(c *ui.Context, list ui.Element, room ui.Rect, cfg tabsConfig) {
	t := c.Theme()
	gap := t.Space(1)
	if cfg.gap != nil {
		gap = max(0, *cfg.gap)
	}
	list.Gap(gap).AlignItems(ui.Stretch).MinWidth(0).MinHeight(0)
	if cfg.axis.vertical() {
		list.Column().FocusGroup(ui.Vertical).FillWidth()
		if cfg.just == justifyFill || cfg.tabLayout != nil || cfg.flow == flowWrap {
			list.HeightPercent(100)
		} else if !cfg.compactAdd() {
			list.MinHeightPercent(100)
		}
	} else {
		if cfg.just == justifyFill || cfg.tabLayout != nil || cfg.flow == flowWrap {
			list.WidthPercent(100)
		} else if !cfg.compactAdd() {
			list.MinWidthPercent(100)
		}
	}
	if cfg.flow == flowScroll && !cfg.compactAdd() {
		if cfg.axis.vertical() && room.H > 0 {
			if cfg.just == justifyFill || cfg.tabLayout != nil {
				list.Height(room.H)
			} else {
				list.MinHeight(room.H)
			}
		} else if !cfg.axis.vertical() && room.W > 0 {
			if cfg.just == justifyFill || cfg.tabLayout != nil {
				list.Width(room.W)
			} else {
				list.MinWidth(room.W)
			}
		}
	}
	align := []ui.Align{ui.Start, ui.Center, ui.End, ui.SpaceBetween, ui.SpaceAround, ui.SpaceEvenly}
	if int(cfg.just) < len(align) {
		list.Justify(align[cfg.just])
	}
	if cfg.flow == flowWrap {
		list.Wrap()
	}
	if cfg.look == lookSegment {
		list.Padding(t.Space(.5)).Radius(t.Radius).Background(t.Text.Alpha(.06))
	}
}

// tabConfigureItem presets flex before overrides.
func tabConfigureItem(c *ui.Context, tab ui.Element, i int, cfg tabsConfig) {
	t := c.Theme()
	scale := cfg.scale()
	tab.Padding(t.Space(1.5)*scale, t.Space(3)*scale).Gap(t.Space(1.5)).Radius(t.Radius).
		Shrink(0).AlignItems(ui.Center).Justify(ui.Center)
	if cfg.just == justifyFill {
		tab.Grow(1).Basis(0).Shrink(1).MinWidth(0).MinHeight(0)
	}
	if cfg.tabLayout != nil {
		cfg.tabLayout(tab, i)
	}
}

// tabBuildContent draws icon, label and badge.
func tabBuildContent(c *ui.Context, item tabItem, i int, cfg tabsConfig) {
	t := c.Theme()
	size := t.Space(3.5) * cfg.scale()
	if cfg.leading != nil {
		ui.Row(c.Key("leading")).Shrink(0).Children(func() { cfg.leading(c, i, size) })
	} else if item.Icon != nil {
		ui.Icon(c.Key("icon"), item.Icon).Size(size, size).Shrink(0)
	}
	text := ui.Text(c.Key("label"), item.Label).FontSize(size).SingleLine()
	if cfg.just == justifyFill || cfg.tabLayout != nil {
		text.Grow(1).MinWidth(0)
	} else {
		text.Shrink(0)
	}
	if cfg.trailing != nil {
		ui.Row(c.Key("trailing")).Shrink(0).Children(func() { cfg.trailing(c, i, size) })
	} else if item.Badge != "" {
		ui.Text(c.Key("badge"), item.Badge).Shrink(0).FontSize(size*.85).
			Padding(0, t.Space(1)).Radius(t.Radius).Background(t.Text.Alpha(.08))
	}
}

// tabBuildMore keeps native menu keyboard semantics.
func tabBuildMore(c *ui.Context, s *tabsState, items []tabItem, cfg tabsConfig) {
	m := ui.MenuBase(c.Key("more"), &s.menuOpen)
	tabOperation(c, m.Trigger, tabMoreSym, cfg.words.More, cfg)
	m.Popup(func(panel ui.Element) {
		t := c.Theme()
		panel.Padding(t.Space(1)).Radius(t.Radius).Background(t.Surface).Border(1, t.Border)
		ui.Scroll(c.Key("menu-scroll")).MaxHeight(320).MinWidth(160).Children(func() {
			for i, item := range items {
				c.Key(i)
				entry := m.CheckItem(s.shadow == i).Disabled(item.Disabled).
					Label(fmt.Sprintf("%s: %s", cfg.words.More, item.Label)).
					Padding(t.Space(1.5), t.Space(2)).Radius(t.Radius)
				if entry.Highlighted() {
					entry.Background(t.Text.Alpha(.08))
				}
				entry.Children(func() {
					mark := ""
					if s.shadow == i {
						mark = "✓"
					}
					ui.Text(c, mark).Width(t.Space(4)).Shrink(0)
					ui.Text(c, item.Label).SingleLine()
				})
				if entry.Clicked() && !item.Disabled {
					s.shadow = i
				}
			}
		})
	})
}
