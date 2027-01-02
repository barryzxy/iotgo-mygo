# 更新日志

本文件记录 iotgo-mygo 设计系统库对外可见的变更，供宿主应用（tmai-iotgo-* 系列）
在升级依赖时对照。遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)
分组，版本号遵循[语义化版本](https://semver.org/lang/zh-CN/)。

本库当前不打 tag，宿主以伪版本（pseudo-version）锁定；升级时对照「破坏性变更」
一节决定是否需要同步改调用点。

## 未发布

### 破坏性变更

- **快捷键引擎提层**：快捷键解析从 `components`/`button` 抽出为顶层包 `hotkey`（平台判定、修饰键序、键名本地化都在此）。`button.ShortcutButton` 的入参由「修饰键 + 主键分离」改为单一 `keys string`（如 `"mod+s"`），格式化交回 `hotkey` 按平台渲染。宿主原先手拼修饰键文本的调用点需改传规范串。
- **六个件名对齐 MyGo 原生名**：`input.TextBox`→`input.TextInput`、`input.AutoTextArea`→`input.TextArea`、`input.Suggest`→`input.Autocomplete`、`form.FieldBox`→`form.Fieldset`、`choice.OptionGroup`→`choice.RadioGroup`、`data.GridList`→`data.GridView`。只改确证的薄封装：语义不同的领域件（`input.MultiCombo`、`navigation.AccordionNav`、`layout.Scroller`、`layout.ScrollArea`、`data.PropertyGrid` 与各 `input.*_field`）一律不改。旧名不留别名也不留委托，`Options` 类型名随件名同改，宿主需跟着改调用点。
- **`button.ShortcutButtonOptions.Variant` 移除**：本件改为委托 `button.Button` 绘制，键帽样式由键形决定（裸键贴左上角、组合键不占脸），调用方不再选档。`Disabled`/`Platform` 不变，点击与听键的行为也不变。
- **`hotkey.Bindings.Dispatch()` 不再返回触发的动作 ID**：MyGo 1.0 的快捷键是注册式的（`ui.Shortcut(mods, key, fn)`），键在输入事件里回调而不在绘制轮里轮询，派发那一刻根视图早已画完，没有值可回。宿主原先 `if b.Dispatch() != "" { … }` 的写法要改成把通知放进 `Action.Run` 自己发。注册随包住 `Dispatch()` 的组件一起失效，`Bindings` 内部加了键位表版本信号并在 `Set`/`SetKeys`/`ApplyOverrides`/`RestoreDefault`/`RestoreDefaults` 时自增，所以设置页改键会自动带着宿主重建、把注册换新；宿主不需要为此自己做刷新。
- **`overlay.MiniPlayer` 的 `progress` 由 `float32` 改成 `*float32`**：进度原先是装配那一眼的数，进度条那条 `ui.AnimateTo` 的读数里一个信号都没有，登记一趟就定住——后台把歌放到九成，屏上仍是装配那一刻的比例。改成绑定宿主指针后与同件的 `playing` 同一口径（内部走 `hostValue` 轮询镜像，越界夹在 0..1）。库内与八个宿主仓都没有别的调用点；挂过它的宿主把变量取址传入即可。
- **`shell` 的内容顶部让位不再看用哪个壳**：`Frame.inset()` 原先在 `Side != nil` 时直接返回 0，于是「plain 窗壳自动垫一段头部高、侧栏壳要宿主自己 `shell.Header()`、`SetPage` 的覆盖页也要自己垫」三套规矩并存。现在三种内容的顶部都由壳垫，`SetPage` 换上的整页也一样。已经自己垫过的宿主必须撤掉那一句，否则内容会被压低两倍头部高（tpm 的 `ui_main.go`、`tmai-iotgo-mygo` 同处，以及六桌 `routing.go` 的 `insets()`——后者本就在垫过一次的壳里又垫一次，用户中心顶上白空了约 100 DIP）。
- **markdown 的链接回调改回收布尔**（随 MyGo 1.0.0-beta.15）：`content.MarkdownOptions.OnLink`、`chat` 的两处消息件、`notebook` 转调的那一族由 `func(url string)` 改成 `func(url string) bool`——上游把「非空即独占」改成了「答 true 才独占」（beta.14 的 `follow()` 是 `case st.o.OnLink != nil:`，beta.15 是 `case st.o.OnLink != nil && st.o.OnLink(dest)`，回 false 才走内建那三条回退：滚 `#锚点`、开 `http/https/mailto`、其余忽略）。库里原有的适配器一律回 `true`，把 beta.14 的行为原样搬过来，不多做内建动作。**宿主必须跟着改签名**：自建 `*markdown.View` 并直接赋 `OnLink` 的那几处不走库的封装，`tmai-iotgo-network`/`-atcmd`/`-issh` 的 `noteOpenLink` 就是这一类；那里也该一律回 `true`，否则一条 `#锚点` 会被内建再滚一次，自造协议更可能被 `SafeToOpen` 放行到系统里。
- **本库 pin 抬到 MyGo 1.0.0-beta.15**：`go.mod` 的 `require` 抬了就行——`tool github.com/egoist/mygo/cmd/mygo` 那一句不带版本，跟着 require 走。宿主十五仓全部 `replace => ../iotgo-mygo`，所以抬自己那一行 `github.com/egoist/mygo` 就够了；没有 `replace` 的宿主要记住 MVS 取高者——库在 beta.15 而宿主仍 pin beta.14 时，编译用的是新版、本仓却按旧版期望写，两边对不上也不报错。beta.15 的破坏性变更共五条，逐条对本库与十五个宿主仓过了一遍，除上一条外只剩测试要动：`Element.Access` 与 `Tester.Access` 那棵内部树收成公开的 `Element.AccessText`/`Element.AccessChildren` 与几个查询，读无障碍树的测试改走本来就有的 `tt.AccessNamed(name)`（只有库内 `appkit.action_button_test.go` 的 `describe` 一处，宿主的帧测试早已用它）。其余三条本家族没有调用点，不需要改代码：自定义协议与 updater 的 HTTP 从 `mygo` 搬进 `protocol`/`plugins/updater`（没人注册过 `Protocol`/`ProtocolModule`/`FileServer`，也没人调 `UpdaterModule.SetHTTPClient`）、`NewEngineVideoPlayer` 改收 `ui.VideoEngine`（没人自建播放器）、`TreeElement` 的 `EstimatedRowHeight`/`MoveAnimation`/`Overscan`/`RowStyle` 改回 `*TreeElement[T, K]` 与 `NumberInput` 尾部追加可选 `...NumberInputOptions`（`color.Fields` 与 `form.NumberRange` 那四处仍是 `(信号, 下界, 上界, 步进)` 四个位置参数）。
- **`Tester` 的两处口径变了（随 MyGo 1.0.0-beta.15）**：不是签名破坏，却会让原本绿着的断言改口。一是 `Texts()` 现在把输入框里的内容也算一条文本（#3411），于是 `input.Autocomplete` 那个「选中之后列表该收起来」的测试恒红——选中的那条建议正躺在框里，`HasText("Apple")` 问的已经不是列表；改按名字点一下，点不到才算列表真没了。二是 `Tester.Now` 统一了测试时钟（#3414），`kit.Transitions` 的入场从信号落下那一刻就走，第一帧画出来时已经过了起点那一格；断言因此从「精确等于背景色」改成「还没到终点色」，问的是「入场是动起来的、不是一帧拍上去」。宿主若有靠 `HasText` 断弹层是否收起、或靠首帧断动画起点的测试，同一处要跟着改。
- **`theme.Options` 留空的三档改为「退回基线」**：`Accent` 传 nil、`FontSize` 留 0、
  `ThinScrollbars` 传 false 从前是「别动」（沿用 `c.Theme()` 上现有的值），现在一律退回
  基线——`theme.Base(明暗)` 再按当前桌面偏好走一遍，也就是 MyGo 自己会装的那一份。改的
  理由是这三档正是宿主设置面板表达「跟随系统」的方式，只写不回的话切回去没有任何反应。
  受影响的是「分批 Apply」的写法：先 `Apply(Options{FontSize: 17})`、随后
  `Apply(Options{Accent: &c})`，第二趟会把字号洗回系统值——把设置攒成一份完整 Options
  一次传（家族十五仓与 demo 都是这一套）就不会互相抵消。绕过 `Options` 自己
  `c.SetTheme` 调过字号或强调色、又每轮 Apply 的宿主，那两档会被盖掉：要么把改动写进
  `Options.Base`（给了 Base 就以它为准，库不越权），要么别再 Apply。本仓
  `tools/genshots` 那处「先 SetTheme(Base) 再 Apply(Options{})」已经改成带 Base，否则
  样张会跟着跑图那台机器的系统主色变脸。
- **`content.MarkdownOptions.LoadImage` 改收 ctx（随 MyGo 1.0.0-beta.20）**：上游 #4983 把 `ui/markdown` 的图片加载回调从 `func(url string)` 改成 `func(ctx context.Context, url string)`——没有视图还在等这个 URL、文档换了、或 `SetImage` 把 URL 顶掉时，那个 ctx 会被取消；同时每个 Options 限定并发、走 128 MiB 的 LRU 缓存，并新增 `Options.ClearImages()`（`ui/markdown/image.go:382`）。库里这一位直接透出 ctx 而不像 `OnLink` 那样包掉：包掉就等于替宿主丢掉取消与那份缓存。**多数宿主不用改**：把 `markdown.FileImages(dir)` 赋给**原生** `markdown.Options` 的调用点两边同变，一个字不动（本家族六处全是这一类）；只有往 `content.MarkdownOptions` 里塞自建 loader 的才要补上首参。附带一条安全加固：beta.20 的 `FileImages` 改用 `os.OpenRoot` 限定目录（`image.go:406`），指向该目录之外的路径从此读不到，原先依赖绝对路径的写法要改成递那个根目录。
- **本库 pin 抬到 MyGo 1.0.0-beta.20**：真正的破点只有一个发布说明没讲的事实——**`ui.Element` 是结构体不是接口**。beta.16 起 `ui.NumberInput`/`DecimalInput` 回 `*NumberInputElement`、beta.19 起 `ui.TimeInput` 回 `*TimeInputElement`，这些 typed element 既不能赋给 `ui.Element` 变量，也不能传给收 `ui.Element` 的函数（本库的 `kit.Change` 正是这一类）。库里一共改了 6 处，**但只有 4 处会编译报错**：`data/property_grid.go`、`datetime/business_hours.go` 两处、`datetime/date_time_picker.go` 是直接赋给 `ui.Element` 变量或递进收 `ui.Element` 的函数，编译器抓得住；而 `input` 的 CurrencyField 与 UnitField 那两处是递进 `wireChanged(root ui.Element, input any, …)` 的 `any` 参数——**编译完全干净，到运行时才在 type-switch 里 `panic`**（`TestCurrencyField` 与 demo 的 `TestGapLedger` 就是这么红的）。六个调用点一律取内嵌的 `.Element`，**公开签名除了下面 `LoadImage` 那一条外没动**。宿主抬同一版时千万别只 grep `NumberInput(` 看编译过不过：凡是这个返回值进了 `any`/`interface{}` 参数、或存进 `[]ui.Element` 那一类地方，`go build` 一声不吭，必须靠跑测试把它照出来。其余 breaking 对本家族零调用点：beta.17 的 `Element.DragAxis` 改可变参、beta.19 的 `ui.FindBar` 回 typed element、beta.16 的 `SplitElement.Label` 改回 `*SplitElement`；beta.18 没有 Breaking 段。两条不报错但会咬人的：一是 `Tester.Click` 新增遮挡判定（missEmpty/missScrolled/missClipped/missOutside/missScrollbar/missCovered，源头是 beta.18 的 #4530「按可见部分命中无障碍元素」），本家族工具条普遍带 `Overflow(Clip)`，于是按 label 点元素却恰好被滚动条或裁切挡住的用例会新红——修法是先把目标滚进视野再点，不是关掉断言；二是 beta.20 的 #4845 把**未跟踪读数的归因改到调用点**，装配轮里取一次、此后再也不跟的旧隐患会一次性报出来（本库就抓到 `code/diff_view.go` 那一处，见「修复」）。

### 新增

- **顶层 `mcp` 包：调试助手家族的 MCP 服务骨架上收入库**。把原先各支 `internal/mcpdev`
  里家族中立的部分——`Transport`（loopback HTTP、bearer、会话计数与回收）、`Options`/`Clamp`/`ClampMS`、
  那组中立措辞的 `Err*` 拒答、`Path`/`URL`、`Args`/`ParseArgs`/`Usage`、家族端口表 `Ports`/`DefaultPort`
  （含 `CheckPortRow`/`DocsAgreeWithPort`）、`SetupJSON`/`FillSkillDoc`、以及 `Call`/`Pending`/`State`/`Session`
  记录模型——收进库做单一权威。各支只留域适配：实现 `Engine` 接口的 `Core`、认得窗口的 `Host`、
  工具表与散文。库为此直接 `require github.com/modelcontextprotocol/go-sdk v1.9.0`（仅 `mcp` 这个叶子包引
  SDK；不调 `mcp` 的支只多一个间接依赖）。这是宿主拆掉 `internal/mcpdev` 镜像与 `synccore` 对账桥的前置。

- **`theme.Cast(layer) s.Attr`（投影梯子的唯一出口）**：把「一份语言 × 一层 × 明暗」的转换按
  `atomic.Pointer` 记下来，可以直接交给 `Element.Style`，不必调用点自己把 token 列表重编一遍。
  `theme.Paint` 现在就是 `el.Style(Cast(layer))`。记忆化的键是语言指针：`Use` 发布时把整份
  语言连同投影层都 `clone` 了一遍，旧的那份不会再被人改，所以指针相同就可以断定表未变。
  宿主原先手写 `s.Shadow(s.BoxShadow{…})` 的那一类单层纯黑投影，现在给一句
  `theme.Cast(theme.LayerCard)` 就能同时拿到明暗两档的墨色与半径。
- **`theme.AccentSoft()` / `AccentSoftHover()` / `AccentSoftPress()` / `AccentBorder()` /
  `AccentInk()`（强调色的派生角色）**：替掉库里三百多处 `s.Palette.Accent.Alpha(0.12)` 这类
  不分明暗的字面数。淡底那三档是 `s.LightDark` 成对的 token（浅色 .13/.18/.24、深色
  .20/.27/.34），按当帧主题解，换明暗不用重装配；描边与墨水读当帧主题、交回实色，所
  以跟 `Palette()` 一起走快照，换主题要把用到它那一块重画一轮。三档的升序由
  `TestAccentSoftLadder` 钉住。
- **`theme.Accents()` / `FamilyByName(name)` / `AccentFamily`（八套策展强调色族）**：
  Neutral/Violet/Blue/Green/Amber/Orange/Coral/Rose，每族按明暗各标定一支，接在
  `theme.Profile.Family` 与 `theme.Options.Family` 上，替掉「一颗 hex 明暗共用」。`Accents()`
  给副本，外部改不动内置表。
- **`theme.Inner(outer, pad)` / `InnerRadius(pad)`（同心圆角）**：外角 `outer`、内衬 `pad` 的
  容器里，贴边那一层该用的是 `outer - pad` 而不是同一个数；不这么算，嵌套两层的圆角会在
  角上打架（外层圆、内层方，或内层比外层更圆）。`InnerRadius(pad)` 按当前主题的圆角基准算，
  省得调用点再去翻 `Radius(RadiusMd)`。
- **`theme.Shares{Light, Dark}` 与 `SoftFill` / `RaiseFace` / `StrongLine` / `NudgeInk`**：把
  「两档各多少份额」做成一个类型，`sh.Mix(a, b, dark)` 在 Oklab 里走。四个预设分别是：面板
  与选中行的柔和填充、抬升面与底面的拉开、强调态的描边、以及把一支色往正文那边推一档。
- **`uitest` 公开包（测试助手）**：`uitest.Open(t, view, w, h)` 建的 Tester 在收尾时查 `Untracked` /
  `OwnedWrites` / `StaticEffects` / `StoreWrites` 四项报告，另有 `Padded`、`Find`（找不到就 Fatalf 并列出屏上
  文字）、`Click`、`Settles` / `Rests`、`Panics`、`Baseline` / `Cues`。库里 2604 次 `ui.NewTester` 只配 87 次
  反应性断言、宿主 1734 次只配 3 次：视图只装配一轮，读错了地方编得过也跑得动，只有这四项报告逼得出来。做成
  公开包而非 `internal`：二十个宿主经 `replace` 共用本库；它拖着 `testing`，所以只许 `_test.go` import，也不进 demo 目录。
- **`notebook.Book.NoteNew(title, body)`**：程序化新写一篇不挂宿主机的笔记——与
  `HostNoteNew` 共用同一条闸门与同一次 commit（NewNote / 来源 / 标题 / 正文四笔同落，
  中途关窗不留孤儿篇），区别只在不挂 host 标签。给没有台账的宿主用：串口台架的 MCP
  `save_note` 把测试结果记成一篇，那不是哪台设备的话而是这一趟测试的话。守卫
  `TestNoteNewWritesWithoutHostTag` 钉住「来源照写、host 标签一颗不挂」。
- **`SidebarOptions.ContentBehindHeader`**：与 `WindowOptions` 上那颗同名开关同一个作用，侧栏壳的
  内容也能要整页高度（封面、启动页那种要顶到窗口最上的页面）。从前只能靠「换一种壳」意外得到，
  现在想要就明说。
- **`kit.Hold` / `kit.TrackOpen` / `kit.Busy`（`appkit.Hold` 门面）**：宿主把整页包在
  `ui.DynamicOn(rev)` 里、通信口又在推 rev 时，下拉/菜单弹层会随旧作用域拆掉再建，
  看着就是「点开不停闪烁」。`Ident` 只保住开合状态，挡不住层的拆建。现在
  `choice.Select`（含 Dropdown / TreeDropdown / GroupedDropdown / MultiDropdown）、
  `overlay.hostOpen`（菜单/对话框/浮层共用）、侧栏 `side`、以及 `button.DropdownButton`、
  `navigation` 弹层、`feedback.Beacon`、`geo.RegionSelect`、`data` 行菜单、
  `form.HelpPopover`、`datetime.DateRangePicker`、`color.ColorPicker`/`ColorWell`、
  `input.MentionInput`、`account`/`desktop`/`shop`/`media`/`motion`/`marketing`/
  `social`/`typography.Footnote`/`content.VersionSelect` 等在造出 open 时 `TrackOpen`；
  宿主把 key 写成 `ui.DynamicOn(kit.Hold(rev.Get), …)`：弹层开着时 Memo 认为 key
  没变，整页不重装；合上后再把挡着期间积下的那一格补上。不改 MyGo，也不改 Select
  的导出签名。`notebook` 块菜单（`MenuBase`）与 `button.PopoverMenuButton` 等拿不到
  可与装配同步的 open、或开合在装配体外置位的，不登记 TrackOpen，避免 Hold 冻住后
  菜单仍按旧状态装配。
- **`data.GridTableOptions.Columns`**：把内核的 `Columns(*ui.Signal[ui.TableLayout])` 透出给宿主。
  内核每轮装配都重建 tableCore，拖出来的列序与列宽只有存在这份 signal 里才跨帧活下来；不传的表
  松手那一帧就回到声明值，看着像「拖了没反应」。宿主想落盘就在自己的 Effect 里读它（内核按列 ID
  记录，只在用户松手那一回写一次）。不传仍照旧工作，调用点无需改动。
- **`data.GridTableOptions.Grid`**：给每个单元格补右缘与底缘的细线，且**默认就画**——内核只在表头下画一条通栏线，
  十几列的表横滚之后只能靠对齐读「这一格属于哪一列」，而表头恰是先滚出视线的那个。开关是 `GridMode` 而不是 `GridLines bool`，因为零值得落在「画」上；嫌线糊的表写 `Grid: data.GridPlain` 要素面。
  线用绝对定位贴在单元格的边上（内核那十 DIP 横向内衬不影响它），表头那份由 `HeaderCell` 钩子补齐；底线归外框管的表（没传 `Fill`）不给末行补线，免得与外框底叠成 2 DIP 粗边。
  没写这个字段的调用点不改代码就会得到网格，这是本条的目的而不是副作用。

- **`notes` 笔记本真本与算式包**：把原本六个宿主仓各存一份、靠 `notes.sum` 与
  `drift_test.go` 手工对账的 `internal/notes` 上收到库。公开面照旧：`Library`/`Note`/
  `Folder` 与 `Store` 的读写合并、`Blocks`/`Outline`/`ConvertBlock` 的块级算式、
  `Flatten`/`MoveNote` 那棵摊平的树、`ParseWikiRefs`/`Backlinks` 的双链、
  `EncodeHostTag` 一族结构标签、`LibraryZip` 导出与 `SaveDraft` 草稿。
  定在第 1 层，只依赖标准库（外加 `golang.org/x/image` 的 webp 解码）而不碰 `theme`
  与任何控件：磁盘上那份库是各 app 共用的，多一个依赖就多一处「宿主装不上就读不了
  别人的笔记」的风险。源文件按本仓「每文件 < 500 行」的规矩从 13 个拆成 29 个
  （测试 15 拆 18），函数与字段一名不改；`drift_test.go` 是仓内对账用的，不随包上收。
  宿主接线后可删掉自己的 `internal/notes`、`notes.sum` 与 `make notes-check`/`sync-notes`
  那条通道；界面层（窗口、编辑器、渲染）另有一个 `notebook` 包在拆。

- **`software` 软件分享货架包**：把原本住在 `tmai-iotgo-modbus` 里的「平台软件展示 + 下载 + 安装」整页
  上收到库，六个宿主仓共用一份。公开面为 `New(Options) *Shelf` / `(*Shelf).Page()` / `(*Shelf).Take()` /
  `InstallPackage(path)`，外加 `ParseApps`/`ParseCatalog`/`SafeName`/`Fetch`/`VerifySHA256` 等纯函数与
  `Loading()`/`Releases()`/`Held()` 只读访问器（宿主的帧测试与接线测试要用，不必猜内部状态）。库不做的事
  一律注入：会话与三次 HTTP 往返走 `Cloud`——本包给出把 `Cloud` 那四个问题直接打到平台 upgrade 服务上的
  `NewPortal(PortalOptions)`，凭据只在发出那一刻经 `Token func() string` 取用，库自身不持有；`Origin(raw)`
  把更新端点截成服务自己的源，与取字节时的同源比对同一套截法；回主线程走 `Post`，落包目录走 `PackagesDir`
  （库不引 xdg 依赖），可信地址走 `Service`，文案走 `Words`（默认英文，宿主传 `T()` 覆盖），日志走 `Logf`，
  在文件夹里显示走 `Reveal`。把包交出去走 `Launch`，不传即 `InstallPackage`——它按 `LookPath` 现挑这台机器
  真装着的包管理器（apt/dnf/zypper/apk），向 pkexec 或有终端时的 sudo/doas 要权限，装不起来就回一句能抄进
  终端的命令，那句的模板是新字段 `Words.InstallHint`（宿主需补译）。开窗、标题、主题与 toast 仍归宿主：
  本包定在第 5 层，够不到 `shell`。货架左右分栏（左软件列表、右版本流），发布说明默认折叠三行，本机平台
  高亮描边，开口先按 `LocalTarget()` 筛一档、那一档没有发布就自己放宽成全部平台；Download 只落包，Install
  落包后交给上面那一条。两栏滚动位置由 `ui.NewScrollState()` 造而不是取零值——零值里那两个 signal 是 nil。

- **控件统一度量源**（`theme/control.go`）：`ControlPadY`/`ControlPadX`/
  `ControlMinHeight`/`ControlGap` 四档，把按钮、输入框、下拉触发框的内衬、最小高
  与竖排间距收拢到一处，默认即等高、成列有距。`button`/`input`/`choice` 已接入。
- **容器内边距六档**（`theme`）：`InsetBadge`/`InsetChip`/`InsetBar`/`InsetRow`/
  `InsetCard`/`InsetSection`，一档一个数、四边相同，取代散写的 `(5, 10)` 类数字。
- **图标尺寸 token**（`theme/iconsize.go`）：`IconSizePx`(16) 密集档、
  `IconSizeSmallPx`(14) 小档，收编原先散落在数百处的裸 `.Size(16, 16)`/`.Size(14, 14)`。
- **`layout.ControlStack`**：竖排一组控件，默认吃 `theme.ControlGap`，两按钮叠放
  不再贴成一整块。
- **`overlay.AnchorMenu`**：锚定菜单，替代原借用的 onevra `MenuButton`/`Menu`。
- **`choice.SwitchOnly`** 裸开关件与 `form.SettingsItem.Toggle` 快捷字段。
- **`icon`/`flag` 陈列件**、**`chat` 会话状态与玻璃输入区**、**`tmaitools` 小工具箱页与 `toolkit` 内置目录**（新增两个顶层包：`tmaitools.Page(section, tool, groups, PageOptions)` 画左栏分节、中栏列表、右面板区，最右留给宿主侧栏；`Tool`/`Group` 是注册表，宿主 append 一条即多一件，不必改页面也不必自画列表；`Builtin` 分九节自带四十七件：`RadixTool`/`ProgTool`/`BitmaskTool`/`CIDRTool`/`EndianTool`/`BCDTool`/`VarintTool`/`IEEE754Tool`/`HexDumpTool`/`CRCTool`/`URLTool`/`ColorTool`/`CaseTool`/`AsciiTool`/`CNAmountTool`/`ResistorTool`/`LedTool`/`DividerTool`/`LoopTool`/`BaudTool`/`RCTool`/`ParallelTool`/`PwmTool`/`ResistorPowerTool`/`JunctionTool`/`AwgTool`/`WireDropTool`/`TraceWidthTool`/`ViaCurrentTool`/`SmdCodeTool`/`ESeriesTool`/`TraceAmpsTool`/`BoardUnitsTool`/`CrystalTool`/`OpAmpTool`/`BuckTool`/`BatteryTool`/`ModbusFcTool`/`ModbusExTool`/`ModbusLrcTool`/`MqttTopicTool`/`OpcuaNidTool` 四十二块自摆的计算面板（值绑宿主指针，格子与读数随值重写，浮点那件镜像的是位串而不是 `float32`；dump 那件把一串十六进制摆成偏移、字节与正文三栏，每行只抄那几位字节；CRC 那件认六档 Rocksoft 参数，同一串字节另给十进制与「线上低字节在前」两行，一个字节都解不出来时不报数；URL 那件按浏览器那两档口径编百分号，一段值与整串地址并排摆出，反向严格解、解不开只把已解出的前半交回；大小写那件把同一段字并排摆成全大写、全小写、互换、标题、句首五份读数，五份都是读数、没有一个字写回宿主，撇号算词内、缩写里那个点不算句终；大写金额那件把一串数写成票据上的「壹佰贰拾叁元肆角伍分」，跨节的零、整与零分、角分四舍五入并进位到元都按那一套走，另给一行不带位置字的逐位大写供编号与序列号用——它吃字符串而不是 `float64`，所以 1.005 不会被浮点吃成 1.0049999，整数位超过十二位则报错而不是猜；程序员计算那件按 8/16/32/64 四档位宽做与、或、异或、非、移位与字节序反转，负数按补码进、结果另给有符号读法与置位数，位宽切到六十四位时那串二进制与十六进制仍按整宽补零以便按位对齐；网段那件一个地址配一档前缀，把网络地址、掩码、反掩码、首尾可用主机与主机数一次摆成七行读数，装不下一段的 CIDR 直接报而不是给半个答案；BCD 那件让十进制串与压缩 BCD 字节串来回，每字节两位、高半字节在前；varint 那件从一串字节里读出一个数、或把一个数写回串尾，另说用了几个字节与还剩几个字节没被吃掉；色值那件把一枚颜色并排摆成十六进制、rgb()、hsl() 与相对亮度，另配一块按宿主颜色涂的色样（块上没有字，那一句是它唯一的无障碍名），只在 alpha 真不满时才多出透明那一行，认 `#rgb`/`#rgba`/`#rrggbb`/`#rrggbbaa` 与 `rgb()`/`rgba()` 两种函数式共六种写法、解不开只报一句且不动宿主的色；ASCII 那件把一个码位摊成十进制、十六进制、八位位串、字形与三字母缩写，控制码另给 caret 写法（`^G` 就是 7）且能原样读回，下面 4×8 一方格可直接点选，档位切到「按字符读」时才写回宿主的码位，多字与超出一百二十七各报一句；色环那件把一个阻值摆成四环或五环，另给容差与它摊成的区间，`4k7`、`R47`、`0m5` 那几种把字母放在小数点该在的位置上的写法都认，环数装不下时报「太小／太大」而不是少画一环；限流那件按供电、灯压与目标电流算该要几欧，再到 E6/E12/E24 里往上取一颗买得到的标准值，另报取到之后实际流过的电流与功耗——往上取只会让灯暗一点，往下取是多给毫安，一颗烧掉的 LED 换不回那点亮度；分压那件把上下两臂分出的电压、分压比与这一串的漏流一次摆出，给了 ADC 满量程就多一行码字，算出的数越界照报而不裁到满量程——被裁掉的读数在屏上与真量到顶是同一张脸；回路那件把量程两端配上读到的电流，摊成工程量与量程百分比，另给取样电阻上的电压，0 mA 与 4 mA 分开报，因为停在量程零点的回路仍在取样电阻上留着一段压；波特率那件把时钟、目标速率与过采档位算成整数分频、实际速率与百分比误差，再把误差摊到整帧最后一位的采样点上，只给百分比说不出会不会破帧；一级 RC 那件电阻配电容（pF/nF/µF 三档），给时间常数、拐角频率与进到 1 % 以内要多久，τ 与 f 是同一个数的两种问法故一并摆出；串并联那件把一串阻值同时摊成并联与串结合计，另说读到几颗，小数写点、逗号算分隔，只写一颗就报而不是当成无穷大；PWM 那件把供电与占空比摊成平均电压，填了频率再多给一拍多长与通断各占多久，占空比越过 100 % 照报不夹回；额定那件按 U²/R 算一颗电阻吃掉几瓦，再对着 0402 到 2512 五档封装的额定点比一比，另给占比与这个阻值上的最大电压——额定值说的是热，超了不裁成「刚好」；结温那件把耗散功率乘热阻加到环境温度上，报结温与离上限还剩几度，余量是负的就把负号留着，抹成 0 等于说「还有一度」；AWG 那件把一档号数摊成线径、截面、圆密耳、每米电阻与就近的公制截面，只按定义式算不给载流——各家经验表能差出三倍，宁可让人去查自己那一行的出处；压降那件把单程米数乘二算回路电阻，报压降、占供电几成与损耗（把「来回」当「一根」是现场最常见的一半误差）；走线那件按 IPC-2221 由电流与允许温升反解截面积与线宽，外层内层与 0.5–3 oz 各一档，内层那句「要多近两倍宽」是这一件最想让人看见的数；过孔那件把孔壁剪开摊平成一段走线再接同一条曲线，算出 0.3 孔 25 µm 过得去 1.8 A——厂商手册那条经验式一代就上千安，显然少了一层单位换算，故不抄；贴片码那件把料盘上那三位数读成阻值（472 是 4.7 k、000 是跳线、4R7 是把点放在该在的位置），反向也只给一位放得下的最短串，EIA-96 那种两位加一档字母的写法明说读不出而不是猜成 470；取档那件把要的阻值折成 E6/E12/E24 上真买得到的一颗，另给上下邻与差了几成——往上取与往下取在这件里是两个答案；反查那件把已画好的线宽乘回铜厚交给同一条 IPC 曲线，读不出长度时四行读数一起撤，不留一行上一档的安培数；单位那件把一串带后缀的字摊成 mil、mm、µm、in 与 oz 五种写法，复数与逗号小数点都认，认不出的后缀报「不是长度」而不是当成密耳；晶振那件把 Cl 减杂散折成两颗对地电容，再往上取 E 档买得到的一对，第四行说的是装上去之后差了几皮法——频率牵引的账就在那一行；运放那件把同相与反相并排放，给倍数、分贝与输出，输入阻抗那一行按接法分开说（同相那一只由芯片定，本件不替它编一个数）；降压那件按输入输出电压、负载电流与开关频率算感量，另给占空比、纹波电流与峰值电流——要比额定电流留余量的是后一个数；电池那件把活动与休眠电流按占比摊成一个平均数再对容量比一比，读数把小时、天、月排在一行，纯休眠那一档另给一行；功能码那件把一个字节读成规范名、它的数据区与一次请求能带几个对象，置了高位就点破那是同一码的异常响应而不是新出的一码；异常那件把失败的功能码配异常字节摆成回帧头三字节、规范名与常见成因，07/09 那两个保留位与 0A 往上的厂商段由那句提示交代；LRC 那件给一串载荷算 ASCII 帧的校验，连着补好的整帧与带 CRLF 的一行各给一行可抄，反向验一帧自带的校验时把算出的与帧里的并排报而不是只丢一句「不对」；主题那件把主题与订阅过滤器并排，数层数与 UTF-8 字节数、判命中与否，通配符没占满一层、`#` 不在末位、开头撞见 `$` 各报一句；节点 ID 那件把 `nsu=` 与 `svr=` 一起拆开，`i=`/`s=`/`g=`/`b=` 四种标识各说各的读法，命名空间没写时照实报 0——两张表的规范名与成因另走 `Terms` 交宿主翻译，键是库内那一句原话），加上面板直接接 `code` 现成那几块的 Base64/JSON/SHA-256/Unix 时间/正则测试。页面与那四十二件在 `tmaitools`（tier 5，与 `code` 同层），把两边拼成一份目录的 `toolkit.Builtin()` 在上一层（tier 6）——同层不许互相 import，拼合因此站不进 `tmaitools`；只要页面不要内置目录的宿主直接 `tmaitools.Page` 自己拼 `Group`。用法见 `tmaitools/README.md` 与 `toolkit/README.md`）。
- **`data.VirtualList`** 增加 `State`（滚动与选中交回宿主持有）与
  `VirtualListOptions.RowPadding`（宿主调行间距）。
- **`data.VirtualList`/`data.Tree` 增加 `Submitted`**：回车或双击一行即提交，与
  `data.Table`/`data.GridTable` 的 `Submitted` 同名同义，选择器就此省掉「先点选中、
  再点载入」两步。`Tree` 只在叶子行说话：文件夹的两击该发生的是开合，不是载入一份
  不存在的内容。双击会把 `Picked` 报两次（第一击把光标放好、第二击才交出去），宿主
  须拿它当幂等的选中，只在 `Submitted` 里做一次性动作。
- **`data.VirtualList`/`data.Tree` 增加 `Keys` 钩子与左右键折叠**：`VirtualListOptions.Keys`
  让宿主在列表动光标之前接键盘，返回 true 即这键归宿主；`Tree` 用它接住目录行上的
  Left/Right——Right 摊开关着的、Left 折上开着的，与点箭头报同一个 `Folded`，已是要的
  样子就把键还给列表（回父行、进子行仍是光标的事）。滚到深处收放目录不必再摸箭头。
- **`docs/api` 可选带一段示例**：件写 `Usage:` 加 tab 缩进代码，`demogen -api` 把它
  抽成 `go` 代码围栏。示例住在源码注释里，`go doc` 与生成页看到的是同一段，不再养副本；
  已给 `button.Button`/`input.TextInput`/`overlay.AnchorMenu`/`layout.ScrollArea`/
  `form.SettingsPage` 五件补上（它们是宿主 `ui_kit.go` 的底座）。
- **键形分档**（`hotkey/kind.go`）：`Kind`/`IsBare` 把键串判成 `ShapeNone`/`ShapeBare`/
  `ShapeChord`，全库只有这一处数加号；`Plain` 渲染成一行文本（Other 上 `Ctrl+Shift+K`、
  Apple 上 `⇧⌘K`），`Tip` 拼出「保存 (Ctrl+S)」给 tooltip 与无障碍名。
- **快捷键动作表**（`hotkey/action.go`、`hotkey/bindings.go`）：`Action`/`Bindings` 收下
  一个动作的键串、标题与回调，`Dispatch` 集中派发（裸键自带文本焦点守卫），另有
  `Conflicts` 查重、`Overrides`/`ApplyOverrides` 存取改动、按键串给某个动作取键帽
  （`Caps`）与取 tooltip（`Tip`）。控件不再各自轮询 `c.Shortcut`——它是消费式的，
  两处各听一半必有一处永远收不到。
- **组合键悬浮揭示**（`hotkey.Float`）：按住揭示键（默认 Alt，`SetRevealMods` 可换、
  设 0 关掉）时把键帽用 `ui.Overlay` 浮到控件下方，不参与布局，所以不按时什么都不画、
  按住时整排工具条也不抖。`hotkey.Options.Color` 让键帽跟随控件前景色取色。
- **裸键角标**（`hotkey.Badge`）：裸单键整颗落在控件脸内的左上角，角对角落位、
  一律不带外框（框会让它比标签更抢眼）。走 `ui.Overlay` 不参与布局，所以标签一个字
  不挪、控件宽高不因录了键而变。`hotkey.Options.FontSize`（零值 12）让角标用 10 号
  小字，`hotkey.Options.Tight` 去掉键帽自身的内衬与最小宽度——角标已经贴到角上，
  那一圈留白只会把字推向标签。`Caps` 的 `Outlined` 边框改为跟随 `Options.Color`，
  实心脸上不再画出暗边。
- **`button.ButtonOptions.Keys` / `IconButtonOptions.Keys`**：按钮直接挂键串，画法归上面
  那套分档——裸单键进左上角角标（看见就能按），组合键退到 tooltip 并在按住揭示键
  时浮出。图标方格的脸归图标，任何键形都不挤进去，只走 tooltip 加悬浮。
- **`components.ActionButton`**：表驱动的动作按钮，标签、键串、禁用态、点击要做的
  事四样一律从 `hotkey.Bindings` 里那条 `Action` 取。宿主原先要拼四处：标签抄一遍、
  `ButtonOptions.Keys` 抄一遍、`btn.Disabled` 再判一遍、点击回调里又跑一遍动作——用户
  改键后总有落后，「脸上灰着但处理器照跑」也由此漏出。现在点击跑的就是 `Dispatch`
  跑的同一个 `Run`，一个动作只有一处实现。本件不听键，派发仍只归 `Bindings.Dispatch`。
- **`hotkey.Action.Available()`**：把「此刻能不能做」由包内私有的 `on()` 提成公开面，
  派发端决定听不听键、`ActionButton` 决定灰不灰都读它，两边不会分叉。
- **`hotkey.EditsField(key)`**：判定一个裸键落在打字焦点上时会不会真动到那个字段。
  `Bindings.Dispatch` 原先在 `FocusTakesText` 时把所有裸键一并让路，可那道闸只看焦点
  吃不吃文本、不看按下的是哪个键——F1 既写不进内容也挪不动光标，却照样被让掉，于是一
  排输入框就让整个窗口的功能键失灵。现在功能键与 Insert 例外，其余照旧让路：宁可动作
  不触发，也不丢用户正在打的字。
- **键名表补上 insert 与五个标点**（`quote`/`backquote`/`bracketleft`/
  `bracketright`/`backslash`）：表里缺一个名字不报错，只是 `Binding` 解析不出来，于是
  绑到那个键上的动作既不听键也不画键帽。宿主的录制器把这些键都提供给用户，`Format`
  现在也拼得回同一个名字。
- **`data.GridTableOptions.KeepBars`**：让网格的横竖滚动条常驻。内核默认只在指针悬停
  在滚动容器上时才显形，于是「这张表还能横向滚」这件事根本看不见——被裁掉的最后一列
  读起来就像表只有这么宽。宿主想要条一直留着的，传这一个开关即可，不必再摸 frame 里面
  那件 list（`GridTable` 返回的是 frame root，内层够不着）。默认零值不变，仍旧悬停显形。
- **`input.IntegerFieldOptions.NoLabel`**：不画框上方那一行字段名。`label` 仍然是件与
  两颗箭头的无障碍名，只是不再占一行——工具条那种一行摆完的格子靠它上到同一条脸高
  （原先无论宿主多挤，字段名都要再画一行，整条被撑成两行）。默认零值不变，照旧显示。
- **`input.IntegerFieldOptions.OutOfRange`**：越界时那句提示的说法（调用方文案，留空则由件
  按 `Min`/`Max` 拼一句，形状与 `PortField` 那句相同）。`IntegerField` 原先对越界的草稿只做
  不说：那几位留在框里、值一动不动，直到失焦才回读成旧值——现场把它读成「这个数不让设」，
  于是一遍遍重打同一位（把出厂上限较低时卡住的那个数往上改就是这么回事）。现在框边与下面
  那一行跟着框里的字变红并报出区间，回到界内就撤掉；`Help` 只在没毛病时占那一行，
  调用方传了 `Error` 仍以它为先。删空不报，与 `PortField` 同一条口径。
- **`input.IntegerFieldOptions.NoRangeWarn`**：连越界那句默认话也不拼，格子只染框边、底下不长
  第二行。`OutOfRange` 刚加完就露出另一头的坑：与下拉、按钮挤在同一条脸高上的整数框（靠
  `NoLabel` 才上得来那一排）多打一位就会把整条工具条撑成两行，那一格本就没地方摆一句说明。
  红边不占高度，所以不受这个开关影响；调用方自己给的 `Error`/`Help` 也不归它管。
- **`shell.SidebarOptions.HeaderActions`**：把宿主的一排控件摆进带侧栏外壳的头部右端。
  那一行原先只有 `SideHeader` 与 `ContentTitle` 两格，宿主想把「谁登录了」「再开一扇窗口」
  那几颗放到顶栏就没落点，只能挤在标题那一行里自算位置。现在它画在 content-title 之后：
  那行本身 `Grow(1)`，所以尾部天然贴住头部右端，且仍在自绘标题栏按钮让出的边线之内；
  与普通窗口共用同一个画法（`headActions`），不会两种窗口各写一份间距。不传时那一行
  根本不画。摆什么、点开哪扇窗仍归宿主，壳只管位置。
- **`(*Shelf).SetWords(Words)`**：换语言时把新词交回已经建好的货架模型。`Options.Words`
  是 `New` 一次性快照下来的，宿主切完语言若不交回，已经开过的那一页会停在上一门语言；
  而重建模型会连带丢掉这一轮已落地的包、两个筛选和两栏的滚动位置。空着的词照
  `New` 退回英文默认，改完推一轮 rev，那一扇自己重画。
- **`software.Options.CacheDir` / `software.Words.LastRead`（新增 `software/cache.go`）**：
  货架把上一次读到的答案写进宿主给的目录，下次开窗先摆那份、后台照旧重读，读完替换并
  回写。原先每次开窗都要串行跑完「100 条一批、最多 10 批」的发布流，几秒才落第一
  张卡；六桌共用这一个库，宿主接一行 `CacheDir` 就同样秒开。三条界线定住它：只记没有
  筛选的那一条流与软件列表（带筛选的一趟短到看不出短），绝不记 ticket（分钟级过期，留着
  就把按下下载变成失败），文件里写着来源 `Service`（换了升级地址就不认上一座服务器的软件）。
  超过 `cacheReleases` 条就截断并标 partial，页上用同一句提示说它是短的。工具条第二行多一句
  「Last read %s」：当天到分、往后到日，因为秒开的那一页更要把旧话说在前面，不然旧货架看着
  就是当前货架。不传 `CacheDir` 时行为与从前一模一样，只是每次都还得等。
- **`overlay.ModalOptions.WidthOf`**：把弹窗面板的封顶宽接成宿主的读数，给了它则 `Width` 作废。
  `Width` 是 `float32`，只在装配那一轮读一次；而弹层开着时宿主的 `kit.Hold` 会冻住那一块
  重装配，于是拖角缩放这类「开着还在改宽度」的弹窗改的是字段，面板却不动。把整扇拆装
  一遍能让宽度跟上，但会重放 `kit.Arrive` 的入场动画，正是 `Hold` 要挡的那一下闪。底座把
  读数交给 `s.MaxWidth` 绑住，样式跟着它读的信号走，树不动。零读数按主题的顶宽算，与
  `Width` 为零同一条口径；不传时与从前完全一致。

### 修复

- **diff 视图的增删统计停在装配那一刻**：`code/diffFrame` 原先在装配轮读一次 `editor.DiffState.Stats()`，把两个数当常量填进文件栏那两颗 `+N`/`−M`。而 diff 是后台算完才填好 hunk 的，视图只跑一趟——于是比对结束时数字不会变，用户看到的是装配那一刻的旧数。改成把读数放进 `kit.Numeric(func() string{…})` 绑定：beta.17 的 #4615 起 `DiffState` 会通知绑定，`Stats()` 内含 track，所以数会跟着比对完成刷新；累加只按 hunk 走，每轮重算不贵。这条旧版就存在，是 beta.20 的调用点归因把它照出来的（`block` 三个用例与 `examples/demo` 的 `TestAutoRenderIsQuiet` 同时报 `diff_view.go:54`）。
- **窗口失焦时整页主题色褪成灰**：MyGo 的明暗基色主题都把 `InactiveAccent` 定成 `#71717a`，
  引擎在窗口不是活动窗口时按褪过的这一份绘制（`ui/windowstate.go` 的 `drawnTheme`，AppKit
  那一套）。于是应用刚打开、一下都没点的时候，主按钮、开关、页签选中态与 rail 图标全是一
  片灰，用户挑的那一族当场看不见，点一下才回来。库交出去的主题一律把这一支钉成当前强调色
  （`For`、`WithAccent`、`Base` 三个出口），导出签名不变，宿主重新编译就跟上；想回到原生
  行为的宿主，装完主题再把 `InactiveAccent` 写回那支灰即可。

- **设置页整页重装会弹回顶上**：`form.SettingsPage` 的两处 `layout.ScrollArea` 原先空着
  `State`，偏移由滚动件就地新建。而 MyGo 1.0 里 `.Key()` 只管无障碍命名、不保滚动位，
  重装配拆掉旧节点时偏移跟着一起没了——宿主换语言、换数据库文件、清缓存都会把设置页重装
  一轮（那些路径调的是宿主的代数信号），人正看着的那一行就弹回了顶上。库现在按
  {窗口, 宿主那根选择指针} 记一份跨装配的偏移表（`form/settings_keep.go`，口径同
  `choice/keep.go`：epoch 加 `ui.OnCleanup` 回收）：左栏一档、每个分类一档、搜索结果单独
  一档，所以切到一个没看过的分类从顶上开始、切回来仍停在原来那行；搜索框里敲的字同样
  活得过一轮重装（也是每趟新建一根信号、把旧那趟的字带上当初值，不把旧信号递过去）。
  导出签名不变，宿主不需要接线；原先那句「靠 `Key` 重置偏移」的注释是错的，已改口。

- **细滚动条开关切下去没反应**：`Options.ThinScrollbars` 原先只写不回，而 `For` 不带
  `Base` 时从 `c.Theme()` 派生——窗口上装着的多半就是上一轮 `Apply` 交出去的那份，
  于是滑块一旦变细就退不回去：demo 的主题页如此，十五个宿主仓设置页那一条也如此
  （它们的 `ThinScrollbars: thin == nil || *thin` 本来就指望这一档能关）。现在两个方向
  都写数，关掉退回基线的 `ScrollbarWidth`/`ScrollbarStyle`；退回只认库自己写下的那一组
  几何（2/10/1），宿主在 `Options.Base` 里自带的滚动条样式不会被抹掉。同一个根因下的
  `Accent`（传 nil）与 `FontSize`（留 0）一并改成退回基线，口径与代价见「破坏性变更」。
  `TestThinScrollbarsReverts` 与 `TestUnsetChoicesRevertToSystem` 钉住双向可逆。

- **中性阶梯改在 Oklab 里走**：面板、分隔线、悬停那一叠中性色原先用 sRGB 线性插值
  （`Mix`）生成，而 sRGB 的等步长不是感知等步长：中段（浅灰到中灰那几档）挤在一起、
  两头拉开，于是一排「隔一档」的面板在眼里隔得不均。改到 Oklab 后阶梯按亮度均匀分。
  观感会变：同一档灰比原先略深或略浅（中段变化最大），宿主无需改代码。
- **强调色的 hover/press 不再按主题明暗定向**：`WithAccent` 旧写法是「浅色主题一律
  压暗、深色主题一律抬亮」，可悬停该往哪边走取决于标签的字色而不是背景的明暗：
  浅色主题配琥珀、青这类亮强调色时标签是深字，一悬停底色反而变暗，那点对比当场被
  吃掉。现在两档都在 Oklab 里朝标签的对立面推（白字底下压暗、深字底下抬亮），
  `TestAccentHoverKeepsLabelContrast` 钉住「悬停后对比不低于静止」。
- **深色主题的强调淡底比浅色更浓**：库里三百多处直接写 `s.Palette.Accent.Alpha(0.12)`，
  同一份额压在浅色页面上刚好，压在深色底上几乎看不出来，于是深色主题的选中行、chip 底、
  focus 垫色一律比浅色弱一截。改成 `theme.AccentSoft()` 一族后浅色 .13 / 深色 .20。
  本刀已把核心包（`button`/`choice`/`data`/`overlay`/`navigation`）的调用点迁过；
  仍靠 alpha 连乘做动画的那一类（进度条、呼吸）故意不迁——它们改的是 token 的 alpha
  字节，换成成对 token 反而每帧吃一对 `LightDark` 额度（引擎只认 224 对且从不回收）。
- **深色主题的 Resting 与 Field 终于有抬升**：梯子内部曾自相矛盾——Overlay/Tooltip/Panel
  深色都给了外投影，Resting 与 Field 只留一条内缘，于是卡片与描边控件在暗底上贴地，
  组件为了看得见只好自己写纯黑——那正是库里一百二十多处投影不分明暗的由来。现在
  每一层明暗两档都有外投影，墨色从低到高 .28/.32/.35/.40/.45。
- **浅色主题的 Panel 不再与 Tooltip 同级**：两者曾共用 `medium` 那一份列表，五层梯子
  在浅色里只有三级——「拖拽面板」与「气泡」看着离底一样远。补一级 `tall`（半径 10 对 6）。
  深色那一级本来就由墨色分开（.40 对 .35），不必再动。
- **`tmaitools` 二维码那块白底是真写上了**：`qrFigure` 给容器写的 `s.Background(s.Color{R: 255, G: 255, B: 255, A: 255})` 是一个 `style.Color` 字面量，而 style 的属性只认构造函数置过 set 标志的值——字段填得再满也等于「没设」，那句底色从未生效（`internal/archtest/guard10_test.go` 守的正是这一形）。之所以看不出来：留白是位图自己逐格涂的（`qrEncode` 里 `img.Set(x, y, white)`），图铺满整块，白底由图供给而不是容器。改成 `s.RGB(255, 255, 255)`，容器这一层从此与注释说的一致——深色主题下把那块图缩到小于容器时，垫着的也是白而不是面板底色。
- **`software` 的一次 Linux 发布不再摆出这台机器装不了的行**：一次 `linux-amd64` 同时挂着 `.deb` 与
  `.rpm`，两行都叫 `installer`，而 `Installable` 原先只看 kind 与扩展名、服务端又按 `kind, id` 排序，于是
  Ubuntu 的第一颗「安装」把一个 `.rpm` 丢给桌面，只回「没有应用程序注册为处理此文件」。现在它改为「这台
  机器能不能装」：`local.go` 读 `/etc/os-release` 的 `ID`/`ID_LIKE` 定家族（认不出再看 `dpkg` 在不在），不合
  就只给「下载」，徽标写明格式，AppImage 仍对任何 Linux 开放；落包目录由 0700 放到 0755，家目录可进入的机器
  上 apt 的 `_apt` 沙箱才读得到那个文件（Ubuntu 默认把家目录设成 0750，那条提权提示属系统设置，与本包无关）。
- **`layout.TriPane` 在横排父级里塌成中间一条**：根 Row 只自报了 `Grow(1)`，而内核不把子件沿交叉轴拉
  满——放进一根 Row（`tmaitools.Page` 的根便是）时格内 `Height(Fill)` 解析不出来，三栏缩成中间一条。
  现另自报 `Height(Fill)`；实测它与 `Grow(1)` 并存时仍让出兄弟件占的那几 DIP，宿主不必跟着改。
- **`navigation` / `data` 把恒目标补间换成了跟随的样式绑定**：`Sitemap` 原先把宿主的
  `*picked` 抄成 `shown := *picked`，再用 `ui.AnimateColorTo` 把它涂成行色——那条读数里一个信号
  都没读到，宿主从外面换页时 `Checked` 与字色一起冻在装配那一眼。现在先经 `kit.MirrorPtr`
  镜像成信号，`Checked` 与 `s.TextColor` 都交成读数（`style.ColorValue` 本就接受
  `func() Color`，元素会跟着走），补间交给 `rowBase` 自带的 `Colors` Transition。
  `QueryBuilder` 的 join 药丸同属此类：`g.Any` 住在普通字段里，读数没有可跟的依赖，点了 Any
  亮的仍是 All；改成把件自己的改动代号 `rev` 读进 `on()`，两路颜色随之绑成读数。
  对外签名不变，只是不再每装配一轮多挂一条首轮即废的 `Watch`。
- **`chart` 去掉了每帧现造的恒目标补间**：`springs` / `eased` 原先给每个数据点新建一个
  `ui.AnimateTo` 再 `Peek` 它——`AnimateTo` 一建好就等于目标值（随后那条 `Watch` 才负责
  补间），`Peek` 抄到的就是终值，图上一个数也没缓动；而绘图闭包每帧都走一遍，于是每帧
  多出一批 `Animated` 和一批首轮读不到信号、再不跑的 `Watch`（demo 一轮巡检 3981 次命中即此）。
  现改为 `slices.Clone` 直接把值交回去，入场仍归 `growth` 与 `rampOf`。`Threshold` 超限点的
  底色、`ChartCard` 徽标的底色、`Funnel` 每段占首行的比例同属此类：目标由数据一次性定下，
  没有要跟的信号，直接涂值。同一口径后来又在包内钉出两处漏网的：`Pictogram` 里超出本行数值的空位走的是读数首行那条提前 `return`，首轮一个信号也登记不上，`AnimateColorTo` 便永久冻结在初值——改成直接涂 `s.Palette.Border`（那是 token，画进像素时才由主题填色，所以照样跟得住热切换），满位那一支读 `picked` 的压暗仍走补间；`Gauge` 摆针的角度由 `value / lo / hi` 三个装配期参数一次定下，套一层 `AnimateTo` 只每帧白造一个建好即终值的 `Animated`，真正每帧在动的是入场那条 `Keyframes`，故把比率降成常量。对外签名不变；换值要真想缓动，`Animated` 得活在绘图闭包外并在
  绘制期采样，不能在这类一次性读数里新建。
- **`data` / `home` / `agent` 把四颗件的宿主状态接进了信号**：`CardList` 把 `*chosen` 经本包的
  `host` 镜像成信号再读（原先 `shown := *chosen` 是装配那一眼的快照，`Checked` 与边框补间一起
  冻住——点了不亮、宿主从外面回填选中也不灭，点击还改成写镜像而不是写指针，值顺着 `Watch` 落回
  宿主的 `*chosen`）；`VersionList` 的行底色读数由 `cur.Peek()` 换成 `cur.Get()`（`Peek` 不建依赖，
  那条 `Watch` 首轮读不到信号就再不跑，恢复版本后 chip 跟上了、行底色停在旧行）；`Thermostat` 的
  弧色同样由 `k.Peek()` 换成 `k.Get()`（`k` 自己在跟 `targetSig`，但混色这一路没挂上依赖，调温之后
  弧长了颜色仍停在旧档位）；`AgentWelcome` 给 `*chosen` 起了 `extGen` 代号并把 `on` 包成读数（顺带
  把悬停先取成局部再判选中——`on() || bHot.Get()` 会在选中那颗上短路，悬停这一路从此不再参与）。
  对外签名不变。
- **`project` / `mail` / `data` 把四处的宿主指针镜像成了信号**：`TaskRow` 的勾选态、
  `Notification` 的已读态、`ExportMenu` 与 `RowActions` 的开合态，原先都直接在样式读数里
  写 `*done` / `*opened` / `*open`——视图只装配一轮，读数里一个信号都没有，于是勾了不亮、
  点不灭，弹层开着按钮还报收起（无障碍树的 `Checked` / `Expanded` 停在装配那一眼，读屏软件
  听得出菜单没开）。现在各经 `kit.MirrorPtr` 或本包的 `host` 接一手：件内点击写信号的（`data` 的两颗），
  值顺着 `Watch` 落回宿主指针；件内仍写宿主指针的（`TaskRow`、`Notification`），由轮询接回信号，
  两条路都是宿主在外面改指针也能跟上。`TaskRow` 的勾形从装配期的 `if` 改进了 `ui.DynamicOn`，
  删除线与 `Notification` 的字重则并进样式读数；`data.menu` 改为收调用方镜像好的那一路信号，
  没有在同件里再造第二份轮询。对外签名不变。同一处病在 `notebook` 的编辑态也有一次：大纲、刚敲的 `#` 的标题字号、底栏的行数字数与自动保存原先都锁在 `DynamicOn(rev)` 里，而打字不推 `rev`，于是一直敲到底既不落盘、也要切一次预览才列出新起的标题；现在这些改由编辑器自己的版本号与光标行驱动（一次 `ui.Effect` 记下，大纲与底栏各挂 `kit.Hold`），`notes.Blocks` 也与 `Outline` 共用 `headingLevel`——标题自成一块、只占自己那一行，切块与列大纲对「什么算标题」不再各说各话。同一颗滞后在工具条上还剩最后一处：「标题」那颗的名字与菜单里的对勾原先也在 rev 那一块里算，刚敲完 `## ` 它仍写着上一块的 Heading 1，现在与大纲、底栏挂同一格 key（`noteTextSeen`）只重装这一颗，块名单现算而不取 `nw.blocks`——重算那一份的 Effect 与这一格是同一次触发，谁先跑不保证，读缓存就慢一版。导出签名不变。
- **`dashboard.RangeBar` 的读数跟上了区间与对比开关**：日期文本、天数 chip 的单复数、
  Compare 的勾选态与图标读的都是装配那一眼的 `*start` / `*end` / `*compare`——翻一页屏上
  仍是旧日期，宿主把区间收成一天 chip 不转单数，按下 Compare 图标不换、无障碍树也不报选中。
  三只指针各经 `kit.MirrorPtr` 接成信号（点击写镜像，值顺着 `Watch` 落回指针），跨度与步长
  改为随信号现算（原先是装配期定死的 `span` / `step` 常量），Compare 的图标改用
  `ui.Icon(func() *ui.SVG{…})` 绑定，两个名字仍先过 `icon.Must`，缺图照样当场 panic。对外签名不变。同病的还有 `dashboard.Revenue` 的档位、`files.Conflict` 的三选一、`files.FileTypeFilter` 的类型 chip 与 `game.LevelPick` 的关卡格：点击写完宿主指针后调 `root.SetChanged()`，可内核的 `SetChanged` 只跑该元素登记的 `OnChange`、不重建子树，`Checked` 与亮色补间便一直停在装配那一眼（`FileTypeFilter` 再点同一颗也取消不掉）；现在选中态各进一只信号，依赖它的那一节包进 `ui.DynamicOn` 重画，`LevelPick` 点击时按关卡名重找位子，按下后关卡被重排也不会选错格。`button.CounterButton` 同样不能靠通知刷新数字，现经 `kit.MirrorPtr` 绑定计数文字，点击先写宿主再推信号并保留 `OnChange` 上报；连点与宿主外写都会换数字，外写不冒充用户通知。`agent.Branches` 也由同一只镜像驱动位次文字、group 名称与两端的禁用态，翻到端点再回退不会卡住，宿主外写同样跟随且不增加通知次数。`account.Passkey` 的图标、按钮文案和禁用态也跟随镜像重装，添加后不能重复提交，宿主回填可以复原，通知当场读到新值且只报用户动作。`agent.StopButton` 的禁用态与运行补间显式读取轮询信号，停止后重新运行能恢复按钮，点击仍只上报停止请求而不改宿主运行态。架构守卫仅拦同一函数中“带通知的回调修改宿主指针、外观却提前求值”的确证快照，保留事件透传、方法值和直接信号绑定；可变别名与跨函数数据流仍交人工审计。`choice.ToggleSet` 与 `OptionTiles` 的每项信号接回宿主切片的成员资格，替换、同长度回填与原地修改后勾选态均跟随，外写保持静默；`Likert` 的现有镜像也通过外写回归。`color.SwatchGrid` 把宿主换色接回下标信号，列表外颜色会清掉选中态，外写不增加通知或音效；静态色样与绑定色样共用底座，但不再登记没有信号依赖的 `Effect`。`HexField`、RGB/HSL/Oklch 三格、`ColorPicker` 与 `ColorWell` 也接回宿主换色：非法十六进制草稿不被轮询抹掉，三格把显示精度与原始分量分开，避免数字控件的格式化回流改写颜色或误报用户编辑，灰色色相与越界色度仍保留；取色关闭音效只认最终保留的用户选择，不把宿主覆盖算成取色。外写静默，用户编辑通知当场读到新颜色。`input.PercentField` 也接回宿主换值，轮询只替换真正外写后的文本，非法草稿与合法输入的原始写法仍保留；微调和输入通知当场读到新数值，外写不增加通知或音效。`datetime.BirthdayPicker` 的日期镜像同时同步年、月、日三格，同样天数的月份外写也能跟随；用户选择先落回宿主再通知，闰日切年仍夹到月末，并保留时间、纳秒与时区。`agent.Temperature` 与 `color.RecentColors` 把只读初值的信号换成宿主镜像，温度滑块、数值、档位和最近色选中环均接回外写，列表外颜色会清空选中环；外写保持静默，用户操作仍上报新值并保留原音效。`data.ColumnMapper` 的下拉 trigger 也接回 `track` 镜像，宿主从别处换映射时选中文字与箭头同轮跟随、清空退回 Skip；用户选择仍走 `Changed` 通知，外写不冒充。`desktop.UnifiedToolbar` 的搜索框由 `bind` 换成 `host`（`kit.MirrorPtr` 的双向桥），此前 `bind` 只管件往宿主这一回，宿主从别处换 `*query` 时输入框仍显装配那一刻的旧字；换桥后外写能隔一拍回到脸，用户敲键盘仍只报一次 `OnChange`，外写不冒充编辑也不响音效。对外签名不变。
- **`overlay` 仅剩的两笔巡检报告改成了本该的写法**：`NotificationPanel` 行首小红点的底色原先包在
  `AnimateColorTo` 里，可 `n.Unread` 是随 `groups` 传进来的快照、根本没有要跟的信号，补间只会把它
  记成「跑过一轮就再不跑」的效应；`WhatsNew` 取正文页码由 `at.Get()` 改成 `at.Peek()`——跟上翻页的
  是 `kit.Slide` 的 key（正文随 key 重挂），在重挂之外 `Get` 就是绑定外的裸读。对外行为不变。
- **`overlay` 四件把宿主状态接进了信号**：`BottomSheet` 的档位改由 `hostInt` 镜像（原先
  `ui.Watch` 直读宿主的 `*snap`，读数里没信号，门关着时在外面改档位、下次开门仍停在旧档；
  顺带删掉那个只写不读的 `lastSnap`）；`Suggest` 把宿主交来的 `query` 先经 `kit.Mirror` 再接进
  状态（`func() string` 未必是绑定，直接 Watch 它就等于把后续敲进的字挡在列表外）；
  `MiniPlayer` 见上面的破坏性变更；`Tour` 开门那一眼的摆位改用 `ui.Untrack` 明说「就读一次」，
  不再冒充会跟着步数动的读数。
- **`agent` 四件的补间读上了 `extGen` 的信号**：`Reasoning` / `ToolCall` / `ToolResult` 的折叠
  箭头与 `Approval` 的边框色，只在装配期读一次 `*open` / `*decision`，登记完就再不跑——
  面板开了箭头还指着下、点了 Allow 边框还是待定的橙色。件里本来就有 `extGen` 把宿主的
  指针落成信号（折叠体正是靠它开合），读数里补一句 `_ = ogen.Get()` 就接上了。该包的
  四个测试同时补上 `quiet(t, tt)`（照 `diagram` 版三断言），否则这几句没人把关。
- **`software.Shelf` 的一趟读失败不再把屏上已有的抹掉**：`Reload` 收尾原先无条件把 `apps`
  写成这一轮读到的值，于是「软件列表读挂了、发布流读通了」这种半截失败会清空左栏——注释
  写着那一栏保持上一次拿到的内容，代码没做到；批次读到一半报错时，已经落地的几批也被丢
  回给 `err` 那一句。现在只有真读到非空列表才写左栏，读到一半失败的流留着已落的那几批并标
  partial。顺带：partial 的告警不再在读取途中闪现——轮次还没转完时屏上必然短于 total，那句
  话除了把「正在读」再说一遍什么也没说，还会在每个批次之间亮灭一次。
- **`input.TextInput` / `input.TextArea` 在宿主的 `OnChange` 里读到刚敲的字**：绑定的宿主
  指针原先只经 `ptrValue` 的 `ui.Watch` 落回，而信号是「一次变更批次醒一回」——回调要等
  这一批跑完才执行，`OnChange` 却是在输入事件里当场跑的，于是宿主在 `OnChange` 中读绑定的
  字段永远读到上一键的草稿（把工程值从 2 改成 25，换算出来的还是 2 对应的那个数），联动、
  校验、预览统统慢半拍。现在件自己先挂一条 `flushPtr` 把指针落回：MyGo 写明同一件上两条
  `OnChange` 都会跑、先挂的先跑，所以宿主后挂的那条读到的就是新值，签名与用法不变。
  **调用点约束**：从 `OnChange` 里推 `bump` 重装页面如今是安全的（种的是新值），但件自己
  仍不会为宿主自动作废正文——要联动就照旧推一次 rev。

- **`kit.Hold` 只冻住自己那扇窗口**（`appkit.Hold` 同步）：`TrackOpen` 的登记原先挂在
  进程级的 `tracks` 上，任一窗口开着下拉，别窗口的 `Hold` 键就一起住手——多窗口应用里
  表现为「在副窗口点了个菜单，主窗口不再刷新」，测试里表现为前一个用例留下的弹层把后一个
  冻住。现在 `trackEntry` 带上登记时的 `ui.Context`（layer / popup / dialog 同属一个 Context，
  所以弹窗算在自己那扇），`Hold` 建闭包时当场记下窗口，`Busy()` 只算本窗；`busyTick` 仍只有一条
  负责唤醒——按窗口建一本再随手删会让 `Hold` 订上作废的信号，攒下的那一格永不补装。
  `PeekBusy()` 保留图外的旧行为（问不到「本窗」就答「任一窗口忙」），签名不变。
  **调用点约束**：`Hold` 要在它服务的那扇窗口里建（与 `ui.DynamicOn` 同处，现有的 70 余处调用
  都在装配体里，无需改），`Busy()` 在窗口外调会 `ui.Current` panic；原先两者图外可调。
- **`shell.Frame` 换主题时把页面与头部重画一轮**：库件在装配时就把颜色算成了常量
  （`theme.Palette()` 与 `bodyTheme()` 用 `ui.Untrack` 读主题，明说不订阅），只调 `c.SetTheme`
  换不掉已经写进样式的那批值——运行时切亮暗只动了外壳 chrome，页面还是旧配色。`Frame` 现在
  记一个主题代号（`SidebarOptions.Theme` / `WindowOptions.Theme` 的返回值内容变了才 +1），和换页
  代号合成一个键交给 `ui.DynamicOn`，把宿主内容与头部重装配一轮。走 `s.Palette` token 的颜色
  本就跟主题，不在此列。代价写进了 README 与 `theme/README.md`：重画的那一棵 Enter 姿态重走、
  滚动位置回顶（要保住就把 `ui.NewScrollState()` 握在宿主自己手里交给 `layout.ScrollArea`）；
  不用 `shell` 的宿主需自己把换主题记成一个代号。

- **`input` 的四件数字格在宿主重装配之间保住「还没落回字段的那几个字」**：`IntegerField`、
  `PortField`、`PercentField`、`NumberInput` 旧版在装配体里用 `ui.NewSignal` 按字段当时的值播种框内
  文本，于是宿主把整页包在 `ui.DynamicOn(rev)` 里、每敲一键推一次 key 时，刚删空的那一格会在下一帧
  长回旧数字——那个人人都会的「全删了重打」就变成了「删不动」（宿主侧只能拿「存盘但不推 rev」绕开）。
  现在四件把文本交给包内的 `keepDraft`：按**绑定的那个地址**（`*int`/`*float64`/`*ui.Signal[float64]`，
  不是能重名也能改的 label）记一格未提交的草稿，只在字段没动过时才还回去（宿主从别处写了新值，那一句
  得盖过上一个人敲坏了一半的草稿），文本与字段对上、失焦回读、或件真的走掉都销掉条目，不留长命缓存。
  登记必须跟在写文本的那个回调里线性跑完，不能用 `ui.Watch` 盯着信号记：MyGo 的事件回调是 batched 的，
  一个键下去「文本变了」与「宿主推了 key」都只记上、返场才一起跑，而 key 那个效果排在件之前（它比件更早
  登记），草稿就随旧树一起没了。跨装配先建新后拆旧，靠 epoch 分得清「同一格又画了一遍」还是「页面真走掉
  了」，与 `kit.TrackOpen` 同一手法。焦点本就跨得过重装（实测 `TextInputActive` 仍为真），库只补文本这一层；
  `NumberField`/`QuantityInput` 不可键入、`TextField` 一族文本恒等于值，都没有这一病，未动。导出签名不变。

- **`input` 绑定宿主指针的控件不再只听单向**：`input.TextInput(&s, …)`、`input.Switch(&b, …)`
  这一族把宿主字段绑上去的控件，旧桥只有「编辑落回 `*T`」那一半——应用从外部写那根指针
  （取色器写回一串色号、重置按钮清空草稿、宿主自己改状态）时控件读不到。MyGo 1.0 的视图
  只装配一轮，那一格没有重装就一直停在装配时刻的旧值，看着像「选了颜色没返回到显示区」。
  现把 `ptrString`/`ptrBool`/`ptrInt`/`ptrFloat64` 收成同一个带反向轮询的 `ptrValue[T comparable]`，
  与 `form.ptrValue`、`data.host` 早就有的那座桥同一条：`kit.EveryTick` 把指针上的外写搬进信号,
  `last` 守卫保证自己刚写回的那次不会反过来顶掉用户正在打的字，`alive` 加 `OnCleanup` 让组件
  卸载即停轮询。导出签名不变，包内五十余处调用点一字不改即受益。

- **`layout.TriPane` 在右面板合着时不再让右侧工具条脱离窗口缘**：旧实现于装配那一刻把中栏钉成
  「窗口宽 − 条宽 − 左栏宽」的 DIP 数并当成 `FirstMin`，而 `SplitLimits.fit` 里「a minimum wins over
  the room」——拖动只改布局不重装配，装配期的定值拖完便是陈值：中栏抱着旧宽不放，多出来（或不够）的
  一段全落进定宽、`NoShrink` 的工具条那一格，条与窗口缘之间空出一条带。现改为合着时手柄量的是工具条
  那一格（`SplitElement.Second()`，内核正是为「贴在窗口末端的面板」备此模式）：条钉在 `RailWidth`
  （下限等于上限，拖不动，视觉上仍是那条 1 DIP 的线），中栏拿剩余、地板交给 `CenterMin`；右面板打开
  与没有 `RightRail` 的两条分支未动，导出签名也不变。`TriPaneOptions.CenterSize` 的文档补写了这一条
  例外。宿主侧「面板合着时不要按剩余反推面板宽」仍要自己守卫，那是各 app 仓 `OnChange` 里的事。

- **认得自己的下拉不再「点开一闪就关」**：宿主把整页包在 `ui.DynamicOn` 里重装配时（串口那台
  机器连着端口每半秒推一格 rev），`choice.Select` 自己造的 `open` 随旧作用域一起没了，下一趟
  新建的是根关着的信号，操作员还没点选项弹层就合上；带过滤框的那一档还把已敲的字洗成空的。
  现加 `SelectOptions.Ident`：给了身份的下拉把开合与过滤词记在窗口上（`choice/keep.go`），每趟
  装配领一个号作凭据——MyGo 重装配先建新、后拆旧（`ui/flow.go` 的 `dynamic.run`），新趟已把号接走，
  旧趟的清理就不清记忆；页面真走掉（换页、关窗）没人接手，回来时弹层不自己张开。信号仍旧每趟
  新建而不是复用上一趟那根，因为 MyGo 关层时会往它拿到那根写 `false`（`ui/bases_popup.go` 的
  `newPopup`），这一笔比新层建起更晚，共用一根会把刚睁开的弹层合掉。`appkit.Choose*` 四个门面把
  本来就收到的 `key` 直接当身份传下去，宿主调用点一字不改；`ChooseOptions.Open`/`SelectOptions.Open`
  语义不变（宿主拿着自己那份时库就不再另记），只构建一次的视图不传 `Ident` 也照旧。

- **挂载外部目录不再重写用户的 .md，也不再报「外部改动」**：`MountFolderInto` 原先把
  `Baseline` 记成 `Hash(NoteMarkdown(title, body))`——那是库重组出来的那一版，不是盘上那一份，
  与 `files_scan.go` 采快照时用的 `Hash(content)` 对不上。后果是每篇挂载进来的笔记都被
  `adoptFiles` 数成一次外部改动，导出时又被 `noteContent` 判成「盘上那一份才是新的」，
  第一次保存还会把用户的文件重写成库的规范形。现在 `FolderDoc` 带着同源读出的 `Raw`，
  `Baseline` 取 `Hash(Raw)`；`persistFiles` 的 Origin 分支加一道闸门：盘上那一份重新解析
  出来就是我们手上这一版，则一个字节都不写。**导出签名不变**，宿主无需改调用点。
- **`CopyFolderInto` 会重写正文里的附件引用**：它把附件夹一起复制过去，却不改正文的相对
  前缀，而导入后落盘的文件名带 ID 短后缀、必然与源文件名不同——于是导进来的笔记图全碎。
  现在复制完按落点重写引用（`rewriteAssetRefs` 按 path 取基名，Windows 的绝对路径先
  `filepath.ToSlash` 再传）。
- **给挂载来的笔记插图不再写进库内**：`SaveImage` 原先对 Origin 那一篇也按库内布局落到
  `notes/` 下，插一张图就是一个死链（那一篇的正文是以它自己的 .md 为基址解析的）。现在
  落到源文件旁边，附件夹与源文件同名合流；只读的源仍返回 `ErrReadOnly`。`notebook` 那一头
  复制附件失败也不再吞掉，改为写一行 warn 日志——界面不加新句是因为 notebook 的词条表
  在十一个宿主仓里，开一键就得跟着改十一处。

### 优化

- **库里 78 个文件的 80 处手写投影收进梯子**：原先盘上 127 处 `s.Shadow(s.BoxShadow{…})`，
  其中 92 处用的是不分主题的纯黑（`kit.Shade`），只有 2 处真的按明暗分开。迁了安全的
  80 处（单层、纯黑、无 inset、无负 Y）到 `theme.Cast(theme.LayerX)`，按模糊半径归层：
  ≤4 走 Card、≤10 走 Tooltip、≤20 走 Panel、更大走 Overlay。**没迁的 47 处是有意的**：
  多层堆叠、内阴影、底部弹层那种朝上的投影（梯子里无对应档）、以及墨色本来就取
  `Palette.Text` / `shadowInk` 的那些（它们随明暗翻，换过去是改设计不是改 bug）。
- **`theme.Cast` 命中缓存后不再分配**：`s.Shadow` 收多于一层的列表时，`shadowsOf` 每调
  一次就新建一次链表并把余下层 `append` 一份，而投影属性在装配一轮里要装几十次。单层
  同值投影本来就有 256 槽缓存兜着，多层没有——`Cast` 把这一层补上。`theme.Paint` 的
  调用点现在就是转调 `Cast`，行为不变。
- **把掉进 import 块的文档注释挪回声明上方**（21 文件 / 23 行）：`dbee48bc` 跑
  `mygo migrate-ui -write` 机械改写时，把 `display`/`feedback`/`icon`/`layout`/`motion`/`tonal`
  里一族导出件的说明挤进了 `import ( … )` 块内——那种 `//` 不是 doc comment，godoc 不收，
  `docs/api` 于是少了宿主本该看得见的说明（搬回后 `make gen` 净增 32 行即是证据）。顺带把
  外泄进文档的三条残句改回中文（`PresenceStatus`/`Indicator`/`Preset`）。

- **说明注释的机翻残句按包改回中文**（`data` → `input` → `overlay` → `navigation` → `shop` → `game` → `finance` → `agent` → `dashboard` → `display` → `files` → `project` → `desktop` → `learn` → `health` → `content` → `typography` → `color` → `devtools` → `shell` → `diagram` → `kit` → `flag` → `data`（补第二刀）→ 长尾一批）：那批
  批量翻译只替换了每段头几词，留下「TextInput 是bordered input with nothing wrapped around it. It hands back。」这类中英拼盘，
  并在行尾强加「。」、在段首强加「说明：」；更隐蔽的是整句译顺了却把术语译错——`poll` 成「民意调查」、`slide` 成「幻灯片」、
  `watch` 成「手表」、`word the X` 成「文案化 X」，甚至把 `count` 塞进英文句里变成「Stock 取 the 统计 left.」。现按被翻之前的
  英文原文（`input`/`overlay` 是 `a73db136^`，`shop` 往后这批是 `0037e57b^`）重译了 `input` 60、`overlay` 64、`navigation` 54、
  `shop` 40、`game` 32、`finance` 38、`agent` 36、`dashboard` 36、`display` 38、`files` 34、`project` 37、`desktop` 26、`learn` 22、`health` 21、`content` 26、`typography` 27、`color` 10、`devtools` 3、`shell` 5、`diagram` 4、`kit` 3、`flag` 2 个文件，再加上长尾一批 23（`ansi`、`brand`、`chart`、`formula`、`fuzzy`、`mdstream`、`series`、`sound`、`tileproj`、`tonal`、`appkit`、`chat`、`datetime`、`media`、`notebook`、`notes`），外加 `data` 的 `helpers_host`、`helpers_rules`、`helpers_tree` 三只 helpers，并把写坏的 Usage 示例（`style.宽度(110)`、`&锁定`）改回
  可编译代码。这些注释生成 `docs/api` 与 demo 清单，残句是直接外泄给宿主的；数它不能只看「连着三个拉丁词」，汉字与拉丁
  紧贴（`是one`、`cell。`）更常见，另有只翻段落首行的（`dashboard` 的 `ptrBool`）、把英文留在句首的（`project` 的 `testerNow`），以及整句译顺了
  却译错术语、句里不见拉丁因而四条规则都抓不到的（六个包的 `unique` 被写成「唯一性检查会报错」，丢了 `panic`）——四条并集重数后到 `flag` 那刀剩 42 行 / 30 文件，但 `kit` 那一刀说明这个数只是「中英拼盘」一型的下界：四条规则在它身上只圈出 5 行，把 `0037e57b` 自己的 diff 摊开来逐行读才找出 26 行——19 行是把词劈到两行的断句（含一行删剩的 `made`），7 行是迁移期留下的英文整句。本刀起改以 `git blame` 认行：凡仍挂在那个批量翻译提交名下的注释一律逐行读（`tmp/trans.ps1`），`flag` 那 4 行拼盘正是它圈出来的、改后归属降 0，而 `[A-Za-z][。，]` 在这个包里仍命中 3 处 `nil。`、`ui.Icon。` 式的合法写法——这条探针不能拿来当清白证据。最厚的一叠换到 `data`，而那一刀反过来考了这个新方法：`0037e57b` 同时把 `data/helpers.go` 拆成了 `helpers_{host,rules,table,tree}.go`，blame 会把整段搬过去的旧内容一并记到它名下，于是圈出 50 行候选——逐行读下来只有 28 行是真残句（`helpers_rules` 8、`helpers_tree` 20，后者已经碎到「一滴target； nil 离开该行，因为它 is」这种句子），`helpers_table` 的 20 行逐条对过原文是通顺译文，`helpers_host` 那 2 行才是拆文件搬过来的旧译。这些 helper 全是包内件，`make gen` 后 `docs/api/data.md`、`catalog.txt`、`registry_gen.go` 零漂移，伤不到宿主的眼，但顺着它读逻辑的人和 AI 会直接被带偏。四条并集重数后的余量降到 39 行 / 28 文件（`data` 名下还挂着 1 行，那是 `helpers_table.go:69` 引 MyGo 文档原文的句子——正则分不清引用与残句）。长尾这批（39 行候选）又把这套口径验了一遍：blame 归到 `0037e57b` 名下的 25 行，先由 `tmp/moved.ps1` 拿「该行是否在拆分前的文件里原样存在」再切一刀，剔掉 4 行搬来的旧译（`datetime/helpers_state` 2、`media/helpers_tone` 2），剩下逐行对原文读才落笔。两条探针各有缺口：`[汉字][A-Za-z]` 一次圈出 24 行，其中 2 行是「连续三个小写词」漏掉的（`fuzzy` 的 `Item`、`tonal` 的 `lum`），而它自己也漏了 `chart` 的 `CandlesOptions`（「配置 Candles or an OHLC」，汉字与拉丁之间隔着空格）。改后余量降到 9 行 / 7 文件，逐条读过全是引用内核文档、dev 日志与 panic 原文（`kit.go:123`、`text_area.go:52`、`header_test.go:10` 那一类），不是残句；只有 `software/shelf.go:85` 是另一种病——顺着它查出一件更大的事：这批包里「整段不译的纯英文注释」还有数千行（`software` 960、`chart` 242、`media` 238、`datetime` 225、`chat` 170），那是没翻过而不是翻坏了，得另立议题。机翻残句到此收口。

- **`input.IntegerField` 的箭头也认方向键，脸并到工具条那一档**：这颗件原先只在两颗
  箭头上听点击，表单里用键盘调不动数；现与 `QuantityInput` 走同一份 `wireStepper` 接线，
  并按 `Step` 走而不是走一格（`step` 不只有 1）。纵向内衬同时由手写的 `Space(2)` 改取
  `theme.ControlPadY()`，于是 `NoLabel` 的那张脸与同一排的按钮、下拉落在同一条上下线上。
- **工具条「脸等高」立成契约**（`components/faces_test.go`）：无边框按钮补回
  1 DIP 边框槽，使 `Button`/`TextInput`/`ChooseFixed`/`IconButton` 落在同一行高。
- `shell` 侧栏品牌图标与文字间加间距；`components.NavItem` 加滑动胶囊动画并移除
  与选中态重复的 `Selected` 语义；`rail`/`nav` 行点击补 `select` 音效，与 `NavRail` 一致。
- **控件身份改到构造前绑定**：MyGo v0.11.1 起，元素建好之后再调 `.Key()` 晚于控件
  读自己的状态（应用里记警告、Tester 里 panic）。全库 144 处改为把 `c.Key(...)` 传进
  构造函数（`ui.Row(c.Key(1)).Gap(6)` 而非 `ui.Row(c).Gap(6).Key(1)`），由
  `go tool mygo migrate-ui` 逐包产出并机改 106 个文件，其中 7 处被 `kit.Muted`/`kit.Card`
  包住的后置 key 人工前移。**导出签名不变**，宿主调用点无需跟着改；但宿主自己的视图层
  建议照同一写法走（`make migrate-check` 可逐包预览清单）。

### 测试与守卫

- **`theme/elevation_test.go` 四条**：`TestEveryLayerCastsInBothModes`（每层明暗两档都得
  有 ≥1 条外投影，且深色不比浅色淡）、`TestElevationLadderRises`（梯子得一级级向上：
  浮起那三层若又同墨又同距就红——浅色 Panel 与 Tooltip 同级那个毛病就是它抱住的）、
  `TestCastIsMemoized`、`TestCastFollowsRepublishedLanguage`（换成平面材质后不得还编码
  着外投影）。五条变异验证逐条跑过：把 `tall` 改回 `medium`、把 `Cast` 改成不读明暗、
  把两个明暗的槽位写反、去掉材质过滤、把深色墨调淡，全部报红。
- **`TestCastSplitsInkByMode` 比的是内容而不是 `s.Attr`**：第一轮写的两条断言是空的——
  `s.Attr` 里只有一个指向链表的指针，每次新建都换地址，所比「两个模式交回了同一个
  东西」永远不成立，错了也不红（正是拿它做变异验证时暴露的）。改成让 `attrFor` 连带
  返回它编码的 `[]s.BoxShadow` 存进槽里，比最浓外投影的墨与 inset 判定。
- **archtest 的守卫自证**：`guards` 登记 13 条守卫的函数名、适配器与它在防什么，`TestGuardsAreListed` 对账每条
  `func check*` 都登记且还被 `TestGoRules` 调用；`TestRulesCatch` 改走 `t.Run` 数着 `ran`，要求每条守卫既有点得红的用例也有不误伤的用例，`TestRunPatternBites` 则证明 `-run` 拼错确实会失败。

- **archtest 新增导出件点名闸门 `checkNamed`**：登记过分层的每个包里，导出顶层函数必须在同包 `_test.go` 被点到名字，
  否则红；当前欠的 88 件按 `namedDebt` 逐条挂账（分「同包测试管不着」与「欠账」两段），只减不增——还了账不退场、挂账行指向已不存在的函数都会各自报一句。只管函数：Options 结构体与变体表被凑数引用一下测不出任何行为。

- **示例的渲染缺口改成对账台账**：`examples/demo/gapledger_test.go` 按 `pkg.Name` 登记当前画不出来的 142 件，
  断言反着走——台账里有而已经画出来了要催销行，画不出来而台账没有要么修要么登记；`TestGapReport` 仍只在 `DEMO_GAPS` 下归类原因。

- **`docs/chain-rule.md`：把宿主规则里「控件返回值上链式改轴」那条做成 AST 实测报告**：16 仓 3286 个 `internal` 文件扫出 833 处轴属性链，
  逐档收到「按钮脸在 `ui.Column` 里链 `Grow`/`Height`」这一型存量 0 处（靠父容器定轴，而非按行匹配）；同篇量出各仓那条巡检正则命中 0 行。仅出报告，未改契约、未动任何仓的规则文本。

- **`docs/uitest-cutover.md`：把全库换 `uitest.Open` 的代价量成分档与根因**：50 包 2602 站点机械改写后净新增红
  302 个测试（HEAD 基线只有 `examples/demo` 一条既有红），但红并不均匀摊开——21 包 0 红，另 3 包独占 113 红，
  于是按「零红 / 红 ≤5 且帧全本仓 / 中量同根因 / 卡上游」分四档排序（989 + 828 + 634 + 151 = 2602）。
  两类根因各自量清：**StaticEffects**（284 行）几乎全是 `ui.AnimateTo`/`AnimateColorTo`/`Keyframes` 喂了常量
  getter，其中入场动画是口径与意图冲突、颜色方块是真冗余，**要不要改得先定口径**；**Untracked**（101 行）的本仓帧
  只有 76，MyGo 帧 176（`notebook` 一包独占 159，落在 `ui/editor/mount.go` 的 `track()`），本仓改不动。
  另需说明：StoreWrites 命中 0 行是**没覆盖面**而不是干净——全库 `ui.NewStore` 只有它自己的测试在用一处。
  A 档 21 包 989 站点已按此落地（173 个 `_test.go`，三个提交），B/C/D 等 StaticEffects 口径定完再说。

- **archtest 的 `TestFileLength` 放行 `CHANGELOG.md`**：这份台账的长度只随登记次数增长，压在 500 行内
  已经让 `62b9136d` 红过一轮、`61d618e5` 靠并六段无关的老条目腾地方；放行的完整理由写在那张表的注释里。

- **修好 `examples/demo` 的 `TestAutoRenderIsQuiet`：在本机它一直在空转**：`ours` 只拿
  绝对模块目录比前缀，而本机 `GOFLAGS=-trimpath` 让 `runtime.Caller` 与巡检报告都返回模块相对路径，
  两条断言从不命中——那句自检把这件事报成了红。现在 `moduleRoots` 从同一份 go.mod 回绝对目录与模块
  路径两把前缀，`oursAt` 都比；新增 `TestQuietAttributionSeesBothPathForms` 把本文件的两种形一并喂进去
  守这两把——摘掉任一支都在对应编译下恰红（实测），`-trimpath` 与 `-trimpath=false` 各跑一遍均绿，
  改完全库 `go test ./...` 零红。

- **archtest 新增 `checkImportComments`**：import 块里的整行 `//` 不是任何声明的 doc comment，编得过却静默丢
  文档；同行尾注（`_ "image/png" // 注册解码器`）按行号放行。规则对全部目录生效，`ours` 也不例外。

- **修好 `data/tables_test.go` 的回绕 `near`**：`a+8 >= b && b+8 >= a` 走 uint8 加法，
  通道值到 248 以上就绕回小数，于是 `near(255, 255)` 反而为假——凡是比白像素的断言
  一律数出 0（与 `chart` 那把恒真的 `near` 同病，只是方向相反）。改成整数相减后本包测试全绿。

- **`navigation` / `data` 各补一条「摘掉镜像即红」的行为测试**：`TestSitemapPickFollowsHost`
  先点 Deploy，再让宿主绕过点击换页，断言无障碍树的 `Checked` 跟着走（旧写法连点击之后都报
  `deploy=false`，说明冻住的不只是补间）；`TestQueryBuilderJoinPillFollows` 数药丸那张脸里的
  Accent 像素，确认切换 join 真的换过选中色。两条都按文件配 `quietIn` 守巡检，另给
  `navigation` 补上这个只盯单个文件的守卫——本包还有好些件没把宿主状态接进信号，整包铺
  `quiet` 会红成噪音。

- **修好 `chart/helpers_test.go` 的空转 `near`**：`a-b < 24 || b-a < 24` 走的是 uint8 减法，
  回绕之后任何两个颜色都算「近似」，`inked` 那整片像素比对形同空转。改成整数相减后
  `TestChartCard` 立刻报红——它拿 `style.Palette.Danger`（token，画进像素时才被主题填成
  具体色）当像素色比，这处旧错此前也被恒真的 `near` 掩盖着，一并改成读解析后的主题色。
  另按文件加 `quietIn(t, tt, file)` 与 `TestFunnelWidthIsQuiet`，把刚去掉恒目标补间的四处钉住
  ——当时判「本包还有好些件没把宿主状态接进信号，整包 `quiet` 一铺就红成噪音」，这句已被实测推翻：把整包断言真挂上 `settles` 后（46 个 Test 有 36 个走它，另两个不建 tester，`TestWheelHitsWhileGrowing` 不等动画故单独补一句），chart 只报出 `Pictogram` 空位与 `Gauge` 摆针两处；`quietIn` 就此删掉，守卫换成整包 `quiet` 挂在 `settles` 入口上，新写的测试不必记得单独调它。同法把另外六包的 `quietIn` 筛子放宽成本包目录，也一律零报红。真正的缺口不在噪音而在覆盖面：这七包合计 502 个 `ui.NewTester` 构造点，而报告存在包级全局切片里、Tester 只从自己的水位往后切（`untrackedReads[t.from:]` 那三处），一个哨兵 tester 代表不了全包——放宽后不红，只说明「已断言的那一两个测试期间」没有别的站点，没断言的构造点仍是盲区，要补只能逐测试挂断言。

- **`home` 补上按文件守的 `quietIn(t, tt, file)`**，`data` 沿用已有的那一个。四条行为
  测试（`TestCardListSelectionFollows`、`TestVersionListWashFollows`、`TestThermostatInkFollowsTarget`、
  `TestAgentWelcomeChoiceFollows`）都是摘掉镜像即红：前两条数主题色像素与行底单色，后两条比
  `Checked` 与弧上的 Danger 像素；四处修复都拿 `git stash` 摘一遍复现红，确认守卫不是只在纸面上生效。后来按 chart 同样口径把本包的 `quietIn` 也换成了挂上 `settles` 的整包 `quiet`（29 个 Test 有 28 个走它，余下一个不建 tester），一铺就报出五站，全属「恒定目标」一类：`AirQuality` 的 `share`、`Humidity` 的 `share`、`Energy` 的 `h` 三个目标分别由 `aqi`、`percent`、`v / top` 这些装配期量一次定下，每帧在动的都是入场那条 `Keyframes`，故降成常量；另三处（`Camera`、`Sensors`、`HomeSummary`）的读数落在包内件 `tile` 的 115/118 行上——`tile` 本身没错，automation 与 scene 传的是真信号，补间得在，错在调用方传了常量闭包（`func() bool { return true }` 这种），而 `Camera` 的注释本就说清了帧按值传递、切换靠重挂，所以给 `tile` 补了一个装配期版本 `tileStill`（不造 `Animated`，脸色算法与 `tile` 的终值同式），三处改走它。报告只有件内部的行号、分不出是谁传的常量，所以报错文案带上类别（裸读宿主 / 恒定目标 / 越界写）——三类的修法不同。五站都拿 `git checkout` 摘一遍复现红。

- **`project` / `mail` / `data` 各加一条按文件守的 `quietIn(t, tt, file)`**：这三个包里还有若干件
  没把宿主状态接进信号，整包的 `quiet` 一铺就会红成噪音，所以先只钉刚修好的那一处文件。这一句对 `mail` 已被实测推翻：按 chart / home 同法把整包 `quiet` 挂上 `settles` 后，只报出四处恒定目标（`mail_face.go:15`、`participants.go:39/42`、`video_grid.go:37`），四处读数全来自按值传进来的条目与名单、同一个值在下面又是直接分支挑图标，补间每帧只重造一个终值，故去掉；`mail` 另有 8 个测试建了 tester 却没走 `settles`，其中 `TestIncomingCall` 改成 `settles` 就绿，其余七条要么只跑一帧、要么推进量本身就是断言（通话屏的计时读数），只能在收尾各补一句 `quiet`——报告是累计的，同一 tester 上后一次盖住前一次，但下一个 tester 一建立就把水位抬高，前一个的站点得当场结掉。这一句对 `project` 也已作废：整包 `quiet` 挂上 `settles` 后报出 12 站，同样全是「恒定目标」——`estimate.go:55/56`、`project_header.go:50`、`roadmap.go:44/45/48`、`milestone.go:34`、`team_load.go:88`、`velocity.go:68`、`workload.go:71` 的目标都由装配期解引用的 `on` / `now` 或按值递进来的 `ink` / `load` / `Points` 一次定下，每帧真在动的是 `bHot` 与入场那条 `Keyframes`，故只去掉包装；`helpers.go:173/174` 又是调用方传的常量——`progress` 七个调用点全按值递数，`progressOf` 的 checklist / subtasks 两处才念着 `rev`，所以把条子本体抽成 `progressBar`，让 `progress` 不再经 `progressOf` 白造两条 `Animated`。12 站都拿 `git checkout` 回退源码复现红（恰好报回这 12 行）。本包 118 个 Test 现在 103 个走 `settles`、11 个只看首轮文案或故意不等动画、只在收尾补 `quiet`、4 个不建 tester（一条纯日期解析，三条在 `ui.Render` 里验构造器 panic，控制流到不了断言）。探针另实证了一件本轮之后才补的：`Estimate` 点一颗后宿主 `*points` 翻了，而「3 pts」那颗 chip 的文字与无障碍的 `Checked` 都停在原位（`ProjectHeader` 的 `*tab` 也是如此）——`.Checked(bool)` 与样式读数都定在装配那一轮，这两件没像 `task_row` 那样把宿主指针映成信号；已各补 `ptrInt` / `ptrString` 镜像，`TestEstimate` 与 `TestProjectHeader` 添上断言后拿 `git checkout` 回退源码正好红三处。要留意这类快照守卫拦不住：`Untracked` 只报绘图轮的裸读，装配轮把宿主值抄进 `.Checked` / `Label` 是静默的，全库另有几十处得逐包定性（判据是外层有没有 `rev` 一类的重建触发）。普查又把这条判据补全了一句：`X.SetChanged()` 在 1.0 里只跑该件的 `OnChange`（内核 `onchange.go` 写明「A widget of the app's own tells its OnChange with SetChanged」），不重跑子树，所以满库 572 处里那些挂在没注册 `OnChange` 的容器上的，都不是重建触发。按「外层有没有重建岛」把 180 个 `.Checked(...)` 站点分了类：121 处本就是闭包或信号读数、19 处落在 `ui.Dynamic` / `ui.DynamicOn` 子树内、3 处是同名的样式变体，余下的岛外嫌疑再按包逐条拿探针坐实——先做的 `devtools` 四条（`Requests`、`Tables`、`LevelFilter`、`Flags`）实测点击后 `Checked` 与计数 chip 全停在装配轮，已各补 `ptrString` / `ptrBool` 镜像，图标与量条的定色改走 `ui.Dynamic` 小岛，回退源码正好红这四条。接着按同一口径清了 `agent`：岛外两站（`suggestions.go:43` 的勾选与描边底色、`answer_actions.go:63/64` 的两条补间）和岛内三站（`model_picker.go:91` 对勾补间加宿主外写不跟、`slash_commands.go:61` 底色补间加点击根本不跟、`prompt_library.go` 重建键里的 `fmt.Sprint(*chosen)` 是未跟踪裸读所以外写不跟）都改走 `kit.MirrorPtr` 镜像，勾选与补间现问信号；`rate_answer.go:57/58/86/111` 是同毛病但眼下被岛重建兜住，只算守卫清账、不是可见缺陷。量具本身也错过一回：`round()` 给按钮同时上了 `.Label(name)` 与 `.Tooltip(name)`，而 `Tester.find` 自最上层往下走、取同文字的第一个节点，指针停在按钮上时命中的是那条提示文字、`Checked` 永远读回 false——`helpers_test.go` 因此新增 `wantChecked`（先 `MoveTo(2,2)` 再读），早先据此给 `RateAnswer` 定的「点击不跟」已被推翻。逐件回退复现：`prompts_test.go:28/32/43`、`prompts_test.go:225/238/241/255`、`runs_test.go:76/77/79` 与 `:109`、`boards_test.go:168/174/187`，而 `TestRateAnswer` 只红在 `flows_test.go:83` 的巡检一句。接着清了 `input` 三站：`filter_search.go:40` 是真缺陷——`slices.Contains(*selected, filter)` 在装配轮抄成定值，探针实测点击、宿主外写、敲字三路全不跟，`root.SetChanged()` 也救不动，底色那条补间被巡检报成 `static: filter_search.go:45 ×2`；另起一座 seeded 对照（装配时就给 `selected=["UI"]`）读到 `true`，证明 `find` 找对人、上面那批 `false` 算数。修法是照 `form/helpers.go:120 ptrList` 的同款房子在本包补一个切片版双向镜像（`slices.Equal` 建信号、两头都克隆），勾选与两条颜色读数现问它，对勾那一段单独包进 `ui.Dynamic`。这里坐实了一条更硬的内核事实：**`Element.Children(fn)` 的体不是跟踪岛**——探针在 `ui.Column().Children` 与其嵌套 `ui.Row().Children` 里 `Get`，改信号后文字纹丝不动，两处都报 `untracked`，只有 `ui.Dynamic` / `ui.DynamicOn` 跟踪；而 `.Checked(func)`、`.Style(attr func)`、补间的 getter 是自带订阅的绑定（`agent/suggestions.go` 的 quiet 能过正是这个原因）。`rich_editor.go:40` 的勾选随岛重建跟得上（内核 `richtext` 的 `Formatting()` 走 `d.track()` → `d.sig.Get()`，是真读数），但 `:41` 那层 `Style(s.Background(AnimateColorTo(...).Get))` 是死包装（刚点完既不索要帧，巡检报 `static: rich_editor.go:41 ×9`＝3 颗 × 3 轮），已换成定值上色；`unit_field.go:46` 判为按设计——`tt.SetSystemMenus(false)` 把菜单画进窗口后实测「重开菜单勾对新行」，菜单体每开一次重建一遍，且内核 `Menu.Item().Checked` 只收 bool，整站零巡检报告。回退复现：`filter_search.go` → `c10_search_test.go:30`（点击不跟）`:36`（外写不跟）`:37`（static），`rich_editor.go` → `c10_misc_test.go:29`（static）。另立新账一条独立缺陷类：`navigation/helpers.go:102-139` 的 `ptrBool/ptrInt/ptrFloat/ptrString/ptrBoolSlice/ptrStringSlice` 只有 `ui.Watch` 的写回而没有 `kit.EveryTick` 轮询，宿主从别处写的值进不了视图（不开菜单只外写的探针里，触发按钮文字仍冻在 `["Sort" "Name"]`；对照 `input/helpers.go:21-38 ptrValue` 三种类型全跟），普查脚本 `tmp/oneway.ps1` 计得同型 43 处，剔两处假阳性与重复行号后净约 38 处 / 13 包，逐包修法同 `filter_search`。`navigation` 剩下两站判为非缺陷，但把弹层与菜单的重建语义钉到了内核源码上：`sections.go:94` 的 `checked(label, on bool, …)` 不是装配轮快照——它落在 `ui.Popover` 的 panel 里，而内核 `layer.go:263 showLayer` 只用 `reactive.NewWatch(show, …)` 盯 `open`，`watch.go:65-69` 又写明「apply runs as part of the watch, untracked」，所以面板体是「每开一次重造一遍、开着时不再重跑」（`Popover` 的注释也这么说），调用点在体里现读（镜像信号的 `Peek()`，或 `recent_nav.go:90` 那句 `ui.Untrack(r.Location)`），开那一刻读到的是新值；`tabs_engine.go:403` 走的是另一条更硬的路：`menu.go:657-688` 的 `show` 把 build 包进 `follow.Run` + `reactive.NewWatch`，注释写着「a menu drawn in the window shows its items anew as that changes (update)」，故 `s.shadow.Get()` 不但每开重读、开着变了还会 `dm.update` 就地刷新。两站剩下的可见嫌疑仍归上面那条单向镜像（宿主从外面写 `*key` / `*open`，信号不知道，弹层既不重画也开关不动）。这一档在 `navigation` 先收一刀：六个 `ptr*` 改成 `ptrValue` / `ptrList` 两座双向桥（照 `input` 同式，补 `kit.EveryTick` 轮询与 `ui.OnCleanup` 收手），本包 35 个调用点一并受益。探针先坐实四类都有可见症状：`NavRail` 外写 `*active` 后 `Checked` 仍指首行（尽管读数就住在 `ui.Dynamic` 岛里）、`CollapsibleNav` 外写 `*open` 后按钮仍叫 Collapse 且无障碍树仍报 Expanded、`Drilldown` 外写 `*trail` 后下一层根本不进来、`ZoomControl` 外写 `*zoom` 后数字停在 100；`ptrString` 本包只有 `Drilldown` 用它且只写不读，无可见症状，一并接上只求桥统一。修后四条测试各补一句宿主外写断言，回退 `helpers.go` 正好红这四条（`bars_test.go:75/109/112`、`menus2_test.go:122`、`trees_test.go:109`）。另外 `CollapsibleNav` 的宽度 spring 是 Bouncy，从宽到窄正好在 2s 上下落定，直接拿 `settles`（推 2s 再断言）守自身会飘，得先 `Advance(3s)` 再断言再 `settles`。同一包的整包守卫也已铺上：`quietIn` 换成挂在 `settles` 上的 `quiet`（带类别报，同 chart / home 口径），69 个 tester 构造点现每个都落到一句 `quiet`——22 条建了 tester 却没走 `settles` 的测试在收尾各补一句，一座测试里建了两三个 tester 的（`TestMenus`、`TestZoomControl`、`TestMenusPick`、`TestRouterTabs`、`TestTabBarOverflowMenu`、`TestInfiniteListAsksOnce`、`TestTabBarJustifyMaps` 的 `spread`）逐个当场结掉。只报出两站：`tab_bar_badges.go:21/24` 的两道校验把宿主的 `counts` 信号在装配轮裸读（改成 `ui.Untrack` 读一眼兼做长度与负值，原读本要跑两趟）；`infinite_list.go` 的 `once` 在 `ui.Effect` 体里写 `asked` 又回调宿主（宿主就在里面置自己的 `loading`），两道都被报成越界写——内核 `data.md` 写明写信号只能落在处理器或 `Watch` 的 apply，而 `ui.Untrack` 并不能把这种写洗白，所以把那道 Effect 改成 `ui.Watch`、键取 `[2]float32{Y, MaxY}` 以保住原先「动了就重跑」的语义（拿 `bool` 作键时补行而仍贴末就不重跑了，本轮未实测到可见卡顿）。两站都拿 `git checkout` 回退复现：`tab_bar_badges.go` 红在 `bars2_test.go:211/217`，`infinite_list.go` 红在 `paging_test.go:130`。`data` 同法再收一刀：`quietIn` 换成挂在 `settles` 上的整包 `quiet`（上面那句「`data` 沿用已有的那一个」就此作废），普查出的 28 条漏挂测试在收尾各补一句，一座测试建两颗 tester 的（`TestTableToolbarAndDensity`、`TestDataTable`、`TestResults`）逐个当场结掉，「多建一颗却没结」的复查也已归零。铺完报出七站：`helpers_table.go:120/121` 表头箭头两条补间读的是装配轮解引用的 `on`（`head` 拿到的 `sort` 只是宿主指针），补 `host(sort)` 双向镜像、两条读数现问信号；`:142` 的默认高在装配轮裸读 `c.Theme`，包 `ui.Untrack`；`:168/169` 的进度条又叠了一层常数目标补间（`frac` / `ink` 按值递入，只留 `Keyframes` 那条入场）；`data_cards.go:44` 的描边色读的是装配轮抄下的 `shown`，改走 `host(chosen)`，`.Checked` 一并接信号、点击改 `sel.Set`，不再靠 `SetChanged` 重铺子树；`heat_table.go:58` 两条常数色补间去掉，函数的「tints animate」注释随之改掉；`column_mapper.go:50` 的注释自称「箭头每帧读映射」而实为裸读宿主切片，接 `track(mapping)` 后注释改成实情；`table_footer.go:40` 的装配轮校验裸读 `sz` 信号，包 `ui.Untrack`（顺手去掉被调两次的 `pages()`）。三处行为修复各补一句宿主外写断言（新写的 `TestTableHeaderFollowsHost`，与 `TestDataCards`、`TestColumnMapper` 的补写），量具是 `helpers_test.go` 新加的 `hush` / `moved`：先推 200ms 确认画面静止，再外写、再推、比像素，免得把在途补间算作跟随。逐件 `git checkout` 回退复现——`data_cards.go` 红在 `boards_test.go:199/207/209`，`helpers_table.go` 回退只红在 `tables_test.go:53` 的巡检（旧写法在绘制期裸读宿主指针，画面照跟，像素断言实测分不出两态），新测那句要拿 `host` 换 `bind` 才红在 `:83`——它守的是镜像别退成单向，`column_mapper.go` 红在 `tools_test.go:57`，`heat_table.go` 红在 `grids_test.go:61`，`table_footer.go` 红在 `query_test.go:177`。`choice.Select` 的选中文案（`column_mapper.go` 与 `table_footer.go` 里同名的 `pick`）当时按 `choice` 包注释的口径只认指针、不跟宿主外写，其后 `choice` 一刀已把它连同整包的桥一起收掉。`social` 同病已清：`helpers.go` 的 `ptrBool` / `ptrInt` / `ptrString` / `ptrMap` 只有 `ui.Watch` 的写回，探针实测五站宿主外写全不动（`ProfileHeader` 的 Follow 文案、`VoteArrows` 的分数、`Repost` 的底色、`Followers` 的行首按钮、`Post` 的点赞数都停在装配那一刻），改成 `ptrValue` 通用双向桥加 `ptrMap` 逐键轮询（同 `navigation` 那座房子），本包 30 个调用点一并受益，`ptrMap` 上头那条 `// //` 的注释残壳也顺手修了。六条宿主外写断言拿 `git checkout` 回退 `helpers.go` 正好全红：`social_test.go:29/122/247`、`social2_test.go:40/165/234`，量具仍是 `data` 那对 `hush` / `moved`（本包另补一份；`Repost` 只有墨色可变，得先 `MoveTo` 挪开指针再比像素）。普查脚本也修了两处失真：`.tmp\ckptA` 的旧副本没被 `\\tmp\\` 过滤掉，`BodyOf` 又把一行写完的函数连后文一起吞进体里、后文一出现 `EveryTick` 就误判成已双向；重出的终账是 44 处 / 18 包：只认 `ptrName(` 会漏掉带类型参数的 `ptrValue[T comparable](` 与名字带数字的 `ptrFloat64(`；`agent/hostTile`、`notes/HostsInGroup` 是同名不是镜像（按返回类型滤掉），`game/hostLive` 的 `After` 自轮询与 `motion/ptrBool` 那种不停手的 `OnFrame` 也跟得住，故不算。余下 38 处是彻底的单向，另有 6 处（`content` 1、`devtools` 1、`mail` 3、`marketing` 1）把读回交给 `watchBack`，看着像双向——内核 `frameclock.go:161` 写明 `fn` 返回 false 就 `l.Stop()`，而信号本就是从那根指针播种的，首帧一读两边相同，所以这道轮询实际一帧就停；在 `content` 的 `ptrInt` 上拿探针实测「装配后外写」与「首帧前外写」两档，读数都停在 0，同一段 `watchBack` 在另三家一字未改，故这 6 处与单向同病，一并计入待收。`choice` 随即按 social 同法收一刀：`helpers.go` 的 `ptrBool` / `ptrInt` / `ptrString` / `ptrFloat64` 收进一座带 `kit.EveryTick` 轮询的 `ptrValue`，本包 32 个调用点一并受益；探针实测六站宿主外写全不跟（`Switch` 的 `Checked`、`Segments` 的滑块、`Stepper` 的数字、`Listbox` 的高亮、`ValueSlider` 的气泡、`Select` 的选中文案），修后各钉一句断言，回退 `helpers.go` 正好全红：`switch_test.go:40`、`checks_test.go:150`、`dropdowns_test.go:198`、`ratings_test.go:161`、`select_test.go:59`、`sliders_test.go:50`。双向桥带来一处副作用，得记下：`wireSliderRelease` 拿 `kit.WhenMoved` 比信号前后值来放那一声 `Tick`，旧单向桥下宿主写的值进不了信号所以不响，如今轮询把宿主的写搬进信号，`media/TestVolume` 就连红三次（实测 cues 是 `[toggle tick toggle tick tick]`，要的是 `[toggle toggle tick]`）——Mute / Unmute 各多响一声。修法是在桥上记一笔「这一改出自宿主」（`hostMoves`），滑条那条 cue 用 `fromHost` 把它消费掉，只让人手那一头的改动出声；想过读 `Element.Focused()` 来分人手与程序，但内核 `hooks.go:312` 写明它会跟踪，不宜在 apply 里随手读。六条断言与 `media` 都在装回修复版后重跑 `-count=3` 取绿。`shop` 同法再收一刀：`helpers.go` 的 `ptrBool` / `ptrInt` / `ptrString` / `ptrFloat64` / `ptrBoolSlice` 五座桥也只有 `ui.Watch` 的写回，本包 22 个调用点全在这条病上；探针实测六站宿主外写全不跟（`Seller` 的药丸配色、`Wishlist` 的按钮文案、`Categories` 的高亮、`SortBar` 触发器上的字、`ShopFilters` 的勾选与星级、`Bundle` 的总价），改成 `ptrValue` / `ptrSlice` 两座泛型桥（同 `navigation` 的房子，切片那头两头克隆）后各钉断言，回退 `helpers.go` 正红七条：`catalog_test.go:63/93/114/136/168`、`support_test.go:40`、`orders_test.go:181`。两处量具本身的问题也记一笔：`TestBundle` 原先写成断言 `HasText("USD 80.00")`，在旧单向桥下照样绿——商品行价本就占着这句文案，改比像素才红得起来；`TestShopFiltersRatingVisible` 里那句「直接改宿主 rating 不进信号，须经点击」的注释就是本缺陷的自供，现已改掉。本包没有 cue 走信号比较，双向化未牵出 `media` 那类副作用，`make check EXIT=0`。`account` 又一刀——这家的桥看上去本就像是双向的：`ptrInt` / `ptrEnum` / `ptrBool` / `ptrString` 都调了本包的 `onFrame(read, fn)` 把宿主那一头读回来，但 `onFrame` 的体走 `ui.OnFrame` 且 `v == last` 就 `return false`，内核在 `frameclock.go:161` 一见 false 就 `l.Stop()`，而 `last` 是从零值起跳的——装配时指针本就是零值（`false` / `0` / `""`，最常见的情形）第一帧就永久停手。探针实测六站宿主外写全不跟（`Accessibility` 的开关与字号、`Appearance` 的模式、`LanguagePrefs` 的触发文案、`RoleSelect` 的描边、`Welcome` 的页、`TwoFactor` 的 Verified 徽标），四座桥收进一座 `ptrValue`（`ptrEnum` 的约束因此从 `~int` 放宽到 `comparable`）后新建 `host_follow_test.go` 钉六条，回退 `helpers.go` 正好全红：`host_follow_test.go:19/28/40/51/62/75`。`onFrame` 另有四处直接调用者（`avatar_editor.go:26`、`change_email.go:30`、`profile_settings.go:56`、`sign_in.go:69`）仍是同一桩一帧即停：回调把「值没变」当成「不用再看了」，`return false` 一出口就被内核摘掉监听，起手无错的登录页在第一帧就把这条链交回去，宿主后来写的错误文案压根没人读——`SignInOptions.ErrorLive` 的注释写着每帧现问，实现一次都没跟上。本刀把轮询交给 `kit.EveryTick`（自带 OnCleanup、不占帧预算），四处调用点不动；`host_follow_test.go:92/105/123/135` 四条宿主外写，摘回本刀恰红这四处。change_email 那条起初写成「宿主换地址则提示该撤」，修前也绿：note 的显隐本来就现问 mail 信号（`change_email.go:46` 的 `v == mail.Get()`），判据得换成「换走再换回、旧发送不该复现」才量到 `onFrame` 本体。两刀之后 `tmp/oneway.ps1` 重出的余量是 30 处 / 15 包（24 单向 + 6 走 `watchBack`）。finance 一刀：`helpers.go:51/61/71/81` 的 `ptrBool`、`ptrString`、`ptrInt`、`ptrFloat64` 也只写了 `ui.Watch` 那一头，13 处调用点摊在 11 个组件上；探针六站（`Balance` 的隐藏位、`CardControls` 的冻结章与限额、`Categorize` 的选中类、`Converter` 的金额、`Payees` 的查询词）修前全不跟，四座桥收进一座 `ptrValue` 后全跟（四座具名助手一行委托，`what` 参数把原有 panic 文案保住），于是把六条宿主外写挂进既有 tester，回退 `helpers.go` 正好全红：`market_test.go:26`、`orders_test.go:88/130`、`plans_test.go:75/96`、`wealth_test.go:134`。断言前都走新加的 `park`：把指针挪到角落再走两秒，免得 hover 与补间还在动就算账。`TestCategorizeShowsPick` 那条起初想写「宿主改选第一个类」，坐实下来区分不了——卡头与 chip 同叫 Dining；改断 `pick = -1` 让卡头退回交易自带的 Books 才是有效判据。一刀之后 `tmp/oneway.ps1` 重出的余量是 26 处 / 14 包（20 单向 + 6 赶装配帧）。project 一刀：`helpers.go:50/60/70` 三座同病，9 处调用点摊在 9 个组件上；探针七站（`Watchers` 的按钮脸、`Release` 的出货章与按钮脸、`ProjectHeader` 的选中页、`Estimate` 的点数、`Assignee` 的 chip、`Comments` 的发送禁用、`TimeTracker` 的起停标签）修前全不跟，收进一座 `ptrValue` 后全跟；七条宿主外写挂进既有 tester，回退 `helpers.go` 各自报红：`collab_test.go:48/93/222`、`project_test.go:142/186/294`、`state_test.go:78`。双向化在这一包牵出一处真隐患：`TimeTracker` 的起跑时刻只在装配那一轮算，宿主把 `running` 拨真后 `started` 仍是零值，`c.Now().Sub(零值)` 溢出 Duration，停机那一手把这一段加进 total 直接 panic「total overflow」——修法是在停把手把 `started` 清成零值，另挂一条 Watch 只在「假→真且 started 为零」时重取起跑时刻并补排走秒；`TestTimeTrackerResume` 原先靠重搭第二个 tester 绕开这一手（注释写着「得重搭一个才看得见」），改回单轮视图后把守卫一关就 panic，那正是它的承重证明。`Assignee` 那条起初断 `Checked("Kai Moreno")`，坐实下来区分不了——名字同时是按钮 Label 与行内 Text，find 落在哪一颗不一定；改断 chip 还留没留 `Unassigned` 才是有效判据。一刀之后余量 23 处 / 13 包（17 单向 + 6 赶装配帧）。overlay 一刀：`host.go:32/42` 的 `ptrPoint`、`ptrBool` 同样只写 `ui.Watch` 那一头，4 个调用点里三条真不跟——探针实测 `FloatingPanel` 宿主外写 `at` 后面板冻在拖过那一点（`Brush` 的 X 停在 176）、`FloatingDialog` 一样冻住、`LockOverlay` 宿主把 `locked` 拨真后蒙层不再盖回且内容仍点得动（hits 变 2）；第四条 `side` 另有 `bindOpen → pullHostOpen` 的一道轮询兜着，实测本来就跟。两座桥收进本房已有的 `hostValue`（即 `kit.MirrorPtr`，`hostOpen`/`hostInt`/`hostTime` 早走这条），三条宿主外写断言挂进既有 tester，回退 `host.go` 正红四条：`floating_dialog_test.go:36`、`sheets2_test.go:161`、`veils_test.go:122/128`。普查脚本也补了一判：原先只 grep `EveryTick|MirrorPtr|kit\.Mirror`，不认一跳委托，于是把 `host.go:24` 的 `ptrString` 这类已经双向的助手报成单向——本包三处里正有一处是这种假阳性，`return hostValue(` 现已列入委托白名单。顺带查出一处独立缺陷，另立一刀：`FloatingDialog` 的面板既 `Left(func() { return pos.Get().X })` 又把同一个 `pos` 交给 `Draggable`，而兄弟件 `floating_panel.go:33` 的注释明令「再拿同一个信号写一遍 Left，面板就走到两倍远」，实测宿主写 `at.X` 为 420 时面板走到 810。另立的那一刀也已收，并且不止 dialog 一家：除「同一个 `pos` 既写进 `Left` 又交给 `Draggable`」（实测写 40 坐到 80、写 200 坐到 400，宿主写一段位移面板走到两倍远）之外，两家还有同病——装配那一轮 `room()` 量不到盒子，把 `lim` 直接写成 `{0,0}`，而内核 `draggable.go:181` 的 `reactive.Bind(offset.Get, ...)` 就在装配这一轮跑 `clamp`，于是宿主记住的上一次位置被夹回原点，`e.handle(func(){ d.set(to) })` 再把这个 0 写回宿主的指针（探针实测 `FloatingPanel` 起手 `at{60,30}` 落回 `{0,0}`，面板坐在 `{1,1}`）。`floating_panel.go:36-40` 的注释本来就写着「先给 +Inf 而不是 0：0 会把宿主给的初始位置压回原点」，可 `+Inf` 被紧接着那趟 `room()` 洗掉了——注释是对的，代码没做到。修法两处：dialog 的 `Left/Top` 钉 0，位置只留 `Draggable` 一处来源；`room()` 加一道 `a.W > 0 && a.H > 0` 的门，量到盒子才改写 `lim`。dialog 原先那句 `if used[0] > 0 { drag.Bounds = ... }` 同属「量到了才传」的旧写法，永远传不进去（实测把面板甩到 `at{1100,820}`、面板走到 2223，松手不夹），一并换成兄弟件的 `lim` 指针。`TestFloatingPanel` 里上一刀那条宿主外写断言也顺手从「至少挪了 60px」改成位移相等——实测这一段要挪 148px，桥只跟一半它原先照样报绿。回退源码红四条：`floating_dialog_test.go:22`（面板坐到 `{80,80}`）、`:43`（该挪 140 却挪了 280）、`sheets2_test.go:175`（面板在 `{1,1}`）、`:178`（宿主指针被改成 `{0,0}`）；`find(t, tt, "Match")` 实测能直接拿到面板本身（`{64,96,200,104}`），断言因此不必把主题内衬的像素算进去。这一刀不动桥，余量仍是 20 处 / 12 包（14 单向 + 6 赶装配帧）。dashboard 一刀：`helpers.go:204/214/224` 的 `ptrBool`、`ptrString`、`ptrInt` 同样只写了 `ui.Watch` 那一头，本包只用上前两座，都落在 `ReportExport` 的格式与「已导出」上；探针实测宿主从别处写 `exported = true` 后横幅根本不出现，写 `format = "PDF"` 后勾选仍钉在 CSV（`PDF=false CSV=true`）。三座收进一座带 `kit.EveryTick` 轮询的 `ptrValue`（具名助手一行委托，`what` 参数把原有 panic 文案保住），两条宿主外写断言挂进既有的 `TestReportExportDoneState`，摘回 `helpers.go` 只红这两条：`ops_test.go:85/93`，本包其余测试不受牵连。一刀之后余量 17 处 / 11 包（11 单向 + 6 赶装配帧）。health 一刀：`helpers.go:44/54/64` 的 `ptrBool`、`ptrInt`、`ptrFloat64` 同样只写了 `ui.Watch` 那一头，另两座摊在 4 个组件上（`Water` 的杯数、`Mood` 的脸、`BodyMap` 的区域、`Breathe` 的起停），`ptrFloat64` 本包无调用点；探针实测四站宿主外写全不跟（`Water` 停在「3,000 of 2,000 ml」且 12 格全亮、`Mood` `Low=false Good=true`、`BodyMap` `Chest=false Left arm=true`、`Breathe` 仍叫 Start）。这一座桥库里早有通用版 `kit.MirrorPtr`（`overlay.hostValue` 就是它的一行委托），所以本包不再手抄轮询：`ptrValue` 只留 nil 检查与那句带包名的 panic，三个具名助手一行委托；余下各包那座手抄的 `ptrValue` 也能照此收进 `kit.MirrorPtr`，另案。四条宿主外写断言挂进既有 tester，摘回 `helpers.go` 只红这四条：`body_test.go:114`、`care_test.go:86/110/236`。`TestWaterGlasses` 里「直接写 glasses 到不了按钮的夹取」那句注释正是本缺陷的自供，已改成实情——夹取写在按钮自己的 set 里，宿主外写绕得过它，上限仍只能由点满验。一刀之后余量 14 处 / 10 包（8 单向 + 6 赶装配帧）。files 一刀：`helpers.go:42/70` 的 `ptrValue`、`ptrSlice` 同样只写了 `ui.Watch` 那一头，24 处调用点摊在 20 个组件上；探针实测六站宿主外写全不跟（`FileList` 写 `sort=SortName` 后行序仍是 Size 序、`FileGrid` 与 `Thumbs` 写 `selected=0` 后 `Checked` 钉在 a.go、`FileSearch` 写 `query="z"` 后 a.go 仍在结果里、`UploadList` append 一项后停在「No uploads」、`FileTags` 写 `flags[0]=true` 后 Invoices 不亮、`Thumbs` 把 zoom 拨到 1 与 2 量到同一个瓦片宽度）。`ptrValue` 一行委托 `kit.MirrorPtr`（同 health），`ptrSlice` 留本包补 `kit.EveryTick`——那里的泛型约束是 comparable，切片进不去；轮询与回灌都按 `slices.Equal`，宿主重填一样的列表既不白重画也不反向再灌一遍。`FileTags` 与 `Starred` 的 `ptrBool(&(*sel)[i])` 指的就是切片那一格，轮询现读 `*ptr`，所以就地改也跟得上。`TestFileGrid` 的「宿主写 selected 推不动视图」与 `TestFileTagsAndThumbsMove` 的「宿主直接写 zoom 推不动 1.0 的视图」都是本缺陷的自供，已改成实情；`TestFileList` 另钉一句「宿主换排序不该算成用户改动」，双向化只把宿主的写搬进信号，不该推 `OnChange`。本包每枚标签都带同名 Tooltip，读 `Checked` 得先 `MoveTo` 把指针挪开（同 `agent` 那处量具坑），故拿刚点过的 Urgent 作对照证明找对了人。一刀之后余量 12 处 / 9 包（6 单向 + 6 赶装配帧）。`schedule` 一刀：`helpers.go:252/279` 的 `ptrState`、`ptrFlag` 同样只写了 `ui.Watch` 那一头，13 处调用点摊在 13 个组件上（`ptrBool`/`ptrInt`/`ptrString`/`ptrTime` 四座具名助手全委托前者）；本包每处镜像都喂给 `Checked`、`ui.Show`、`Disabled` 那一头的读数，又无一处 `Tooltip`，`tt.Checked` 直接量得到。探针实测六站宿主外写全不跟（`Booking` 写 `day=0`、`slot=11:00` 后高亮钉在点过那格，写 `confirmed=false` 后横幅不收；`Availability` 写 `selected[0]=false` 后对勾不消；`CalendarList` 写 `visible[0]=true` 后计数停在「0 of 1」；`RSVP` 写 `response=No`、`Reminder` 写 `choice=1h`、`ScheduleSend` 写次日 08:00 后亮的那颗都不换）。`ptrState` 一行委托 `kit.MirrorPtr`（同 health），`ptrFlag` 交不出去——那里的泛型约束是 comparable，切片进不去——留本包补 `kit.EveryTick`，且轮询与回灌两头都要先看长度：宿主可能把切片改短（删一本日历），旧写法 `(*list)[i] = v` 在那种长度下自己就踩空。双向化在本包牵出一处会崩的问题：`Booking` 的横幅写 `days[dayBy.Peek()]`，而 `ready()` 只比过 `>= 0`，宿主事后递一个越界下标就是 `index out of range [99] with length 7`（摘掉长度守卫实测即崩），故把上界也钉进读数，越界算「没选中」——按钮关着，不是崩。七条断言挂进既有 tester，摘回 `helpers.go` 只红这七个测试，本包其余不受牵连。一刀之后余量 10 处 / 8 包（4 单向 + 6 赶装配帧）。`mail` 一刀：`helpers.go:88/114/129` 的 `ptrValue`、`ptrSlice`、`ptrMap` 共用一座 `watchBack`，它的 `ui.OnFrame` 回调在「值相同」时 `return false`，内核一见 false 就 `l.Stop()`，而信号又是从那根指针播种的，首帧即等值——这道轮询一帧就永久停手，与单向同病。`ptrValue` 一行委托 `kit.MirrorPtr`（同 health / schedule），`watchBack` 删掉，轮询以 `kit.EveryTick` 写进 `ptrSlice` / `ptrMap` 两座：泛型约束是 comparable，切片与映射交不出去。入向先比内容再 `Clone`：不克隆就让信号与宿主共用同一片底层数组，宿主就地改一格，比出来永远「相同」。探针实测四站宿主外写全不跟（`ComposeWindow` 填齐草稿后 Send 仍点不动、`MailThread` 换掉 `*open` 后正文显隐原位不动、`NotificationSettings` 换整片表与就地写 `settings[0].Email=false` 都不跟、`OutOfOffice` 写 `End` 与 `Enabled` 后日期行和文案都不换），六条断言挂进既有 tester，摘回 `helpers.go` 只红这四条测试的六处：`mail_test.go:106/178/310/315/373/378`。桥一活就牵出一处会删错人的：`Recipients` 的 chip 按装配那轮记下的 `j` 删人，宿主把 `to` 就地调序后镜像跟着换了内容，`j` 指的已是新坐进那一格的地址——按下 ana 删掉的却是 ben（`TestRecipientIdentityDuringReorder` 先前正因为镜像冻住才绿），改成按地址 `slices.DeleteFunc` 摘人，摘不到就什么都不做。`OutOfOffice` 的正文本想断文本域里的字，实测 `Texts()` 压根不出一个没被编辑过的域的内容，ptrString 那一路因此改由 `ComposeWindow` 的 Send 可点性来量。一刀之后余量 7 处 / 7 包（4 单向 + 3 赶装配帧）。`content`、`devtools`、`marketing` 一刀：三包各自抄了一份 `watchBack`，且都只有本包的 `ptrValue` 一个调用者，病灶与 mail 同型——`ui.OnFrame` 在「值相同」时 `return false`，内核一见 false 就停掉这条 loop，而信号又是从那根指针播种的，首帧必然等值，读回只剩装配那一刻。三处 `ptrValue` 的约束都是 comparable，一行委托 `kit.MirrorPtr`，`watchBack` 连删三份。探针实测六站宿主外写全不跟：`PrevNext` 写 `current=2` 后邻居名仍是 Quickstart / Book a kiln，`WasHelpful` 写 `vote=Helped` 后 Yes 不勾、致谢那行不现，`Errors` 写 `selected=b` 后勾选仍钉在 TypeError，`Flags` 写 `flags[1].On=true` 后那一行不亮、计数 chip 停在「0 of 2 on」，`BillingSwitch` 写 `yearly=true` 后仍是 $24 且那句按年结算不出，`FAQ` 写 `open=Any fees?` 后收起的那行不现。六条断言挂进各包既有 tester，摘回三份 helpers 恰红这六处：`reading_test.go:82/97`、`ops_test.go:317`、`tools_test.go:265`、`offers_test.go:110/171`。这一刀没牵出 mail 那种按装配位点回写、会删错人的连带缺陷：六站要么拿值比（`sel.Get() == g.ID`、`v.Get() == a.v`、`(i == 1) == sel.Get()`），要么宿主交来的就是那一格的地址；只有 `Flags` 交出去的是装配那一轮取到的 `&(*flags)[i].On`，宿主整片换掉切片时那格会与视图脱钩，本轮只测就地改一格，换片另议。`button` 一刀：这里的 `ptrBool` 比前三包更空一层——连 `ui.Watch` 都没有，只 `ui.NewSignal(*ptr)` 取装配那一刻的快照，回写全靠 `togglePtr` 在点击里手动 `*ptr = sig.Get()`；宿主从别处翻这一格，已摆好的那颗按钮永远不认，十件共用这座桥（`Toggle`、`ChipButton`、`PlayButton`、`ExpandButton`、`FollowButton`、`StarButton`、`ThemeToggle`、`VoiceButton`、`SpeedDial`、`DropdownButton`）。桥收进 `kit.MirrorPtr`，`togglePtr` 那一笔手写回留着：桥的写回排在下一个 tick，而点击回调同帧就要从 `*ptr` 读到新值，已补注释说明。六条断言取红在修前——`states_test.go:107` 与 `states2_test.go:42` 写 `on=true` 后 `Checked` 仍是 false，`actions_test.go:93` 写 `following=true` 后 texts 仍只有 `["Follow"]`，`actions_test.go:219` 写 `open=true` 后那一排动作不出，`toggles_test.go:69` 写 `playing=true` 后不按下，`toggles_test.go:88` 写 `expanded=true` 后 `AccessInfo.Expanded` 仍 false（`ExpandButton` 不走 `Checked`，只能量无障碍树）；摘回 helpers 恰红这六处同一读数。本包新量具 `hostTick`：`settles` 见没有帧在等就直接返回，而宿主改字段不打招呼，故另走 `Advance(200ms)` + `Frame`；轮询走 `kit.EveryTick` 的定时器，不记进 `FrameRequested`，原有的「动画该停了」断言不被撑红。一刀之后余量 3 处 / 3 包。`learn` 一刀：`helpers.go:175` 的 `ptrState` 与前三刀同病——`ui.NewSignal(*ptr)` 加一条 `ui.Watch` 把值写回宿主，缺的是把宿主的写读回来的那一趟轮询；13 处调用点摊在 11 个组件上（`ptrBool`/`ptrInt`/`ptrString` 三座具名助手一行委托它，只有 `true_false.go:43` 直接用泛型那座），收进 `kit.MirrorPtr`（同 health / schedule / mail）。六条宿主外写断言挂进既有 tester，摘回 `helpers.go` 恰红这六处同一读数：`practice_test.go:142`（写 `said=Unsaid` 后重判不出新词）、`:187`（写 `shown=false` 后提示正文还挂着）、`:308`（写 `followed=false` 后脸上仍是「Following」）、`study_test.go:54`（写 `up=true` 后 `Checked` 不动）、`:86`（宿主重置后点 Check 不重出判词）、`:297`（宿主把答案写进去后 Check 仍被空串判掉）。其中 `:142`、`:86`、`:297` 三处的判词是在 `ui.Show` 体内用 `Peek()` 一次性算的，宿主写字段不会让已展开的分支重跑，故断言写成「重置→再点一次」，桥的通断这才直接改变点击结果。`TestQuizChecks` 里那句「判过的题只装配一次：重开一局要换新宿主与新窗口」本是这缺陷的自供，已改成实情——桥活了以后同一个 tester 里就能重置重判，只有按值递进来的题面与选项仍需重建。本包 `settles` 只推进两秒、不做「没有帧在等就早退」那一手，故新量具 `hosted` 就是 `settles` + `Frame`。Syllabus/Recall/Vocabulary 三处不铺断言：后两座按钮的 Label 与行内 Text 重名、find 落在哪一颗不一定，Syllabus 量的是 `Expanded` 而收起后正文是否还在 `Texts()` 里也没证。一刀之后余量 2 处 / 2 包。`motion` / `media` 一刀，普查终账到此清零：`motion/helpers.go:161` 的 `ptrString` 只有 `ui.NewSignal(*ptr)` 加一条把值写回宿主的 `ui.Watch`，缺的是把宿主的写读回来的那一趟轮询，唯一调用点是 `toolbar_dynamic.go:90` 的 `qSig`——宿主在挂载之后改 `query`，输入框读到的还是装配那一刻的空串。断言新写为一条 `TestToolbarDynamicHostQuery`，摘回 `kit.MirrorPtr` 恰红这一处：`toolbar_dynamic_test.go:84`（写 `q = "drift"` 后字段仍读回空串）；顺带记一条量具事实——文本框里显示的字可以走 `tt.AccessByRole(ui.RoleTextField, "")` 的 `Value` 直接读，不必比像素。同包的 `ptrBool`（`helpers.go:145`，落在 `morphing_dialog.go:30`、`pull_refresh.go:38`）不在账内：它那句 `ui.OnFrame(... return true)` 每帧都问、从不停手，跟得住宿主的写，与 `account` 那四处「等值就 `return false`、内核一见 false 便停」不是一病，只待与其余手抄一并收进 `kit.MirrorPtr` 去重（已收，见本段末尾）。`media/helpers.go:80` 的 `ptr` 是死代码：连测试在内没有一个调用者，本包在用的是同文件那座带 `kit.EveryTick` + `last` 记账的 `host`，于是连注释一并删掉，`go test ./media -count=3` 零牵累。motion 的 `settles` 与 button 同形，见没有帧在等就直接返回，而宿主写字段不打招呼，故 `helpers_test.go` 补一条 `hostTick`。一刀之后余量 0 处 / 0 包。去重一刀：`kit.MirrorPtr` 库里早有，各包却仍各抄一份，抄出的形状还不一模一样——`account`、`chat`、`dashboard`、`data`、`desktop`、`finance`、`form`、`input`、`media`、`navigation`、`project`、`shop`、`social` 十三家的 `ptrValue` / `host` 如今全部一行委托 `kit.MirrorPtr`，本包只留 nil 检查与那句带包名的 panic；手抄版多出来的两笔是空转——`Signal.Set` 自己比过等价、`kit.EveryTick` 自己在 `OnCleanup` 里 `cancel`，于是 `last` 记账与 `alive` 闸一并去掉（`media.host` 连那道闸都没携）。同刀收三处散装：`home.ptr`（17 个调用点）、`chart.sel`（chart 各件的 `picked`）、上面挂着的那座 `motion.ptrBool`，`home.hostKey` 改走 `kit.Mirror`——只读不回写，正是 `Mirror` 的形状。`ptrBool` 原先拿 `ui.OnFrame` 且 `return true`：内核 `frameclock.go` 写明组件没了这条链就停，所以它跟得住宿主的写也不算错，错在窗口没变化也每帧索要——换成定时器轮询后不占帧预算。这座桥仍有牙，两处变异实测：摘掉 `Mirror` 的轮询半座，`go test ./...` 报红 24 个包；摘掉 `MirrorPtr` 的写回半座，报红 27 个包（含 `examples/demo`）；本刀之后重跑前者，`chart`（`TestLiftedSliceHits`）、`home`（`TestBlindsSlider`、`TestThermostatSteps`、`TestThermostatInkFollowsTarget`）与 `motion` 一并进红列，三处新收的读数有东西看着。余下的手抄桥按形状留案，交不进 `comparable` 约束的 `MirrorPtr`：切片那一头 `data.track`、`navigation.ptrList`、`form.ptrList`、`input.ptrList`、`shop.ptrSlice`、`files.ptrSlice`、`mail.ptrSlice`（信号得自带 `slices.Equal`，两头都要克隆），映射那一头 `mail.ptrMap`（`maps.Equal` + `maps.Clone`）与 `social.ptrMap`（镜像的是 map 里那一格，取不到地址），判等另有其式的 `datetime.hostState`（`time.Equal`），带副作用的 `choice.ptrValue`（要记一笔 `hostMoves` 才分得人手与宿主）、`schedule.ptrFlag`（先看长度，宿主能把切片删短）。真要收干净得给 kit 再加一座带判等函数的镜像（顺手省掉 `files` 那种每 tick 白克隆一次），另案。这一刀按形状把交不进去的理由写进各站自己的注释（九文件十处：五座切片、`social.ptrMap`、`datetime.hostState`、`choice.ptrValue`，另加 `data.bind` 与 `desktop.bind` 那两座只管件往宿主一回的——`MirrorPtr` 自带轮询，`Mirror` 又不回写，kit 里没这一座），顺带改掉三处与代码不符的措辞：「下一帧」→「下一拍」、「per-frame poll」→「per-tick poll」、`navigation` 与 `input` 那句「与 `ptrValue` 同一座桥」指名 `kit.MirrorPtr` 并说明拦住它的是 `comparable` 约束。
  配套的 `TestTaskRowCheckFollowsHost`、`TestNotificationDotFollowsHost`、
  `TestExportMenuExpandedFollowsOpen`、`TestRowActionsExpandedFollowsOpen` 都是摘掉镜像就红的行为
  测试——前两条数主题色像素与字重，后两条比 `AccessByRole` 里的 `Expanded`（弹层开了而按钮仍报
  收起，正是旧代码的错）。`Checked()` 读不了 `.Expanded()`，只能走无障碍树。
- **`dashboard` 加了同口径的 `quietIn`**：`TestRangeBarReadsFollowTheRange` 数的是可见的日期
  文本与 chip 的单复数，再比 `AccessByRole` 里的 `Checked` 与宿主指针的落回。摘掉 `range_bar.go`
  的三只镜像，这条测试即红，巡检也会把 `.Checked(*compare)` 那一行报成装配期裸读。这一句对 `dashboard` 也已被实测推翻：整包 `quiet` 挂上 `settles` 后报出 20 处，再补掉没走守卫的 tester 又露出 `realtime.go:60`，共 21 站，无一是裸读或越界写，全属「恒定目标」——`devices` / `error_rate` / `latency` / `traffic` 四条把 `[]*ui.Animated` 降成 `[]float32`，其余那些由装配期量一次定下的比例与脸色直接去掉包装；`revenue.go:58` 是另一类，`unit(on || bHot.Get())` 在选中那颗首轮短路、信号没被订阅，故改成先无条件读一次再判。21 站都拿 `git checkout` 回退一遍复现红（恰好报回这 21 行）。本包 80 个 Test 现在 66 个走 `settles`、5 个因心跳与告警点一直索帧套不上 settles、只在收尾补 `quiet`、8 个不建 tester、1 个（`TestAnomalyOffscreenValidation`）在建 tester 那一步就 panic，断言无从落地。
- **`overlay` 的巡检守卫落在建窗那一步**：`helpers_test.go` 新增 `newView(t, view, w, h)`，在
  `t.Cleanup` 里替该窗交一份 `quietView`（本包已有一件叫 `quiet`，守卫因此换个名字），十五个测试文件
  里的 68 处 `ui.NewTester` 全部改走它——逐条测试手写 `quiet` 很容易漏，一漏那扇窗就没人看。为了让
  守卫能上，顺带清掉本包仅剩的四笔：两件见上面的「修复」，两条测试里交去轮询的 `query` 闭包从
  `Get` 改成 `Peek`（`kit.Mirror` 每 tick 现问，问的那一眼本就在绑定外）。
- **修好 `examples/demo/TestAutoRenderIsQuiet` 的空转守卫**：`ours` 原先拿模块路径
  `github.com/barryzxy/iotgo-mygo/` 当前缀比，而 Tester 报的是编译期的绝对源文件路径
  （`Z:/…/iotgo-mygo/overlay/x.go:47`），两边永不相交，「装配体里读到不跟的信号」与
  「装配体里写信号」两条断言从写下起一次也没判过。现在从工作目录往上找 `go.mod` 取模块
  根作前缀，并加一条 `runtime.Caller` 自检——前缀再判不中就直接报错，不许静默空转。这两条
  今天才真正开始生效，本轮量到本库的 untracked 读数与越界写均为 0。

- `layout` 的两支 TriPane 几何测试：`TestTriPaneFoldedRailStaysAtTheEdge` 锁住「右栏合着时拖左柄，
  工具条仍贴住窗口缘、让出宽度的是中栏」，`TestTriPaneFillsItsRow` 锁住「放进横排父级时三栏铺满窗口高」；断言的都是几何量，不依赖文案。
- `layout.ControlStack` 锁定竖排默认间距等于 `theme.ControlGap`，防默认档被抹平。
- `internal/archtest` 新增图标尺寸守卫：非测试的图标行不得再写裸 `.Size(16, 16)`/`.Size(14, 14)`，须取 `theme` token。
- `components` 的脸等高契约按密度档参数化：文字脸（`TextBox`/`ChooseFixed`/`Button`）
  在 `Spacing` 4/6/8 下仍同行等高、dense 仍更矮，锁住「走 `theme.ControlPadY` 才能随密度整排收放」。
  经此发现 `button.IconButton` 的方格是定长 `Space(8)`（仅在默认密度与文字线对齐，非由线盒导出），故不随密度同速收放——属已知设计取舍，跨密度对齐只在默认档断言。
  同一条链在 `shell` 侧也钉了一遍（`density_test.go`）：`theme.Use` 只发布一张表、不发信号，宿主得推主题函数读的那格代号，壳才会重装配、`theme.Space` 与 `Inset.Pad` 才按档收放；只 `Use` 不推则连主题都不重问，注释同步说清。
- `appkit/faces_test.go` 把 `input.IntegerField`（`NoLabel`）加进那一排脸：同一行摆完的
  整数框与按钮/输入框/下拉同高，且随 `Spacing` 4/6/8 一起缩放——谁把字段名那一行画回来、
  或把手写的内衬换成档值，这里就先红。
- `internal/archtest` 新增 face 内衬守卫，双向夹住「脸必须走单一源」：
  正向按文件守——`button`/`input`/`choice` 三个已知触发脸文件必须引用 `theme.ControlPadY`，
  谁换回裸 `t.Space` 即失败；负向 AST 扫——纯控件包（`button`/`input`/`components`，只住脸不住
  列表行）里任何 `.Padding` 纵向首参手抄成档值 `Space(1.5)` 即失败，新写的脸也抓得到。
  `choice` 不进负向扫，因其 `.Padding(t.Space(1.5), …)` 是下拉 option 行的列表密度，tie 到 `ControlPadY` 反是错误耦合，改由正向按文件守 + 跨密度等高兜住。
- `internal/archtest` 新增 `checkKeying`：把「身份构造前绑定」制成机械闸。判定只看接收者
  ——`c.Key(...)` 的接收者是 Context，而任何 `X(...)...Key(...)` 的接收者总是一次调用的结果
  （即已建好的元素），链式再多层也落回同一个根；Tester 的 `tt.Key` 接收者是 Ident，不误伤。
- `internal/archtest` 再加两条闸：`checkAxes` 守「一个组件只有一根外观轴」（一个文件最多
  一个导出的 `XxxVariant`/`XxxSize`，转口别名与 `LogLevel` 这类领域数据不算）；
  `checkThemeInstall` 守「类目包里不许调 `SetTheme`」。两条与 `checkComponents` 挂同一个门
  （`isCategory`，tier 2–5），所以 theme 与 shell 这些「本来就该装主题的地方」天然豁免。
  全库现行 44 个类目包零误报：导出的外观枚举只有六处，每文件一处，天然满足。
- `examples/demo` 新增手写示例表 `handmade` 与 `TestHandmadeDemos`：`button.Button`、
  `input.TextInput`、`overlay.AnchorMenu`、`layout.ScrollArea`、`form.SettingsPage` 五件（它们是
  宿主 `ui_kit.go` 的底座，用法承诺错了会散播到八个宿主仓）在自动舞台之外各有一段手写的
  真实用法，测试按注册表键逐件驱动并只断言包级状态字段：点两下要见计数、回车之前不得见
  提交值（钉住 `Submitted` 不是 `Changed`）、禁用项不得响应、滚动要真改 `ScrollState.Y`、
  切分类要写回 `*string`。`form.SettingsPage` 里的开关那一路不在这里测：`Find(标题)` 命中的
  是标题文字块，靠像素偏移去够开关只会把布局钉死，改由 `choice`/`form` 包自己的测试兜住。
- `components/action_button_test.go` 守住表驱动的四条承诺：点击跑 `Run`、按键与点击跑
  同一个 `Run`（一屏只有一处动作实现）、`Enabled` 为假时按钮真的点不动、改键后按钮念出的
  键位跟着换；未注册的 ID 当场 panic，而不是让界面上凭空少一个按钮。
- `internal/archtest` 的 `checkImports` 放过外部测试包（`package x_test`）：它的身份是 x 的一个
  消费者，import 谁都不进生产构建，拿分层卡它只会逼人少测一样东西（`kit` 的挂起件要真下拉
  就得 import `choice`）。包内的测试（`package x`）照旧要守，audio 那一条也不跟着豁免——
  它管的是用法而不是依赖方向。
- `checkGoneAPIs` 对 `win.Invalidate()` 放行：1.0 删的是元素与上下文上的那一个，
  `(*mygo.Window).Invalidate` 还在，而且是宿主「换了主题请整扇窗口重画」的唯一入口。放行按
  接收者名字的后缀认（`win`/`window`），只比后缀不比包含；元素上写错仍旧编译不过，所以这条
  词法判断就算漏也不放坏。补了三条 `TestRulesCatch` 用例夹住这条边界。
- `notes`、`notebook`、`software`、`toolkit` 进 `migrated1_0`，四条 1.0 守卫从此管着它们。`toolkit` 另登记为 tier 6（与 `shell` 同层、互不 import），Makefile 的 `GODIRS` 一并补上——漏进那张表不会报错，只是这个目录从此没人格式化它。那一页后来拆到 `tmaitools`：它登记为 tier 5（与 `code` 同层，所以彼此够不到，拼目录仍归 `toolkit`）并进 `ours`（公开面是 `Page` 与目录数据，「一文件一导出件」与签名规矩在这里是假命题），`GODIRS` 与 `migrated1_0` 两份名单同步补上它。这一包随后把 `Builtin()` 改成 `Builtin(Options{})`（破坏性，但仓外尚无调用点）：目录里每一句给人看的字——分组名、分节名、工具名与说明，连同二十二件面板的字段标题、按钮字与报错句——都过一遍宿主的 `Options.T`，宿主递自己的 `i18n.T` 就能整扇跟着语言走，不必再逐字段补词；Unix 时间那件的长日期与「距今多久」是排版而非查词，另立 `LongDate`/`Since` 两个字段。留 `Options{}` 即英文原样，钩子答出空串也当作没译而用回原文。`Keywords` 与 Base64、JSON、CRC、URL、IEEE 754、SHA-256、BCD、Varint、ASCII 那些专名有意不过钩子；色值那件里 Hex、RGB、HSL、CSS、Alpha 五行读数标签同理留原文，只有面板名、输入框与那句报错过钩子；限流电阻那件的 E6、E12、E24 是标准号而非话，不过钩子，但 `Supply (V)`、`Target (mA)` 这种「标题带单位」的整句过——单位挂在标题上，宿主想写「供电（V）」就连着括号一起换。
- `notes/mdhtml.go`、`notes/mdpdf.go`、`feedback/veil_test.go` 三处超限注释按 15 词档重排；
  `form.SettingsSections` 从 `settings_page.go` 拆到自己的文件，满足「一文件一导出件」；
  `notes/mdpdf.go` 挂进行数债（PDF 写出器一族拆开只会把同一段协议写在两处）。
- `internal/archtest` 新增 `TestGoFormat`：整仓每个 `.go` 都要过 gofmt。它盯的是 CRLF——
  `migrate-ui` 那类机改在 Windows 上写出 CRLF，编译照过、`go vet` 照绿，只有 gofmt 认，
  而后果是整文件换行重写把真改动埋进假 diff。走 `go/format` 而不 exec gofmt，宿主侧
  没有 make 也跑得到。`make check` 里相应接了 `fmt-check`；`make fmt` 也修好了（GODIRS
  里的 `components` 早已不存在，gofmt 点不到目录就退 2，它一直在报错退出），并补进
  `appkit` 与 `smithchart`。
