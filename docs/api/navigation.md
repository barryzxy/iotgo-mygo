# navigation

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccordionNav(label string; gs []LinkGroup; picked *[2]int; opened *int) ui.Element`

AccordionNav 一次只展开一组链接。

### `AccountNav(name string; image *ui.Bitmap; items []string; picked *int; open *bool) ui.Element`

AccountNav 是点头像打开账户菜单。

### `AnchorNav(label string; sections []string; section func(i int)) ui.Element`

AnchorNav 是跳到下方对应章节的节链接。

### `AppSwitcher(label string; apps []NavItem; picked *int; open *bool) ui.Element`

AppSwitcher 从图标按钮打开应用网格。

### `BackLink(label string) ui.Element`

BackLink 是箭头加标签；悬停会轻推。箭头滑动读

### `BottomTabs(label string; list []NavItem; active *int) ui.Element`

BottomTabs 是移动端标签；当前图标会弹跳。

### `Breadcrumbs(label string; path []string; chosen *int; o BreadcrumbsOptions) ui.Element`

Breadcrumbs 是路径；中间会折叠。

### `ClosableTabs(label string; names *[]string; active *int; o ClosableTabsOptions) ui.Element`

ClosableTabs 是可关闭与添加的卡片标签。

### `CollapsibleNav(label string; list []NavItem; active *int; open *bool; o CollapsibleNavOptions) ui.Element`

CollapsibleNav 把侧栏收成图标。open 存在 signal

### `Commander(label string; commands []string; chosen *int; o CommanderOptions) ui.Element`

Commander 是可搜命令列表；高亮会滑动。

### `DockBar(label string; apps []NavItem; opened *int) ui.Element`

DockBar 是底部坞；指针靠近时图标放大。

### `Drilldown(label string; list []Node; chosen *string; trail *[]string; o DrilldownOptions) ui.Element`

Drilldown 滑入子菜单；返回行可退出。

### `FileNav(label string; list []Node; chosen *string; open map[string]bool) ui.Element`

FileNav 是按类型带图标的文件夹树。

### `FilterBar(label string; options []string; selected *[]string; o FilterBarOptions) ui.Element`

FilterBar 是带清空全部的筛选 chip。

### `FloatingNav(label string; links []string; active *int; st *ui.ScrollState; o FloatingNavOptions) ui.Element`

FloatingNav 是滚过 After 后下滑的胶囊导航。

### `FooterNav(label string; gs []LinkGroup; picked *[2]int) ui.Element`

FooterNav 是标题下的多列链接。

### `IconToolbar(label string; groups [][]NavItem; used *[2]int) ui.Element`

IconToolbar 是带工具提示的图标按钮组。

### `InfiniteList(label string; count int; loading bool; item func(i int); more func(); o InfiniteListOptions) ui.Element`

InfiniteList 在接近末尾时请求更多。

### `KeyHints(label string; hints []KeyHint) ui.Element`

KeyHints 是footer of shortcut hints。

### `LanguageMenu(label string; langs []string; chosen *int; open *bool) ui.Element`

LanguageMenu 列出了语言并勾选了所选语言。

### `LoadMore(label string; shown *int; total int; item func(i int); o LoadMoreOptions) ui.Element`

LoadMore 显示项目和更多按钮。

### `MegaMenu(label string; gs []LinkGroup; picked *[2]int; open *bool) ui.Element`

MegaMenu 打开一个包含分组链接的宽面板。

### `MenuStrip(label string; menus []LinkGroup; picked *[2]int; opened *int) ui.Element`

MenuStrip 是bar of titles opening links。

### `NavDropdown(label string; links []string; picked *int; open *bool) ui.Element`

NavDropdown 是link that opens a panel of sublinks。

### `NavRail(label string; list []NavItem; active *int) ui.Element`

NavRail 是narrow rail: icons with labels under them. Selection lives in a。

### `NavTree(label string; list []Node; chosen *string; open map[string]bool) ui.Element`

NavTree 是nested links，expand; open holds folder paths。

### `Navbar(brand string; links []string; active *int; actions func()) ui.Element`

Navbar 是brand, links and actions; the underline slides. Selection lives in。

### `PageIndicator(label string; page *int; n int; o PageIndicatorOptions) ui.Element`

PageIndicator 在箭头之间显示“3 / 10”；数字滚动。

### `Pager(label string; page *int; pages int; o PagerOptions) ui.Element`

寻呼机围绕“第 x 页，共 y 页”步进分页。

### `PagerDots(label string; page *int; n int; o PagerDotsOptions) ui.Element`

PagerDots 是页面的点；活跃的扩大。

### `Pagination(label string; page *int; pages int; o PaginationOptions) ui.Element`

分页列出有间隙的页面；当前的流行音乐。

### `PillTabs(label string; names []string; active *int; o PillTabsOptions) ui.Element`

PillTab 是一种将药丸滑至所选选项的选项卡。

### `QuickLinks(label string; links []NavItem; picked *int) ui.Element`

QuickLinks 是grid of lifting icon tiles. A tile lifts and deepens its shadow。

### `RadialMenu(items []NavItem; o RadialMenuOptions) ui.Element`

RadialMenu 将工具隐藏在一个圆形按钮后面。按下按钮即可转动

### `RecentNav(label string; r *ui.Router; open *bool; o RecentNavOptions) ui.Element`

RecentNav 是back, forward and a menu of recent pages。

### `RelatedNav(title string; links []string; picked *int) ui.Element`

RelatedNav 是titled list of links after content. Each row nudges its arrow。

### `RouterTabs(label string; r *ui.Router; pages []Page; page func(rt *ui.Route)) ui.Element`

RouterTabs 是 r 页面上的选项卡，可以滑动。

### `ScrollTabs(label string; names []string; active *int; o ScrollTabsOptions) ui.Element`

ScrollTab 是带有箭头按钮的溢出选项卡。

### `SectionSwitch(label string; names []string; active *int; section func(i int)) ui.Element`

SectionSwitch 是segments over sections；the section slides。

### `SegmentNav(label string; r *ui.Router; pages []Page) ui.Element`

SegmentNav 是segmented header pushing r's pages。

### `SideNav(label string; list []NavItem; active *int) ui.Element`

SideNav 是column of destinations; the highlight slides。

### `Sitemap(label string; list []Node; picked *string) ui.Element`

Sitemap 是nested page list fading in。

### `SkipLink(label string; target *ui.Element) ui.Element`

SkipLink 在聚焦时打开并将焦点移至目标。

### `SortMenu(label string; keys []string; key *int; desc *bool; open *bool; o SortMenuOptions) ui.Element`

SortMenu 选择排序键和方向；箭头转动。

### `StepperNav(label string; steps []Step; current *int) ui.Element`

StepperNav 是vertical steps with descriptions；lines fill。

### `Steps(label string; steps []string; current *int) ui.Element`

台阶是由填充线连接的编号台阶。

### `TOC(label string; headings []string; section func(i int); o TOCOptions) ui.Element`

TOC 列出headings beside their sections; the marker follows scrolling。

### `TabBar(selected *int; items []TabItem; o TabBarOptions) ui.Element`

TabBar draws tabs over *selected; panel is the strip. 宿主 callbacks go。

### `TabBarBadges(label string; names []string; counts func() []int; active *int) ui.Element`

说明：TabBarBadges are tabs with count badges whose digits roll. counts is a。

### `ToTop(label string; st *ui.ScrollState; o ToTopOptions) ui.Element`

说明：ToTop appears past a scroll and scrolls st back up。

### `TopBar(title string; o TopBarOptions; actions func()) ui.Element`

TopBar 是title between back and actions; titles cross-fade。

### `UnderlineTabs(label string; names []string; active *int; o UnderlineTabsOptions) ui.Element`

UnderlineTabs are 标签 whose 下划线 slides to the 所选 one。

### `VerticalTabs(label string; names []string; active *int; o VerticalTabsOptions) ui.Element`

VerticalTabs are 标签 in a 列; the 指示器 slides。

### `ViewSwitch(label string; view *int; o ViewSwitchOptions) ui.Element`

ViewSwitch 选择a list, grid or board view by icon。

### `WizardNav(label string; step *int; n int; o WizardNavOptions) ui.Element`

WizardNav 是back, step dots and next or finish。

### `WorkspaceSwitcher(label string; spaces []string; picked *int; open *bool) ui.Element`

WorkspaceSwitcher 选择a workspace from a list with avatars。

### `ZoomControl(label string; zoom *float64; o ZoomControlOptions) ui.Element`

ZoomControl 是minus, a rolling percent, plus and fit。

## 类型

### `type BreadcrumbsOptions { Max int (Max 最多显示的屑数；为零时 4。); More string (More 是收纳隐藏屑的菜单文案。) }`

### `type ClosableTabsOptions { Add, Close, Untitled string (Add 是添加按钮文案；Close 与 Untitled 格式化名称。) }`

### `type CollapsibleNavOptions { Collapse, Expand string (Collapse 与 Expand 是折叠按钮文案。) }`

### `type CommanderOptions { Empty string (Empty 在无命令匹配时显示。) }`

### `type DrilldownOptions { Back string (Back 是返回上一级的行文案。) }`

### `type FilterBarOptions { Clear string (Clear 是清空全部按钮文案。) }`

### `type FloatingNavOptions { After float32 (After 是胶囊出现的下滚距离。) }`

### `type InfiniteListOptions { Loading string (Loading 是加载行文案。) }`

### `type KeyHint { Keys []string; Label string }`

### `type LinkGroup { Title string; Links []string }`

### `type LoadMoreOptions { Step int (Step 是shown per click；10 when zero。); More string (More 是the button's copy。) }`

### `type NavItem { Label, Icon string }`

### `type Node { Label string; Children []Node }`

### `type Page { Name, Path string }`

### `type PageIndicatorOptions { Back, Forth string (前后命名箭头。) }`

### `type PagerDotsOptions { Page string (页面名称为一个点； %d 是它的编号。) }`

### `type PagerOptions { Prev, Next, Format string (上一个、下一个名称箭头；格式写入页面。) }`

### `type PaginationOptions { Prev, Next, Page string (上一个、下一个名称箭头；页面命名一个页面。) }`

### `type PillTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(); Suffix func(); Leading func(i int, size float32); Trailing func(i int, size float32) }`

### `type RadialMenuOptions { Stagger time.Duration (在处理工具时交错间隔 0 到 70 毫秒；零时 28 毫秒。); Radius float32 (Radius 是the fan reach, 44 to 104；68 when zero。); OnPick func(i int) (OnPick 使用刚刚选取的工具的索引运行。) }`

### `type RecentNavOptions { Back, Forward, Recent string }`

### `type ScrollTabsOptions { Back, Forth string (Back 和 Forth 命名箭头按钮。) }`

### `type SortMenuOptions { Ascending, Descending string }`

### `type Step { Title, Detail string }`

### `type TOCOptions { Title string (Title heads the 列表 of 标题。) }`

### `type TabBarOptions { Label string (Label 是the tablist's accessible name；blank leaves it unnamed。); Look TabLook (Look 选择如何标记当前标签。); Placement TabPlacement (Placement 是the edge the bar runs along。); Justify TabJustify (Justify 沿标签条铺开标签。); Overflow TabOverflow (Overflow 是the policy for tabs，do not fit。); Size TabSize (Size 缩放内边距与字形。); Gap *float32 (Gap 设置标签间距；nil 时用 theme。); ScrollState *ui.ScrollState (ScrollState 与调用方共享条带偏移。); KeepScrollbars bool (KeepScrollbars 让溢出滚动条留在屏幕上。); Closable bool (Closable 为每个标签加关闭按钮。); Addable bool (Addable 在标签后放添加按钮。); AddDisabled bool (AddDisabled 将添加按钮置灰。); NoSlide bool (NoSlide 就地绘制标记而非滑动。); TabStyle func(tab ui.Element, index int, selected bool) (TabStyle 在设定外观后样式化单个标签。); Layout func(root ui.Element) (Layout 设定标签条根节点尺寸。); TabLayout func(tab ui.Element, i int) (TabLayout 布局单个标签。); Prefix, Suffix func() (前缀 and 后缀 flank the 整 条带。); Leading, Trailing func(i int, size float32) (Leading and Trailing flank one 标签。); Menu func(i int) func( *ui.Menu) (Menu 是tab's context menu。); BeforeLeave func(from to int) bool (BeforeLeave 否决用户请求的切换。); Changed func(i int) (Changed 在切换生效后运行一次。); Closed func(i int) (Closed 在用户请求关闭标签时带上该标签。); Added func() (Added 在按下添加按钮时运行。); AddMenu func(m *ui.Menu) (AddMenu 非空时把添加按钮变成菜单触发器：点击弹出宿主填的菜单，不再触发 Added。); MoreExtra func(m *ui.Menu) (MoreExtra 在溢出菜单列完全部标签后追加宿主条目（自带分隔线），仅 Overflow 为 TabOverflowScroll 时生效。); Close, Add, More string (Close、Add 与 More 是 operation buttons 的文案。) }`

### `type TabItem { Label string (Label 是 tab and is its accessible name 的文案。); Icon string (Icon 是kebab icon name before the label。); Badge string (Badge 显示在标签旁。); Tooltip string (Tooltip 是the hover text；Label when blank。); Disabled bool (Disabled 使标签不可达。); NoClose bool (NoClose leaves this 标签 无需 a Close 按钮。) }`

### `type TabJustify { uint8 }`

### `type TabLook { uint8 }`

### `type TabOverflow { uint8 }`

### `type TabPlacement { uint8 }`

### `type TabSize { uint8 }`

### `type ToTopOptions { After float32 (After 是how far down the button appears。) }`

### `type TopBarOptions { Back string (Back 是 back button 的文案。) }`

### `type UnderlineTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(); Suffix func(); Leading func(i int, size float32); Trailing func(i int, size float32) }`

### `type VerticalTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(); Suffix func(); Leading func(i int, size float32); Trailing func(i int, size float32) }`

### `type ViewSwitchOptions { List, Grid, Board string }`

### `type WizardNavOptions { Back, Next, Finish string }`

### `type ZoomControlOptions { Min, Max, Step, FitTo float64; Out, In, Fit string }`

## 常量

### `TabJustifyAround `

### `TabJustifyAuto TabJustify`

TabJustifyAuto 保持每个条形自己的传播。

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

TabLookLine 为所选标签加下划线。

### `TabLookSegment `

### `TabOverflowNone `

### `TabOverflowScroll TabOverflow`

TabOverflowScroll 滚动条带并加菜单。

### `TabOverflowWrap `

### `TabPlacementAuto TabPlacement`

TabPlacementAuto 保持每个条形自己的边缘。

### `TabPlacementBottom `

### `TabPlacementLeft `

### `TabPlacementRight `

### `TabPlacementTop `

### `TabSizeLarge `

### `TabSizeMedium TabSize`

TabSizeMedium 是the bar's own scale。

### `TabSizeSmall `

