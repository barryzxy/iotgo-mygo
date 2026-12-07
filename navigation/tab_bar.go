package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/egoist/mygo/ui"
)

// TabLook is how a bar marks the tab in hand.
type TabLook uint8

// Tab looks, in the order the engine keeps them.
const (
	// TabLookLine underlines the chosen tab.
	TabLookLine TabLook = iota
	TabLookBar
	TabLookCard
	TabLookSegment
	TabLookHighlight
)

// TabSize scales a bar's padding with the theme.
type TabSize uint8

// Tab sizes, in the order the engine keeps them.
const (
	// TabSizeMedium is the bar's own scale.
	TabSizeMedium TabSize = iota
	TabSizeSmall
	TabSizeLarge
)

// TabOverflow is a bar's policy for tabs that overflow.
type TabOverflow uint8

// Overflow policies, in the order the engine keeps them.
const (
	// TabOverflowScroll scrolls the strip and adds a menu.
	TabOverflowScroll TabOverflow = iota
	TabOverflowWrap
	TabOverflowNone
)

// TabItem is one tab of a bar.
type TabItem struct {
	// Label names the tab and is its accessible name.
	Label string
	// Icon is a kebab icon name before the label.
	Icon string
	// Badge counts beside the label.
	Badge string
	// Tooltip is the hover text; Label when blank.
	Tooltip string
	// Disabled keeps the tab out of reach.
	Disabled bool
	// NoClose leaves this tab without a close button.
	NoClose bool
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// TabBarOptions tune a TabBar; zero values are the plain bar.
type TabBarOptions struct {
	// Label is the tablist's accessible name; blank leaves it unnamed.
	Label string
	// Look chooses how the chosen tab is marked.
	Look TabLook
	// Placement is the edge the bar runs along.
	Placement TabPlacement
	// Justify spreads the tabs along the bar.
	Justify TabJustify
	// Overflow is the policy for tabs that do not fit.
	Overflow TabOverflow
	// Size scales padding and glyphs.
	Size TabSize
	// Gap spaces the tabs apart; the theme's when nil.
	Gap *float32
	// ScrollState shares the strip's offset with the caller.
	ScrollState *ui.ScrollState
	// KeepScrollbars leaves the overflow bar on screen.
	KeepScrollbars bool
	// Closable puts a close button on every tab.
	Closable bool
	// Addable puts an add button past the tabs.
	Addable bool
	// AddDisabled greys the add button out.
	AddDisabled bool
	// NoSlide paints the mark in place instead of gliding.
	NoSlide bool
	// TabStyle styles one tab after the look is set.
	TabStyle func(tab ui.Element, index int, selected bool)
	// Layout sizes the bar's root.
	Layout func(root ui.Element)
	// TabLayout lays out one tab.
	TabLayout func(tab ui.Element, i int)
	// Prefix and Suffix flank the whole strip.
	Prefix, Suffix func(c *ui.Context)
	// Leading and Trailing flank one tab.
	Leading, Trailing func(c *ui.Context, i int, size float32)
	// Menu is a tab's context menu.
	Menu func(i int) func(*ui.Menu)
	// BeforeLeave vetoes a switch the user asked for.
	BeforeLeave func(from, to int) bool
	// Changed runs once a switch was taken.
	Changed func(i int)
	// Closed runs with the tab the user asked to close.
	Closed func(i int)
	// Added runs when the add button was taken.
	Added func()
	// Close, Add and More name the operation buttons.
	Close, Add, More string
}

// TabBar draws tabs over *selected; panel is the strip.
func TabBar(selected *int, items []TabItem, o TabBarOptions) (root, panel ui.Element) {
	res := drawTabs(selected, barItems(items), barConfig(o))
	if res.changed && o.Changed != nil {
		o.Changed(*selected)
	}
	if res.closed >= 0 && o.Closed != nil {
		o.Closed(res.closed)
	}
	if res.added && o.Added != nil {
		o.Added()
	}
	return res.root, res.list
}

// barItems resolves an item's icon name onto the engine's item.
func barItems(items []TabItem) []tabItem {
	out := make([]tabItem, len(items))
	for i, item := range items {
		out[i] = tabItem{Label: item.Label, Badge: item.Badge, Tooltip: item.Tooltip,
			Disabled: item.Disabled, NoClose: item.NoClose}
		if item.Icon != "" {
			out[i].Icon = icon.Must(item.Icon)
		}
	}
	return out
}

// barConfig maps the exported face onto the engine's own words.
func barConfig(o TabBarOptions) tabsConfig {
	return tabsConfig{
		label: o.Label, look: tabLook(o.Look), axis: barAxis(o.Placement, axisTop),
		just: barJustify(o.Justify, justifyStart),
		flow: tabFlow(o.Overflow), size: tabSize(o.Size), gap: o.Gap, scroll: o.ScrollState,
		keepBars: o.KeepScrollbars, closable: o.Closable, addable: o.Addable, addDisabled: o.AddDisabled,
		noSlide: o.NoSlide, tabStyle: o.TabStyle, layout: o.Layout, tabLayout: o.TabLayout,
		prefix: o.Prefix, suffix: o.Suffix, leading: o.Leading, trailing: o.Trailing,
		menu: o.Menu, beforeLeave: o.BeforeLeave, words: tabWords{Close: o.Close, Add: o.Add, More: o.More},
	}
}
