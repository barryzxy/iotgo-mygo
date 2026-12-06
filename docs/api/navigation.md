# navigation

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccordionNav(c *ui.Context, label string; gs []LinkGroup; picked *[2]int; opened *int)`

AccordionNav opens one group of links at once.

### `AccountNav(c *ui.Context, name string; image *ui.Bitmap; items []string; picked *int; open *bool)`

AccountNav is an avatar opening an account menu.

### `AnchorNav(c *ui.Context, label string; sections []string; section func(i int))`

AnchorNav is section links that scroll to their sections below.

### `AppSwitcher(c *ui.Context, label string; apps []NavItem; picked *int; open *bool)`

AppSwitcher opens a grid of apps from an icon button.

### `BackLink(c *ui.Context, label string)`

BackLink is an arrow and label; hover nudges it.

### `BottomTabs(c *ui.Context, label string; list []NavItem; active *int)`

BottomTabs are mobile tabs; the active icon bounces.

### `Breadcrumbs(c *ui.Context, label string; path []string; chosen *int; o BreadcrumbsOptions)`

Breadcrumbs is a path; its middle folds away.

### `ClosableTabs(c *ui.Context, label string; names *[]string; active *int; o ClosableTabsOptions)`

ClosableTabs are card tabs that close and add.

### `CollapsibleNav(c *ui.Context, label string; list []NavItem; active *int; open *bool; o CollapsibleNavOptions)`

CollapsibleNav folds a side nav to icons.

### `Commander(c *ui.Context, label string; commands []string; chosen *int; o CommanderOptions)`

Commander is a searchable command list; the highlight slides.

### `DockBar(c *ui.Context, label string; apps []NavItem; opened *int)`

DockBar is a bottom dock whose icons magnify by pointer.

### `Drilldown(c *ui.Context, label string; list []Node; chosen *string; trail *[]string; o DrilldownOptions)`

Drilldown slides into submenus; a back row leads out.

### `FileNav(c *ui.Context, label string; list []Node; chosen *string; open map[string]bool)`

FileNav is a folder tree with icons by file kind.

### `FilterBar(c *ui.Context, label string; options []string; selected *[]string; o FilterBarOptions)`

FilterBar is filter chips with a clear-all.

### `FloatingNav(c *ui.Context, label string; links []string; active *int; st *ui.ScrollState; o FloatingNavOptions)`

FloatingNav is a pill nav sliding down past After.

### `FooterNav(c *ui.Context, label string; gs []LinkGroup; picked *[2]int)`

FooterNav is columns of links under titles.

### `IconToolbar(c *ui.Context, label string; groups [][]NavItem; used *[2]int)`

IconToolbar is groups of icon buttons with tooltips.

### `InfiniteList(c *ui.Context, label string; count int; loading bool; item func(i int); more func(); o InfiniteListOptions)`

InfiniteList asks for more near its end.

### `KeyHints(c *ui.Context, label string; hints []KeyHint)`

KeyHints is a footer of shortcut hints.

### `LanguageMenu(c *ui.Context, label string; langs []string; chosen *int; open *bool)`

LanguageMenu lists languages with a check on the chosen one.

### `LoadMore(c *ui.Context, label string; shown *int; total int; item func(i int); o LoadMoreOptions)`

LoadMore shows items and a button for more.

### `MegaMenu(c *ui.Context, label string; gs []LinkGroup; picked *[2]int; open *bool)`

MegaMenu opens a wide panel of grouped links.

### `MenuStrip(c *ui.Context, label string; menus []LinkGroup; picked *[2]int; opened *int)`

MenuStrip is a bar of titles opening links.

### `NavDropdown(c *ui.Context, label string; links []string; picked *int; open *bool)`

NavDropdown is a link that opens a panel of sublinks.

### `NavRail(c *ui.Context, label string; list []NavItem; active *int)`

NavRail is a narrow rail: icons with labels under them.

### `NavTree(c *ui.Context, label string; list []Node; chosen *string; open map[string]bool)`

NavTree is nested links that expand; open holds folder paths.

### `Navbar(c *ui.Context, brand string; links []string; active *int; actions func())`

Navbar is a brand, links and actions; the underline slides.

### `PageIndicator(c *ui.Context, label string; page *int; n int; o PageIndicatorOptions)`

PageIndicator shows "3 / 10" between arrows; digits roll.

### `Pager(c *ui.Context, label string; page *int; pages int; o PagerOptions)`

Pager steps pages around "Page x of y".

### `PagerDots(c *ui.Context, label string; page *int; n int; o PagerDotsOptions)`

PagerDots are dots for pages; the active one widens.

### `Pagination(c *ui.Context, label string; page *int; pages int; o PaginationOptions)`

Pagination lists pages with gaps; the current pops.

### `PillTabs(c *ui.Context, label string; names []string; active *int; o PillTabsOptions)`

PillTabs are tabs whose pill slides to the chosen one.

### `QuickLinks(c *ui.Context, label string; links []NavItem; picked *int)`

QuickLinks is a grid of lifting icon tiles.

### `RadialMenu(c *ui.Context, items []NavItem; o RadialMenuOptions)`

RadialMenu tucks tools behind one round button. Pressing the button turns

### `RecentNav(c *ui.Context, label string; r *ui.Router; open *bool; o RecentNavOptions)`

RecentNav is back, forward and a menu of recent pages.

### `RelatedNav(c *ui.Context, title string; links []string; picked *int)`

RelatedNav is a titled list of links after content.

### `RouterTabs(c *ui.Context, label string; r *ui.Router; pages []Page; page func(rt *ui.Route))`

RouterTabs are tabs over r's pages, which slide.

### `ScrollTabs(c *ui.Context, label string; names []string; active *int; o ScrollTabsOptions)`

ScrollTabs are overflowing tabs with arrow buttons.

### `SectionSwitch(c *ui.Context, label string; names []string; active *int; section func(i int))`

SectionSwitch is segments over sections; the section slides.

### `SegmentNav(c *ui.Context, label string; r *ui.Router; pages []Page)`

SegmentNav is a segmented header pushing r's pages.

### `SideNav(c *ui.Context, label string; list []NavItem; active *int)`

SideNav is a column of destinations; the highlight slides.

### `Sitemap(c *ui.Context, label string; list []Node; picked *string)`

Sitemap is a nested page list fading in.

### `SkipLink(c *ui.Context, label string; target *ui.Handle)`

SkipLink opens while focused and moves focus to target.

### `SortMenu(c *ui.Context, label string; keys []string; key *int; desc *bool; open *bool; o SortMenuOptions)`

SortMenu picks a sort key and direction; the arrow turns.

### `StepperNav(c *ui.Context, label string; steps []Step; current *int)`

StepperNav is vertical steps with descriptions; lines fill.

### `Steps(c *ui.Context, label string; steps []string; current *int)`

Steps are numbered steps joined by filling lines.

### `TOC(c *ui.Context, label string; headings []string; section func(i int); o TOCOptions)`

TOC lists headings beside their sections; the marker follows scrolling.

### `TabBar(c *ui.Context, selected *int; items []TabItem; o TabBarOptions)`

TabBar draws tabs over *selected; panel is the strip.

### `TabBarBadges(c *ui.Context, label string; names []string; counts []int; active *int)`

TabBarBadges are tabs with count badges whose digits roll.

### `ToTop(c *ui.Context, label string; st *ui.ScrollState; o ToTopOptions)`

ToTop appears past a scroll and scrolls st back up.

### `TopBar(c *ui.Context, title string; o TopBarOptions; actions func())`

TopBar is a title between back and actions; titles cross-fade.

### `UnderlineTabs(c *ui.Context, label string; names []string; active *int; o UnderlineTabsOptions)`

UnderlineTabs are tabs whose underline slides to the chosen one.

### `VerticalTabs(c *ui.Context, label string; names []string; active *int; o VerticalTabsOptions)`

VerticalTabs are tabs in a column; the indicator slides.

### `ViewSwitch(c *ui.Context, label string; view *int; o ViewSwitchOptions)`

ViewSwitch picks a list, grid or board view by icon.

### `WizardNav(c *ui.Context, label string; step *int; n int; o WizardNavOptions)`

WizardNav is back, step dots and next or finish.

### `WorkspaceSwitcher(c *ui.Context, label string; spaces []string; picked *int; open *bool)`

WorkspaceSwitcher picks a workspace from a list with avatars.

### `ZoomControl(c *ui.Context, label string; zoom *float64; o ZoomControlOptions)`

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

### `type PillTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(c *ui.Context); Suffix func(c *ui.Context); Leading func(c *ui.Context, i int, size float32); Trailing func(c *ui.Context, i int, size float32) }`

### `type RadialMenuOptions { Stagger time.Duration (Stagger spaces the tools as they deal out, 0 to 70ms; 28ms when zero.); Radius float32 (Radius is the fan reach, 44 to 104; 68 when zero.); OnPick func(i int) (OnPick runs with the index of the tool just picked.) }`

### `type RecentNavOptions { Back, Forward, Recent string }`

### `type ScrollTabsOptions { Back, Forth string (Back and Forth name the arrow buttons.) }`

### `type SortMenuOptions { Ascending, Descending string }`

### `type Step { Title, Detail string }`

### `type TOCOptions { Title string (Title heads the list of headings.) }`

### `type TabBarOptions { Label string (Label is the tablist's accessible name; blank leaves it unnamed.); Look TabLook (Look chooses how the chosen tab is marked.); Placement TabPlacement (Placement is the edge the bar runs along.); Justify TabJustify (Justify spreads the tabs along the bar.); Overflow TabOverflow (Overflow is the policy for tabs that do not fit.); Size TabSize (Size scales padding and glyphs.); Gap *float32 (Gap spaces the tabs apart; the theme's when nil.); ScrollState *ui.ScrollState (ScrollState shares the strip's offset with the caller.); KeepScrollbars bool (KeepScrollbars leaves the overflow bar on screen.); Closable bool (Closable puts a close button on every tab.); Addable bool (Addable puts an add button past the tabs.); AddDisabled bool (AddDisabled greys the add button out.); NoSlide bool (NoSlide paints the mark in place instead of gliding.); TabStyle func(tab ui.Element, index int, selected bool) (TabStyle styles one tab after the look is set.); Layout func(root ui.Element) (Layout sizes the bar's root.); TabLayout func(tab ui.Element, i int) (TabLayout lays out one tab.); Prefix, Suffix func(c *ui.Context) (Prefix and Suffix flank the whole strip.); Leading, Trailing func(c *ui.Context, i int, size float32) (Leading and Trailing flank one tab.); Menu func(i int) func( *ui.Menu) (Menu is a tab's context menu.); BeforeLeave func(from to int) bool (BeforeLeave vetoes a switch the user asked for.); Changed func(i int) (Changed runs once a switch was taken.); Closed func(i int) (Closed runs with the tab the user asked to close.); Added func() (Added runs when the add button was taken.); Close, Add, More string (Close, Add and More name the operation buttons.) }`

### `type TabItem { Label string (Label names the tab and is its accessible name.); Icon string (Icon is a kebab icon name before the label.); Badge string (Badge counts beside the label.); Tooltip string (Tooltip is the hover text; Label when blank.); Disabled bool (Disabled keeps the tab out of reach.); NoClose bool (NoClose leaves this tab without a close button.) }`

### `type TabJustify { uint8 }`

### `type TabLook { uint8 }`

### `type TabOverflow { uint8 }`

### `type TabPlacement { uint8 }`

### `type TabSize { uint8 }`

### `type ToTopOptions { After float32 (After is how far down the button appears.) }`

### `type TopBarOptions { Back string (Back names the back button.) }`

### `type UnderlineTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(c *ui.Context); Suffix func(c *ui.Context); Leading func(c *ui.Context, i int, size float32); Trailing func(c *ui.Context, i int, size float32) }`

### `type VerticalTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(c *ui.Context); Suffix func(c *ui.Context); Leading func(c *ui.Context, i int, size float32); Trailing func(c *ui.Context, i int, size float32) }`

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

