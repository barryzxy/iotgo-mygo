# layout

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Accordion(c *ui.Context, fn func())`

Accordion stacks AccordionItems inside one bordered shell.

### `AccordionItem(c *ui.Context, title string; open *bool; fn func())`

AccordionItem is a section of an Accordion: a header that folds

### `AppFrame(c *ui.Context, top func(); content func(); status func())`

AppFrame stacks top bar, content, status bar; bars slide.

### `AspectBox(c *ui.Context, ratio float32; content func())`

AspectBox holds width over height at ratio; it resizes smoothly.

### `AutoGrid(c *ui.Context, minWidth float32; items []func())`

AutoGrid fits as many columns as minWidth allows.

### `Bar(c *ui.Context, start func(); center func(); end func())`

Bar rows start, center and end slots; nil stays empty.

### `Bento(c *ui.Context, columns int; tiles []BentoTile)`

Bento is a grid of spanning tiles; tiles lift.

### `BlockStack(c *ui.Context, content func())`

BlockStack 竖排一组页面块（标题、页签条、工具条、表格），块与块的缝取

### `Board(c *ui.Context, columns []func())`

Board scrolls fixed-width columns sideways; columns slide in.

### `Breakpoint(c *ui.Context, compact func(); regular func(); wide func())`

Breakpoint shows compact under 40 rem, regular under 64.

### `Card(c *ui.Context, content func())`

Card is the shared card surface; it lifts on hover.

### `Centered(c *ui.Context, content func())`

Centered centers content in its room; the content scales in.

### `Cluster(c *ui.Context, align ui.Align; items []func())`

Cluster wraps items aligned Start, Center or End; items glide.

### `Collapse(c *ui.Context, open bool; content func())`

Collapse shows content while open; its height springs.

### `Collapsible(c *ui.Context, title string; open *bool; content func())`

Collapsible folds content under a title; chevron turns.

### `Columns(c *ui.Context, items []func())`

Columns gives each item an equal column; widths animate.

### `Container(c *ui.Context, o ContainerOptions; content func())`

Container is a centered, padded page column; its width animates.

### `ControlStack(c *ui.Context, content func())`

ControlStack 竖排一组控件，间距取 theme 的统一控件档（ControlGap）——两个

### `Corner(c *ui.Context, spot CornerSpot; content func())`

Corner places content at a parent's corner; content pops in.

### `Divider(c *ui.Context, o DividerOptions)`

Divider is a hairline, labeled or not, growing from center.

### `Dock(c *ui.Context, side DockSide; open bool; content func())`

Dock slides an open panel from its parent's side.

### `Float(c *ui.Context, x float32; y float32; content func())`

Float offsets content over its parent; offset springs.

### `Frame(c *ui.Context, content func())`

Frame clips content to the theme radius; content fades in.

### `Grouped(c *ui.Context, rows []func())`

Grouped joins rows with separators; row changes spring.

### `Gutter(c *ui.Context, n float32)`

Gutter reserves n theme units; size changes transition.

### `HolyGrail(c *ui.Context, s HolyGrailSlots)`

HolyGrail lays out header, nav, main, aside and footer.

### `Inline(c *ui.Context, gap float32; content func())`

Inline is a wrapping row in theme gaps; size animates.

### `Inset(c *ui.Context, content func())`

Inset is a recessed surface whose color follows the theme.

### `Island(c *ui.Context, content func())`

Island is an inverted pill; its size springs.

### `Ladder(c *ui.Context, rows []func())`

Ladder alternates rows around a center line; rows rise.

### `Layers(c *ui.Context, layers []func())`

Layers stacks layers on one box; each fades in turn.

### `Masonry(c *ui.Context, columns int; items []func())`

Masonry puts each item in the shortest of n columns.

### `PageFooter(c *ui.Context, content func())`

PageFooter is a muted footer row; it fades in.

### `PageHeader(c *ui.Context, title string; o PageHeaderOptions)`

PageHeader shows a title, subtitle and actions; title slides in.

### `Panel(c *ui.Context, content func())`

Panel is a bordered surface box; its size animates.

### `Rail(c *ui.Context, items []RailItem; active *int)`

Rail is an icon column; the indicator slides.

### `Ratio(c *ui.Context, weights []float32; items []func())`

Ratio splits a row's width by weights; weights spring.

### `Responsive(c *ui.Context, minWidth float32; items []func())`

Responsive rows items at minWidth or wider, else stacks them.

### `Reveal(c *ui.Context, content func())`

Reveal rises and fades content in once it shows.

### `ScrollArea(c *ui.Context, o ScrollAreaOptions; content func())`

ScrollArea scrolls content; edge shadows fade with the offset.

```go
var st ui.ScrollState // held by the host, so the offset survives a route swap
layout.ScrollArea(c, layout.ScrollAreaOptions{State: &st}, func() {
	for _, row := range a.rows {
		ui.Text(c, row.Name)
	}
}).FillWidth().Grow(1).MinHeight(0)
```

### `ScrollBoth(c *ui.Context, o ScrollBothOptions; content func())`

ScrollBoth scrolls content sideways and down, as a canvas or a wide table does.

```go
var st ui.ScrollState // held by the host, so both offsets survive a route swap
layout.ScrollBoth(c, layout.ScrollBothOptions{State: &st}, func() {
	canvas(c)
}).FillWidth().Grow(1).MinHeight(0)
```

### `ScrollEdge(c *ui.Context, o ScrollEdgeOptions)`

ScrollEdge draws a bar's edge effect alone, for custom controls.

### `ScrollEdgeBar(c *ui.Context, o ScrollEdgeBarOptions; content func())`

ScrollEdgeBar floats a bar of controls over scrolling content's edge.

### `Scroller(c *ui.Context, content func())`

Scroller scrolls sideways; arrows move it a page.

### `Section(c *ui.Context, title string; content func())`

Section is a muted heading, growing divider and body.

### `Sheet(c *ui.Context, content func())`

Sheet is a centered paper page; it rises in.

### `Shelf(c *ui.Context, title string; o ShelfOptions; content func())`

Shelf is a titled sideways row with a see-all link.

### `Showcase(c *ui.Context, content func())`

Showcase centers content on a surface stage; content scales in.

### `SidebarLayout(c *ui.Context, open *bool; side func(); main func())`

SidebarLayout puts a side column by main; side springs open.

### `SplitPane(c *ui.Context, size *float32; first func(); second func())`

SplitPane sets two panes side by side; *size is the first's width in DIPs.

### `SplitPanePercent(c *ui.Context, share *float32; first func(); second func())`

SplitPanePercent is SplitPane with *share the first pane's share of the

### `SplitStack(c *ui.Context, size *float32; first func(); second func())`

SplitStack holds two panes stacked; *size is the first's height in DIPs.

### `SplitStackPercent(c *ui.Context, share *float32; first func(); second func())`

SplitStackPercent is SplitStack with *share the first pane's share of the

### `Spoiler(c *ui.Context, o SpoilerOptions; body func())`

Spoiler cuts body at MaxHeight, fading its last lines out, and adds a

### `Stack(c *ui.Context, gap float32; content func())`

Stack is a column gapped in theme units; size animates.

### `Stage(c *ui.Context, w float32; h float32; content func())`

Stage scales fixed-size content to fit, letterboxed; scale springs.

### `StickyHeader(c *ui.Context, header func(); content func())`

StickyHeader tops a scroll; its shadow fades in once scrolled.

### `Tiles(c *ui.Context, size float32; items []func())`

Tiles lays square tiles in a wrapping grid; tiles lift.

### `Toolbar(c *ui.Context, fn func())`

Toolbar is the design system's action row for the controls fn builds, the styled

### `VDivider(c *ui.Context, )`

VDivider is a vertical hairline growing from center.

### `Well(c *ui.Context, content func())`

Well is a sunken box; its content fades in.

## 类型

### `type BentoTile { Cols, Rows int; Content func() }`

### `type ContainerOptions { MaxWidth float32 (MaxWidth is 64 rem when zero.) }`

### `type CornerSpot { int }`

### `type DividerOptions { Label string (Label sits on the line's center when set.) }`

### `type DockSide { int }`

### `type HolyGrailSlots { Header, Nav, Main, Aside, Footer func() }`

### `type PageHeaderOptions { Subtitle string (Subtitle shows under the title when set.); Actions func() (Actions fill the header's end when set.) }`

### `type RailItem { Icon, Label string }`

### `type ScrollAreaOptions { Horizontal bool (Horizontal scrolls sideways; the wheel moves it too.); Gap float32 (Gap spaces content out along the axis that scrolls.); KeepBars bool (KeepBars leaves the scrollbar on screen.); State *ui.ScrollState (State keeps the offset outside the frame, e.g. across routes.); BarTop, BarBottom float32 (BarTop and BarBottom shorten the scroll bars, clear of overlays such as) }`

### `type ScrollBothOptions { Gap float32 (Gap spaces content out along both axes.); KeepBars bool (KeepBars leaves both scroll bars on screen.); State *ui.ScrollState (State keeps the offsets outside the frame, e.g. across routes.) }`

### `type ScrollEdgeBarOptions { Style ScrollEdgeStyle; Bottom bool (Bottom docks the bar at the bottom edge.); Height float32 (Height is the bar's height in DIPs; zero is 52.); Inset float32 (Inset is the bar's edge and side gap in DIPs.); Glass glass.Glass (Glass is the bar's material in ScrollEdgeGlass; zero is regular.); Color ui.Color (Color makes the bar less see-through over glass.); Uncolored bool (Uncolored leaves glass and blur bare, without Color.); Background ui.Color (Background is what content scrolls over; unset, the theme's.) }`

### `type ScrollEdgeOptions { Style ScrollEdgeStyle; Bottom bool (Bottom rises from the bottom edge, not the top.); Extent float32 (Extent is how far from the edge it reaches.); Background ui.Color (Background is what content scrolls over; unset, the theme's.); Color ui.Color (Color tints ScrollEdgeBlur, fading with it.); Uncolored bool (Uncolored leaves the blur bare, without Color.) }`

### `type ScrollEdgeStyle { int }`

### `type ShelfOptions { Action string (Action labels the link; "See all" when empty.) }`

### `type SpoilerOptions { Expanded *bool (Expanded is the caller-owned flag; nil keeps it with the element.); MaxHeight float32 (MaxHeight is the collapsed cut, 96 scaled DIPs when zero.); ShowLabel, HideLabel string (ShowLabel and HideLabel replace the toggle's words.) }`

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

