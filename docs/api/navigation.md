# navigation

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccordionNav(label string; gs []LinkGroup; picked *[2]int; opened *int) ui.Element`

AccordionNav opens one group of links at once.

### `AccountNav(name string; image *ui.Bitmap; items []string; picked *int; open *bool) ui.Element`

AccountNav is an avatar opening an account menu.

### `AnchorNav(label string; sections []string; section func(i int)) ui.Element`

AnchorNav is section links that scroll to their sections below.

### `AppSwitcher(label string; apps []NavItem; picked *int; open *bool) ui.Element`

AppSwitcher opens a grid of apps from an icon button.

### `BackLink(label string) ui.Element`

BackLink is an arrow and label; hover nudges it. The arrow's slide reads a

### `BottomTabs(label string; list []NavItem; active *int) ui.Element`

BottomTabs are mobile tabs; the active icon bounces.

### `Breadcrumbs(label string; path []string; chosen *int; o BreadcrumbsOptions) ui.Element`

Breadcrumbs is a path; its middle folds away.

### `ClosableTabs(label string; names *[]string; active *int; o ClosableTabsOptions) ui.Element`

ClosableTabs are card tabs that close and add.

### `CollapsibleNav(label string; list []NavItem; active *int; open *bool; o CollapsibleNavOptions) ui.Element`

CollapsibleNav folds a side nav to icons. The open flag lives in a signal

### `Commander(label string; commands []string; chosen *int; o CommanderOptions) ui.Element`

Commander is a searchable command list; the highlight slides.

### `DockBar(label string; apps []NavItem; opened *int) ui.Element`

DockBar is a bottom dock whose icons magnify by pointer.

### `Drilldown(label string; list []Node; chosen *string; trail *[]string; o DrilldownOptions) ui.Element`

Drilldown slides into submenus; a back row leads out.

### `FileNav(label string; list []Node; chosen *string; open map[string]bool) ui.Element`

FileNav is a folder tree with icons by file kind.

### `FilterBar(label string; options []string; selected *[]string; o FilterBarOptions) ui.Element`

FilterBar is filter chips with a clear-all.

### `FloatingNav(label string; links []string; active *int; st *ui.ScrollState; o FloatingNavOptions) ui.Element`

FloatingNav is a pill nav sliding down past After.

### `FooterNav(label string; gs []LinkGroup; picked *[2]int) ui.Element`

FooterNav is columns of links under titles.

### `IconToolbar(label string; groups [][]NavItem; used *[2]int) ui.Element`

IconToolbar is groups of icon buttons with tooltips.

### `InfiniteList(label string; count int; loading bool; item func(i int); more func(); o InfiniteListOptions) ui.Element`

InfiniteList asks for more near its end.

### `KeyHints(label string; hints []KeyHint) ui.Element`

KeyHints is a footer of shortcut hints.

### `LanguageMenu(label string; langs []string; chosen *int; open *bool) ui.Element`

LanguageMenu lists languages with a check on the chosen one.

### `LoadMore(label string; shown *int; total int; item func(i int); o LoadMoreOptions) ui.Element`

LoadMore shows items and a button for more.

### `MegaMenu(label string; gs []LinkGroup; picked *[2]int; open *bool) ui.Element`

MegaMenu opens a wide panel of grouped links.

### `MenuStrip(label string; menus []LinkGroup; picked *[2]int; opened *int) ui.Element`

MenuStrip is a bar of titles opening links.

### `NavDropdown(label string; links []string; picked *int; open *bool) ui.Element`

NavDropdown is a link that opens a panel of sublinks.

### `NavRail(label string; list []NavItem; active *int) ui.Element`

NavRail is a narrow rail: icons with labels under them. Selection lives in a

### `NavTree(label string; list []Node; chosen *string; open map[string]bool) ui.Element`

NavTree is nested links that expand; open holds folder paths.

### `Navbar(brand string; links []string; active *int; actions func()) ui.Element`

Navbar is a brand, links and actions; the underline slides. Selection lives in

### `PageIndicator(label string; page *int; n int; o PageIndicatorOptions) ui.Element`

PageIndicator shows "3 / 10" between arrows; digits roll.

### `Pager(label string; page *int; pages int; o PagerOptions) ui.Element`

Pager steps pages around "Page x of y".

### `PagerDots(label string; page *int; n int; o PagerDotsOptions) ui.Element`

PagerDots are dots for pages; the active one widens.

### `Pagination(label string; page *int; pages int; o PaginationOptions) ui.Element`

Pagination lists pages with gaps; the current pops.

### `PillTabs(label string; names []string; active *int; o PillTabsOptions) ui.Element`

PillTabs are tabs whose pill slides to the chosen one.

### `QuickLinks(label string; links []NavItem; picked *int) ui.Element`

QuickLinks is a grid of lifting icon tiles. A tile lifts and deepens its shadow

### `RadialMenu(items []NavItem; o RadialMenuOptions) ui.Element`

RadialMenu tucks tools behind one round button. Pressing the button turns

### `RecentNav(label string; r *ui.Router; open *bool; o RecentNavOptions) ui.Element`

RecentNav is back, forward and a menu of recent pages.

### `RelatedNav(title string; links []string; picked *int) ui.Element`

RelatedNav is a titled list of links after content. Each row nudges its arrow

### `RouterTabs(label string; r *ui.Router; pages []Page; page func(rt *ui.Route)) ui.Element`

RouterTabs are tabs over r's pages, which slide.

### `ScrollTabs(label string; names []string; active *int; o ScrollTabsOptions) ui.Element`

ScrollTabs are overflowing tabs with arrow buttons.

### `SectionSwitch(label string; names []string; active *int; section func(i int)) ui.Element`

SectionSwitch is segments over sections; the section slides.

### `SegmentNav(label string; r *ui.Router; pages []Page) ui.Element`

SegmentNav is a segmented header pushing r's pages.

### `SideNav(label string; list []NavItem; active *int) ui.Element`

SideNav is a column of destinations; the highlight slides.

### `Sitemap(label string; list []Node; picked *string) ui.Element`

Sitemap is a nested page list fading in.

### `SkipLink(label string; target *ui.Element) ui.Element`

SkipLink opens while focused and moves focus to target.

### `SortMenu(label string; keys []string; key *int; desc *bool; open *bool; o SortMenuOptions) ui.Element`

SortMenu picks a sort key and direction; the arrow turns.

### `StepperNav(label string; steps []Step; current *int) ui.Element`

StepperNav is vertical steps with descriptions; lines fill.

### `Steps(label string; steps []string; current *int) ui.Element`

Steps are numbered steps joined by filling lines.

### `TOC(label string; headings []string; section func(i int); o TOCOptions) ui.Element`

TOC lists headings beside their sections; the marker follows scrolling.

### `TabBar(selected *int; items []TabItem; o TabBarOptions) ui.Element`

TabBar draws tabs over *selected; panel is the strip. The host callbacks go

### `TabBarBadges(label string; names []string; counts func() []int; active *int) ui.Element`

TabBarBadges are tabs with count badges whose digits roll. counts is a

### `ToTop(label string; st *ui.ScrollState; o ToTopOptions) ui.Element`

ToTop appears past a scroll and scrolls st back up.

### `TopBar(title string; o TopBarOptions; actions func()) ui.Element`

TopBar is a title between back and actions; titles cross-fade.

### `UnderlineTabs(label string; names []string; active *int; o UnderlineTabsOptions) ui.Element`

UnderlineTabs are tabs whose underline slides to the chosen one.

### `VerticalTabs(label string; names []string; active *int; o VerticalTabsOptions) ui.Element`

VerticalTabs are tabs in a column; the indicator slides.

### `ViewSwitch(label string; view *int; o ViewSwitchOptions) ui.Element`

ViewSwitch picks a list, grid or board view by icon.

### `WizardNav(label string; step *int; n int; o WizardNavOptions) ui.Element`

WizardNav is back, step dots and next or finish.

### `WorkspaceSwitcher(label string; spaces []string; picked *int; open *bool) ui.Element`

WorkspaceSwitcher picks a workspace from a list with avatars.

### `ZoomControl(label string; zoom *float64; o ZoomControlOptions) ui.Element`

ZoomControl is minus, a rolling percent, plus and fit.

## 类型

### `type BreadcrumbsOptions { Max int (Max shows at most this many crumbs; 4 when zero.); More string (More names the menu holding the hidden crumbs.) }`

### `type ClosableTabsOptions { Add, Close, Untitled string (Add names the add button; Close and Untitled format names.) }`

### `type CollapsibleNavOptions { Collapse, Expand string (Collapse and Expand name the toggle button.) }`

### `type CommanderOptions { Empty string (Empty shows when no command matches.) }`

### `type DrilldownOptions { Back string (Back names the row leading up.) }`

### `type FilterBarOptions { Clear string (Clear names the clear-all button.) }`

### `type FloatingNavOptions { After float32 (After is how far down the pill appears.) }`

### `type InfiniteListOptions { Loading string (Loading names the spinner row.) }`

### `type KeyHint { Keys []string; Label string }`

### `type LinkGroup { Title string; Links []string }`

### `type LoadMoreOptions { Step int (Step is shown per click; 10 when zero.); More string (More is the button's copy.) }`

### `type NavItem { Label, Icon string }`

### `type Node { Label string; Children []Node }`

### `type Page { Name, Path string }`

### `type PageIndicatorOptions { Back, Forth string (Back and Forth name the arrows.) }`

### `type PagerDotsOptions { Page string (Page names a dot; %d is its number.) }`

### `type PagerOptions { Prev, Next, Format string (Prev, Next name arrows; Format writes the page.) }`

### `type PaginationOptions { Prev, Next, Page string (Prev, Next name arrows; Page names a page.) }`

### `type PillTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(); Suffix func(); Leading func(i int, size float32); Trailing func(i int, size float32) }`

### `type RadialMenuOptions { Stagger time.Duration (Stagger spaces the tools as they deal out, 0 to 70ms; 28ms when zero.); Radius float32 (Radius is the fan reach, 44 to 104; 68 when zero.); OnPick func(i int) (OnPick runs with the index of the tool just picked.) }`

### `type RecentNavOptions { Back, Forward, Recent string }`

### `type ScrollTabsOptions { Back, Forth string (Back and Forth name the arrow buttons.) }`

### `type SortMenuOptions { Ascending, Descending string }`

### `type Step { Title, Detail string }`

### `type TOCOptions { Title string (Title heads the list of headings.) }`

### `type TabBarOptions { Label string (Label is the tablist's accessible name; blank leaves it unnamed.); Look TabLook (Look chooses how the chosen tab is marked.); Placement TabPlacement (Placement is the edge the bar runs along.); Justify TabJustify (Justify spreads the tabs along the bar.); Overflow TabOverflow (Overflow is the policy for tabs that do not fit.); Size TabSize (Size scales padding and glyphs.); Gap *float32 (Gap spaces the tabs apart; the theme's when nil.); ScrollState *ui.ScrollState (ScrollState shares the strip's offset with the caller.); KeepScrollbars bool (KeepScrollbars leaves the overflow bar on screen.); Closable bool (Closable puts a close button on every tab.); Addable bool (Addable puts an add button past the tabs.); AddDisabled bool (AddDisabled greys the add button out.); NoSlide bool (NoSlide paints the mark in place instead of gliding.); TabStyle func(tab ui.Element, index int, selected bool) (TabStyle styles one tab after the look is set.); Layout func(root ui.Element) (Layout sizes the bar's root.); TabLayout func(tab ui.Element, i int) (TabLayout lays out one tab.); Prefix, Suffix func() (Prefix and Suffix flank the whole strip.); Leading, Trailing func(i int, size float32) (Leading and Trailing flank one tab.); Menu func(i int) func( *ui.Menu) (Menu is a tab's context menu.); BeforeLeave func(from to int) bool (BeforeLeave vetoes a switch the user asked for.); Changed func(i int) (Changed runs once a switch was taken.); Closed func(i int) (Closed runs with the tab the user asked to close.); Added func() (Added runs when the add button was taken.); Close, Add, More string (Close, Add and More name the operation buttons.) }`

### `type TabItem { Label string (Label names the tab and is its accessible name.); Icon string (Icon is a kebab icon name before the label.); Badge string (Badge counts beside the label.); Tooltip string (Tooltip is the hover text; Label when blank.); Disabled bool (Disabled keeps the tab out of reach.); NoClose bool (NoClose leaves this tab without a close button.) }`

### `type TabJustify { uint8 }`

### `type TabLook { uint8 }`

### `type TabOverflow { uint8 }`

### `type TabPlacement { uint8 }`

### `type TabSize { uint8 }`

### `type ToTopOptions { After float32 (After is how far down the button appears.) }`

### `type TopBarOptions { Back string (Back names the back button.) }`

### `type UnderlineTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(); Suffix func(); Leading func(i int, size float32); Trailing func(i int, size float32) }`

### `type VerticalTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(); Suffix func(); Leading func(i int, size float32); Trailing func(i int, size float32) }`

### `type ViewSwitchOptions { List, Grid, Board string }`

### `type WizardNavOptions { Back, Next, Finish string }`

### `type ZoomControlOptions { Min, Max, Step, FitTo float64; Out, In, Fit string }`

## 常量

### `TabJustifyAround `

### `TabJustifyAuto TabJustify`

TabJustifyAuto keeps each bar's own spread.

### `TabJustifyBetween `

### `TabJustifyCenter `

### `TabJustifyEnd `

### `TabJustifyEvenly `

### `TabJustifyFill `

### `TabJustifyStart `

### `TabLookBar `

### `TabLookCard `

### `TabLookHighlight `

### `TabLookLine TabLook`

TabLookLine underlines the chosen tab.

### `TabLookSegment `

### `TabOverflowNone `

### `TabOverflowScroll TabOverflow`

TabOverflowScroll scrolls the strip and adds a menu.

### `TabOverflowWrap `

### `TabPlacementAuto TabPlacement`

TabPlacementAuto keeps each bar's own edge.

### `TabPlacementBottom `

### `TabPlacementLeft `

### `TabPlacementRight `

### `TabPlacementTop `

### `TabSizeLarge `

### `TabSizeMedium TabSize`

TabSizeMedium is the bar's own scale.

### `TabSizeSmall `

