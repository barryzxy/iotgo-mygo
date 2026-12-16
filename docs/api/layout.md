# layout

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Accordion(fn func()) ui.Element`

Accordion stacks AccordionItems inside one bordered shell.

### `AccordionItem(title string; open *bool; fn func()) ui.Element`

AccordionItem is a section of an Accordion: a header that folds

### `AppFrame(top func(); content func(); status func()) ui.Element`

AppFrame stacks top bar, content, status bar; bars slide.

### `AspectBox(ratio float32; content func()) ui.Element`

AspectBox holds width over height at ratio; it resizes smoothly.

### `AutoGrid(minWidth float32; items []func()) ui.Element`

AutoGrid fits as many columns as minWidth allows.

### `Bar(start func(); center func(); end func()) ui.Element`

Bar rows start, center and end slots; nil stays empty.

### `Bento(columns int; tiles []BentoTile) ui.Element`

Bento is a grid of spanning tiles; tiles lift.

### `BlockStack(content func()) ui.Element`

BlockStack 竖排一组页面块（标题、页签条、工具条、表格），块与块的缝取

### `Board(columns []func()) ui.Element`

Board scrolls fixed-width columns sideways; columns slide in.

### `Breakpoint(compact func(); regular func(); wide func()) ui.Element`

Breakpoint shows compact under 40 rem, regular under 64.

### `Card(content func()) ui.Element`

Card is the shared card surface; it lifts on hover.

### `Centered(content func()) ui.Element`

Centered centers content in its room; the content scales in.

### `Cluster(align s.Alignment; items []func()) ui.Element`

Cluster wraps items aligned Start, Center or End; items glide.

### `Collapse(open func() bool; content func()) ui.Element`

Collapse shows content while open; its height springs.

### `Collapsible(title string; open *bool; content func()) ui.Element`

Collapsible folds content under a title; chevron turns.

### `Columns(items []func()) ui.Element`

Columns gives each item an equal column; widths animate.

### `Container(o ContainerOptions; content func()) ui.Element`

Container is a centered, padded page column; its width animates.

### `ControlStack(content func()) ui.Element`

ControlStack 竖排一组控件，间距取 theme 的统一控件档（ControlGap）——两个

### `Corner(spot CornerSpot; content func()) ui.Element`

Corner places content at a parent's corner; content pops in.

### `Divider(o DividerOptions) ui.Element`

Divider is a hairline, labeled or not. Like Section's rule it does not grow

### `Dock(side DockSide; open func() bool; content func()) ui.Element`

Dock slides an open panel from its parent's side.

### `Float(x func() float32; y func() float32; content func()) ui.Element`

Float offsets content over its parent; offset springs.

### `Frame(content func()) ui.Element`

Frame clips content to the theme radius; content fades in.

### `Grouped(rows []func()) ui.Element`

Grouped joins rows with separators; row changes spring.

### `Gutter(n float32) ui.Element`

Gutter reserves n theme units; size changes transition.

### `HolyGrail(slots HolyGrailSlots) ui.Element`

HolyGrail lays out header, nav, main, aside and footer.

### `Inline(gap float32; content func()) ui.Element`

Inline is a wrapping row in theme gaps; size animates.

### `Inset(content func()) ui.Element`

Inset is a recessed surface whose color follows the theme.

### `Island(content func()) ui.Element`

Island is an inverted pill; its size springs.

### `Ladder(rows []func()) ui.Element`

Ladder alternates rows around a center line; rows rise.

### `Layers(layers []func()) ui.Element`

Layers stacks layers on one box; each fades in turn.

### `Masonry(columns int; items []func()) ui.Element`

Masonry puts each item in the shortest of n columns.

### `PageFooter(content func()) ui.Element`

PageFooter is a muted footer row; it fades in.

### `PageHeader(title string; o PageHeaderOptions) ui.Element`

PageHeader shows a title, subtitle and actions; title slides in.

### `Panel(content func()) ui.Element`

Panel is a bordered surface box; its size animates.

### `Rail(items []RailItem; active *int) ui.Element`

Rail is an icon column; the indicator slides.

### `Ratio(weights []float32; items []func()) ui.Element`

Ratio splits a row's width by weights; weights spring.

### `Responsive(minWidth float32; items []func()) ui.Element`

Responsive rows items at minWidth or wider, else stacks them.

### `Reveal(content func()) ui.Element`

Reveal rises and fades content in once it shows.

### `ScrollArea(o ScrollAreaOptions; content func()) ui.Element`

ScrollArea scrolls content; edge shadows fade with the offset.

```go
st := ui.NewScrollState() // held by the host, so the offset survives a route swap
layout.ScrollArea(layout.ScrollAreaOptions{State: st, Pad: s.Pad(8)}, func() {
	for _, row := range a.rows {
		ui.Text(row.Name)
	}
}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
```

### `ScrollBoth(o ScrollBothOptions; content func()) ui.Element`

ScrollBoth scrolls content sideways and down, as a canvas or a wide table does.

```go
st := ui.NewScrollState() // held by the host, so both offsets survive a route swap
layout.ScrollBoth(layout.ScrollBothOptions{State: st}, func() {
	canvas()
}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
```

### `ScrollEdge(o ScrollEdgeOptions) ui.Element`

ScrollEdge draws a bar's edge effect alone, for custom controls.

### `ScrollEdgeBar(o ScrollEdgeBarOptions; content func()) ui.Element`

ScrollEdgeBar floats a bar of controls over scrolling content's edge.

### `Scroller(content func()) ui.Element`

Scroller scrolls sideways; arrows move it a page.

### `Section(title string; content func()) ui.Element`

Section is a muted heading, a hairline and body.

### `Sheet(content func()) ui.Element`

Sheet is a centered paper page; it rises in.

### `Shelf(title string; o ShelfOptions; content func()) ui.Element`

Shelf is a titled sideways row with a see-all link.

### `Showcase(content func()) ui.Element`

Showcase centers content on a surface stage; content scales in.

### `SidebarLayout(open *bool; side func(); main func()) ui.Element`

SidebarLayout puts a side column by main; side springs open.

### `SplitPane(size *float32; first func(); second func()) *ui.SplitElement`

SplitPane sets two panes side by side; *size is the first's width in DIPs.

### `SplitPanePercent(share *float32; first func(); second func()) *ui.SplitElement`

SplitPanePercent is SplitPane with *share the first pane's share of the

### `SplitStack(size *float32; first func(); second func()) *ui.SplitElement`

SplitStack holds two panes stacked; *size is the first's height in DIPs.

### `SplitStackPercent(share *float32; first func(); second func()) *ui.SplitElement`

SplitStackPercent is SplitStack with *share the first pane's share of the

### `Spoiler(o SpoilerOptions; body func()) ui.Element`

Spoiler cuts body at MaxHeight with a show-more control when content overflows.

### `Stack(gap float32; content func()) ui.Element`

Stack is a column gapped in theme units; size animates.

### `Stage(w float32; h float32; content func()) ui.Element`

Stage scales fixed-size content to fit, letterboxed; scale springs.

### `StickyHeader(header func(); content func()) ui.Element`

StickyHeader tops a scroll; its shadow fades in once scrolled.

### `Tiles(size float32; items []func()) ui.Element`

Tiles lays square tiles in a wrapping grid; tiles lift.

### `Toolbar(fn func()) ui.Element`

Toolbar is the design system's action row for the controls fn builds, the styled

### `TriPane(o TriPaneOptions) ui.Element`

TriPane lays out three columns side by side - aside, page and tool column -

### `VDivider() ui.Element`

VDivider is a vertical hairline. Like Divider it does not grow in;

### `Well(content func()) ui.Element`

Well is a sunken box; its content fades in.

## 类型

### `type BentoTile { Cols, Rows int; Content func() }`

### `type ContainerOptions { MaxWidth float32 (MaxWidth is 64 rem when zero.); MaxWidthFrom func() float32 (MaxWidthFrom overrides MaxWidth when set.) }`

### `type CornerSpot { int }`

### `type DividerOptions { Label string (Label sits on the line's center when set.) }`

### `type DockSide { int }`

### `type HolyGrailSlots { Header, Nav, Main, Aside, Footer func() }`

### `type PageHeaderOptions { Subtitle string (Subtitle shows under the title when set.); Actions func() (Actions fill the header's end when set.) }`

### `type RailItem { Icon, Label string }`

### `type ScrollAreaOptions { Horizontal bool (Horizontal scrolls sideways; the wheel moves it too.); Gap float32 (Gap spaces content out along the axis that scrolls.); Pad s.Edges (Pad insets the scrolled content inside the view. Prefer this over); KeepBars bool (KeepBars leaves the scrollbar on screen.); HideBars bool (HideBars drops the scroll bars and, with them, their pointer target: the); State *ui.ScrollState (State keeps the offset outside the frame, e.g. across routes. Build it with); BarTop, BarBottom float32 (BarTop and BarBottom shorten the scroll bars, clear of overlays such as) }`

### `type ScrollBothOptions { Gap float32 (Gap spaces content out along both axes.); KeepBars bool (KeepBars leaves both scroll bars on screen.); State *ui.ScrollState (State keeps the offsets outside the frame, e.g. across routes. Build it with) }`

### `type ScrollEdgeBarOptions { Style ScrollEdgeStyle; Bottom bool (Bottom docks the bar at the bottom edge.); Height float32 (Height is the bar's height in DIPs; zero is 52.); Inset float32 (Inset is the bar's edge and side gap in DIPs.); Glass glass.Glass (Glass is the bar's material in ScrollEdgeGlass; zero is regular.); Color s.Color (Color makes the bar less see-through over glass.); Uncolored bool (Uncolored leaves glass and blur bare, without Color.); Background s.Color (Background is what content scrolls over; unset, the theme's.) }`

### `type ScrollEdgeOptions { Style ScrollEdgeStyle; Bottom bool (Bottom rises from the bottom edge, not the top.); Extent float32 (Extent is how far from the edge it reaches.); Background s.Color (Background is what content scrolls over; unset, the theme's.); Color s.Color (Color tints ScrollEdgeBlur, fading with it.); Uncolored bool (Uncolored leaves the blur bare, without Color.) }`

### `type ScrollEdgeStyle { int }`

### `type ShelfOptions { Action string (Action labels the link; "See all" when empty.) }`

### `type SpoilerOptions { Expanded *bool; MaxHeight float32; ShowLabel, HideLabel string }`

### `type TriPaneOptions { Left, Center, Right func() (Left, Center and Right are the three panes' bodies. Left is drawn only); LeftRail, RightRail func() (LeftRail and RightRail are icon strips pinned to the window's edges,); RailWidth float32 (RailWidth is a strip's width in DIPs; 0 reads as 40.); LeftSize, CenterSize *float32 (LeftSize is the left pane's width in DIPs, written back by its handle.); LeftOpen, RightOpen bool (LeftOpen and RightOpen say whether the two side panes show. Folding the); RightDefault float32 (RightDefault is the right column's wanted width when CenterSize has); LeftMin, CenterMin, RightMin float32 (LeftMin, CenterMin and RightMin are the floors a drag cannot cross, in); OnChange func() (OnChange runs after either handle moved, once per moving - the place to) }`

## 常量

### `CornerBottomLeft `

### `CornerBottomRight `

### `CornerTopLeft CornerSpot`

### `CornerTopRight `

### `DockBottom `

### `DockLeft DockSide`

### `DockRight `

### `DockTop `

### `ScrollEdgeBlur `

ScrollEdgeBlur blurs content, more nearer the edge.

### `ScrollEdgeGlass ScrollEdgeStyle`

ScrollEdgeGlass caps the bar in one glass capsule.

### `ScrollEdgeHard `

ScrollEdgeHard frosts content evenly under the bar.

### `ScrollEdgeSoft `

ScrollEdgeSoft fades content into the background, no blur.

