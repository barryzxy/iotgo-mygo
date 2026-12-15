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

BackLink 是箭头加标签；悬停会轻推它。箭头的滑动读一支跟随悬停信号

### `BottomTabs(label string; list []NavItem; active *int) ui.Element`

BottomTabs 是移动端标签；当前图标会弹跳。

### `Breadcrumbs(label string; path []string; chosen *int; o BreadcrumbsOptions) ui.Element`

Breadcrumbs 是一条路径；中间那几级会折叠起来。

### `ClosableTabs(label string; names *[]string; active *int; o ClosableTabsOptions) ui.Element`

ClosableTabs 是可关闭与添加的卡片标签。

### `CollapsibleNav(label string; list []NavItem; active *int; open *bool; o CollapsibleNavOptions) ui.Element`

CollapsibleNav 把侧栏收成图标。open 是一支镜像宿主 *bool 的信号；同一支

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

KeyHints 是内容页脚处的一串快捷键提示。

### `LanguageMenu(label string; langs []string; chosen *int; open *bool) ui.Element`

LanguageMenu 列出了语言并勾选了所选语言。

### `LoadMore(label string; shown *int; total int; item func(i int); o LoadMoreOptions) ui.Element`

LoadMore 显示项目和更多按钮。

### `MegaMenu(label string; gs []LinkGroup; picked *[2]int; open *bool) ui.Element`

MegaMenu 打开一个包含分组链接的宽面板。

### `MenuStrip(label string; menus []LinkGroup; picked *[2]int; opened *int) ui.Element`

MenuStrip 是一条标题带，点开它们各自的链接面板。

### `NavDropdown(label string; links []string; picked *int; open *bool) ui.Element`

NavDropdown 是一个链接，点开一叠子链接。

### `NavRail(label string; list []NavItem; active *int) ui.Element`

NavRail 是一条窄栏：图标下边带标签。选中存在一支镜像 *active 的信号里；

### `NavTree(label string; list []Node; chosen *string; open map[string]bool) ui.Element`

NavTree 是嵌套的链接，可以展开；open 装着文件夹的路径。

### `Navbar(brand string; links []string; active *int; actions func()) ui.Element`

Navbar 是品牌、链接与操作区；下划线会滑动。选中存在一支镜像 *active 的信号里，

### `PageIndicator(label string; page *int; n int; o PageIndicatorOptions) ui.Element`

PageIndicator 在箭头之间显示“3 / 10”；数字滚动。

### `Pager(label string; page *int; pages int; o PagerOptions) ui.Element`

寻呼机围绕“第 x 页，共 y 页”步进分页。

### `PagerDots(label string; page *int; n int; o PagerDotsOptions) ui.Element`

PagerDots 是页面的点；活跃的扩大。

### `Pagination(label string; page *int; pages int; o PaginationOptions) ui.Element`

Pagination 列出页码、中间留缺口；当前那一颗会被顶出来。

### `PillTabs(label string; names []string; active *int; o PillTabsOptions) ui.Element`

PillTab 是一种将药丸滑至所选选项的选项卡。

### `QuickLinks(label string; links []NavItem; picked *int) ui.Element`

QuickLinks 是一片会抬起的图标方块网格。指针悬停时方块抬起、影子加深：

### `RadialMenu(items []NavItem; o RadialMenuOptions) ui.Element`

RadialMenu 把工具藏在一颗圆形按钮后面。按下按钮，加号转成十字，工具在半圆里摊开；

### `RecentNav(label string; r *ui.Router; open *bool; o RecentNavOptions) ui.Element`

RecentNav 是后退、前进，外加一叠近期页面的菜单。

### `RelatedNav(title string; links []string; picked *int) ui.Element`

RelatedNav 是内容之后一列带标题的链接。每一行在指针悬停时把自己的箭头推一下：

### `RouterTabs(label string; r *ui.Router; pages []Page; page func(rt *ui.Route)) ui.Element`

RouterTabs 是 r 页面上的选项卡，可以滑动。

### `ScrollTabs(label string; names []string; active *int; o ScrollTabsOptions) ui.Element`

ScrollTab 是带有箭头按钮的溢出选项卡。

### `SectionSwitch(label string; names []string; active *int; section func(i int)) ui.Element`

SectionSwitch 是压在分节上的一段段开关；分节会滑动。

### `SegmentNav(label string; r *ui.Router; pages []Page) ui.Element`

SegmentNav 是一段压在页头上的分段开关，点它就往 r 里推对应那页。

### `SideNav(label string; list []NavItem; active *int) ui.Element`

SideNav 是一列目的地；高光会滑动。

### `Sitemap(label string; list []Node; picked *string) ui.Element`

Sitemap 是一叠嵌套的页面列表，逐行淡入。

### `SkipLink(label string; target *ui.Element) ui.Element`

SkipLink 在拿到焦点时展开，并把焦点移到目标上。

### `SortMenu(label string; keys []string; key *int; desc *bool; open *bool; o SortMenuOptions) ui.Element`

SortMenu 选择排序键和方向；箭头转动。

### `StepperNav(label string; steps []Step; current *int) ui.Element`

StepperNav 是带说明的竖排步骤；连接线会被填满。

### `Steps(label string; steps []string; current *int) ui.Element`

Steps 是由填充线连起来的编号台阶。

### `TOC(label string; headings []string; section func(i int); o TOCOptions) ui.Element`

TOC 把各标题列在它们的章节旁边；标记跟着滚动走。

### `TabBar(selected *int; items []TabItem; o TabBarOptions) ui.Element`

TabBar 在 *selected 上画标签，返回的 panel 就是那条带。宿主的回调直接接进引擎：

### `TabBarBadges(label string; names []string; counts func() []int; active *int) ui.Element`

TabBarBadges 是带计数角标、数字会滚动的标签。counts 是一个读数器而不是一片切片，

### `ToTop(label string; st *ui.ScrollState; o ToTopOptions) ui.Element`

ToTop 在滚过一截之后出现，把 st 滚回顶部。

### `TopBar(title string; o TopBarOptions; actions func()) ui.Element`

TopBar 是夹在后退与操作区之间的标题；标题之间交叉淡化。

### `UnderlineTabs(label string; names []string; active *int; o UnderlineTabsOptions) ui.Element`

UnderlineTabs 是一群标签，它们的下划线滑向被选中的那个。

### `VerticalTabs(label string; names []string; active *int; o VerticalTabsOptions) ui.Element`

VerticalTabs 是一列标签；指示条会滑动。

### `ViewSwitch(label string; view *int; o ViewSwitchOptions) ui.Element`

ViewSwitch 用图标在列表、网格、看板三种视图里挑一种。

### `WizardNav(label string; step *int; n int; o WizardNavOptions) ui.Element`

WizardNav 是后退、步骤点，以及下一步或完成。

### `WorkspaceSwitcher(label string; spaces []string; picked *int; open *bool) ui.Element`

WorkspaceSwitcher 从一片带头像的列表里挑一个工作区。

### `ZoomControl(label string; zoom *float64; o ZoomControlOptions) ui.Element`

ZoomControl 是减号、一个滚动的百分比、加号与适配。

## 类型

### `type BreadcrumbsOptions { Max int (Max 限定最多显示几级面包屑；为零时取 4。); More string (More 是给收纳被藏起来的那几级面包屑的菜单命名的文案。) }`

### `type ClosableTabsOptions { Add, Close, Untitled string (Add 是添加按钮文案；Close 与 Untitled 格式化名称。) }`

### `type CollapsibleNavOptions { Collapse, Expand string (Collapse 与 Expand 是折叠按钮文案。) }`

### `type CommanderOptions { Empty string (Empty 在无命令匹配时显示。) }`

### `type DrilldownOptions { Back string (Back 是返回上一级的行文案。) }`

### `type FilterBarOptions { Clear string (Clear 是清空全部按钮文案。) }`

### `type FloatingNavOptions { After float32 (After 是胶囊出现的下滚距离。) }`

### `type InfiniteListOptions { Loading string (Loading 是加载行文案。) }`

### `type KeyHint { Keys []string; Label string }`

### `type LinkGroup { Title string; Links []string }`

### `type LoadMoreOptions { Step int (Step 是一次点击多展示多少；零时取 10。); More string (More 是那颗按钮上的文案。) }`

### `type NavItem { Label, Icon string }`

### `type Node { Label string; Children []Node }`

### `type Page { Name, Path string }`

### `type PageIndicatorOptions { Back, Forth string (前后命名箭头。) }`

### `type PagerDotsOptions { Page string (页面名称为一个点； %d 是它的编号。) }`

### `type PagerOptions { Prev, Next, Format string (上一个、下一个名称箭头；格式写入页面。) }`

### `type PaginationOptions { Prev, Next, Page string (上一个、下一个名称箭头；页面命名一个页面。) }`

### `type PillTabsOptions { Placement TabPlacement; Justify TabJustify; NoSlide bool; Prefix func(); Suffix func(); Leading func(i int, size float32); Trailing func(i int, size float32) }`

### `type RadialMenuOptions { Stagger time.Duration (在处理工具时交错间隔 0 到 70 毫秒；零时 28 毫秒。); Radius float32 (Radius 是扇面伸出去的距离，44 到 104；零时取 68。); OnPick func(i int) (OnPick 使用刚刚选取的工具的索引运行。) }`

### `type RecentNavOptions { Back, Forward, Recent string }`

### `type ScrollTabsOptions { Back, Forth string (Back 和 Forth 命名箭头按钮。) }`

### `type SortMenuOptions { Ascending, Descending string }`

### `type Step { Title, Detail string }`

### `type TOCOptions { Title string (Title 放在这一串标题的最前面。) }`

### `type TabBarOptions { Label string (Label 是这份标签列表的无障碍名；留空即不命名。); Look TabLook (Look 选择如何标记当前标签。); Placement TabPlacement (Placement 是条带贴着走的那条边。); Justify TabJustify (Justify 沿标签条铺开标签。); Overflow TabOverflow (Overflow 是装不下的那些标签怎么处理。); Size TabSize (Size 缩放内边距与字形。); Gap *float32 (Gap 设置标签间距；nil 时用 theme。); ScrollState *ui.ScrollState (ScrollState 与调用方共享条带偏移。); KeepScrollbars bool (KeepScrollbars 让溢出滚动条留在屏幕上。); Closable bool (Closable 为每个标签加关闭按钮。); Addable bool (Addable 在标签后放添加按钮。); AddDisabled bool (AddDisabled 将添加按钮置灰。); NoSlide bool (NoSlide 就地绘制标记而非滑动。); TabStyle func(tab ui.Element, index int, selected bool) (TabStyle 在设定外观后样式化单个标签。); Layout func(root ui.Element) (Layout 设定标签条根节点尺寸。); TabLayout func(tab ui.Element, i int) (TabLayout 布局单个标签。); Prefix, Suffix func() (Prefix 与 Suffix 夹在整条条带两侧。); Leading, Trailing func(i int, size float32) (Leading 与 Trailing 夹在一个标签两侧。); Menu func(i int) func( *ui.Menu) (Menu 是这一个标签的上下文菜单。); BeforeLeave func(from to int) bool (BeforeLeave 否决用户请求的切换。); Changed func(i int) (Changed 在切换生效后运行一次。); Closed func(i int) (Closed 在用户请求关闭标签时带上该标签。); Added func() (Added 在按下添加按钮时运行。); AddMenu func(m *ui.Menu) (AddMenu 非空时把添加按钮变成菜单触发器：点击弹出宿主填的菜单，不再触发 Added。); MoreExtra func(m *ui.Menu) (MoreExtra 在溢出菜单列完全部标签后追加宿主条目（自带分隔线），仅 Overflow 为 TabOverflowScroll 时生效。); Close, Add, More string (Close、Add 与 More 是给操作按钮命名的文案。) }`

### `type TabItem { Label string (Label 给标签命名，也就是它的无障碍名。); Icon string (Icon 是摆在标签文字前面的那个 kebab 图标名。); Badge string (Badge 显示在标签旁。); Tooltip string (Tooltip 是悬停时读的那句；留空就取 Label。); Disabled bool (Disabled 使标签不可达。); NoClose bool (NoClose 让这一个标签不带关闭按钮。) }`

### `type TabJustify { uint8 }`

### `type TabLook { uint8 }`

### `type TabOverflow { uint8 }`

### `type TabPlacement { uint8 }`

### `type TabSize { uint8 }`

### `type ToTopOptions { After float32 (After 是往下滚过多少才让按钮现身。) }`

### `type TopBarOptions { Back string (Back 给后退按钮命名。) }`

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

TabSizeMedium 用的是条带自己的缩放。

### `TabSizeSmall `

