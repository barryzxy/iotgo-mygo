package navigation

import (
	"cmp"
	"fmt"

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

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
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

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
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
func drawTabs(selected *int, items []tabItem, cfg tabsConfig) tabsResult {
	c := ui.Current()
	if selected == nil {
		panic("navigation: tabs need a selected pointer")
	}
	def(&cfg.words.Close, "Close %s")
	def(&cfg.words.Add, "Add tab")
	def(&cfg.words.More, "More tabs")
	*selected = tabClampIndex(*selected, len(items))
	before := *selected
	root := ui.Row().Style(style.NoShrink(true), style.MinWidth(0), style.MinHeight(0), style.Align(style.Center))
	if cfg.axis.vertical() {
		// TODO(mygo 1.0): .Column is an attribute now: put s.Column(…) in the element's Style, given a signal or a function of the state
		root.Style(style.Direction(style.Vertical))
	}
	// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
	root.Style(style.Gap(c.Theme().Space(1)))
	if cfg.layout != nil {
		cfg.layout(root)
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	s := ui.Local(root, "tabs-state", func() tabsState { return tabsState{lastSelected: -1, lastCount: -1} })
	s.shadow = before
	res := tabsResult{root: root, closed: -1}
	var view ui.Element
	tabs := make([]ui.Element, len(items))
	root.Children(func() {
		tabBuildSlot("prefix", cfg.prefix)
		view = tabViewport(s, cfg)
		view.Children(func() {
			// TODO(mygo 1.0): ui.TabsBase takes a signal in 1.0, not a pointer: keep s.shadow in a *ui.Signal and pass it
			parts := ui.TabsBase(&s.shadow).Key("list")
			res.list = parts.List
			// The bar names itself here, not in each facade: a host drawing
			// TabBar directly gets the same accessible tablist as the named
			// bars, and a blank label leaves the list unnamed.
			if cfg.label != "" {
				res.list.Label(cfg.label)
			}
			tabConfigureList(parts.List, view.LayoutBounds(), cfg)
			parts.List.Children(func() {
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
						tabPlaceClose(button, closeSlot, parts.List)
						// TODO(mygo 1.0): this handler changes res.closed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						button.OnClick(func() {
							res.closed = i
						})
					}
					if cfg.closable && !item.NoClose && !item.Disabled && tab.Focused() && tab.Shortcut(0, ui.KeyDelete) {
						res.closed = i
					}
				}
			})
			tabReserveOverflow(parts.List, tabs, cfg)
		})
		if cfg.addable {
			button := ui.ButtonBase().Key("add").Disabled(cfg.addDisabled)
			tabOperation(button, tabAddSym, cfg.words.Add, cfg)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			res.added = button.Clicked()
		}
		if cfg.flow == flowScroll && tabOverflowing(s, cfg) {
			tabBuildMore(s, items, cfg)
		} else {
			s.menuOpen = false
		}
		if cfg.compactAdd() && cfg.suffix != nil {
			ui.Spacer().Key("after-actions").Style(style.MinWidth(0), style.MinHeight(0))
		}
		tabBuildSlot("suffix", cfg.suffix)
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
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}
	s.shadow = *selected
	for i, tab := range tabs {
		tab.Checked(i == *selected)
		tabPaintItem(tab, i == *selected, cfg)
		if cfg.tabStyle != nil {
			cfg.tabStyle(tab, i, i == *selected)
		}
	}
	if *selected >= 0 {
		tabPaintEdge(res.list, tabs[*selected], cfg)
	}
	tabUpdateViewport(s, view, res.list, tabs, *selected, cfg)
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
func tabBuildSlot(key string, build func(*ui.Context)) {
	c := ui.Current()
	if build == nil {
		return
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Key(key).Style(style.NoShrink(true), style.AlignSelf(style.Center), style.Gap(c.Theme().Space(1))).Children(func() { build() })
}

// tabConfigureList separates axis limits from content.
func tabConfigureList(list ui.Element, room ui.Rect, cfg tabsConfig) {
	c := ui.Current()
	t := c.Theme()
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
		list.Wrap()
	}
	if cfg.look == lookSegment {
		list.Style(style.Padding(t.Space(.5))).Style(style.Radius(t.Radius)).Style(style.Background(style.Palette.Text.Alpha(.06)))
	}
}

// tabConfigureItem presets flex before overrides.
func tabConfigureItem(tab ui.Element, i int, cfg tabsConfig) {
	c := ui.Current()
	t := c.Theme()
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
	t := c.Theme()
	size := t.Space(3.5) * cfg.scale()
	if cfg.leading != nil {
		ui.Row().Key("leading").Style(style.NoShrink(true)).Children(func() { cfg.leading(i, size) })
	} else if item.Icon != nil {
		ui.Icon(item.Icon).Key("icon").Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
	}
	// TODO(mygo 1.0): .FontSize(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	text := ui.Text(item.Label).Key("label").Style(style.FontSize(size), style.SingleLine(true))
	if cfg.just == justifyFill || cfg.tabLayout != nil {
		// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		text.Style(style.Grow(1)).Style(style.MinWidth(0))
	} else {
		// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
		text.Style(style.Shrink(0))
	}
	if cfg.trailing != nil {
		ui.Row().Key("trailing").Style(style.NoShrink(true)).Children(func() { cfg.trailing(i, size) })
	} else if item.Badge != "" {
		// TODO(mygo 1.0): .FontSize(size * .85) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(item.Badge).Key("badge").Style(style.NoShrink(true), style.FontSize(size*.85), style.Padding(0, t.Space(1)), style.Radius(t.Radius), style.Background(style.Palette.
			Text.Alpha(.08)))
	}
}

// tabBuildMore keeps native menu keyboard semantics.
func tabBuildMore(s *tabsState, items []tabItem, cfg tabsConfig) {
	c := ui.Current()
	// TODO(mygo 1.0): ui.MenuBase takes a signal in 1.0, not a pointer: keep s.menuOpen in a *ui.Signal and pass it
	m := ui.MenuBase(&s.menuOpen).Key("more")
	tabOperation(m.Trigger, tabMoreSym, cfg.words.More, cfg)
	m.Popup(func(panel ui.Element) {
		t := c.Theme()
		panel.Style(style.Padding(t.Space(1))).Style(style.Radius(t.Radius)).Style(style.Background(style.Palette.Surface)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		ui.ScrollView().Key("menu-scroll").Style(style.MaxHeight(320), style.MinWidth(160)).Children(func() {
			for i, item := range items {
				entry := m.CheckItem(s.shadow == i).Disabled(item.Disabled).
					Label(fmt.Sprintf("%s: %s", cfg.words.More, item.Label)).Style(style.Padding(t.Space(1.5), t.Space(2))).Style(style.Radius(t.Radius)).Key(i)
				if entry.Highlighted() {
					entry.Style(style.Background(style.Palette.Text.Alpha(.08)))
				}
				entry.Children(func() {
					mark := ""
					if s.shadow == i {
						mark = "✓"
					}
					// TODO(mygo 1.0): .Width(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(mark).Style(style.Width(t.Space(4)), style.NoShrink(true))
					ui.Text(item.Label).Style(style.SingleLine(true))
				})
				entry.OnClick(func() {
					if !item.Disabled {
						s.shadow = i
					}
				})
			}
		})
	})
}
