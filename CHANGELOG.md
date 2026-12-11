# 更新日志

本文件记录 iotgo-mygo 设计系统库对外可见的变更，供宿主应用（tmai-iotgo-* 系列）
在升级依赖时对照。遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)
分组，版本号遵循[语义化版本](https://semver.org/lang/zh-CN/)。

本库当前不打 tag，宿主以伪版本（pseudo-version）锁定；升级时对照「破坏性变更」
一节决定是否需要同步改调用点。

## 未发布

### 破坏性变更

- **快捷键引擎提层**：快捷键解析从 `components`/`button` 抽出为顶层包 `hotkey`
  （平台判定、修饰键序、键名本地化都在此）。`button.ShortcutButton` 的入参由
  「修饰键 + 主键分离」改为单一 `keys string`（如 `"mod+s"`），格式化交回 `hotkey`
  按平台渲染。宿主原先手拼修饰键文本的调用点需改传规范串。
- **移除 `icon/view_test.go`** 等随 API 演进过期的旧测；`icon.View` 文档已校订。
- **六个件名对齐 MyGo 原生名**：`input.TextBox`→`input.TextInput`、
  `input.AutoTextArea`→`input.TextArea`、`input.Suggest`→`input.Autocomplete`、
  `form.FieldBox`→`form.Fieldset`、`choice.OptionGroup`→`choice.RadioGroup`、
  `data.GridList`→`data.GridView`。只改确证的薄封装：语义不同的领域件
  （`input.MultiCombo`、`navigation.AccordionNav`、`layout.Scroller`、
  `layout.ScrollArea`、`data.PropertyGrid` 与各 `input.*_field`）一律不改。
  旧名不留别名也不留委托，`Options` 类型名随件名同改，宿主需跟着改调用点。
- **`button.ShortcutButtonOptions.Variant` 移除**：本件改为委托 `button.Button` 绘制，
  键帽样式由键形决定（裸键贴左上角、组合键不占脸），调用方不再选档。`Disabled`/
  `Platform` 不变，点击与听键的行为也不变。
- **`hotkey.Bindings.Dispatch()` 不再返回触发的动作 ID**：MyGo 1.0 的快捷键是注册式的
  （`ui.Shortcut(mods, key, fn)`），键在输入事件里回调而不在绘制轮里轮询，派发那一刻
  根视图早已画完，没有值可回。宿主原先 `if b.Dispatch() != "" { … }` 的写法要改成把
  通知放进 `Action.Run` 自己发。注册随包住 `Dispatch()` 的组件一起失效，`Bindings` 内部
  加了键位表版本信号并在 `Set`/`SetKeys`/`ApplyOverrides`/`RestoreDefault`/`RestoreDefaults`
  时自增，所以设置页改键会自动带着宿主重建、把注册换新；宿主不需要为此自己做刷新。

### 新增

- **`notebook` 笔记本窗口与编辑层包**：接着 `notes` 往上收的那一层——把住在
  `tmai-iotgo-modbus/internal/app` 的笔记本界面（那一扇窗口、块级编辑器、格式工具条与
  斜杠菜单、表格与图片、双链替身、大纲树、拖放、导出、更新说明种子）整包上收，六个宿主仓
  共用一份而不再各抄一遍。公开面为 `New(Options) *Book` 与 `(*Book).ShowNotebook()`，外加
  `View`/`KV`/`Level`/`RefHooks` 与三把存储键 `KeyGlobalNote`/`KeyLegacyLibrary`/
  `KeySeededRelease`（字面串与旧版逐字相同，老配置读回还是同一条记录）。库不建词条表：
  文案走 `Options.Text/Textf/Count/Ago`，本地存储走 `Options.KV`，日志走 `Options.Log`，
  域内那两式链接走 `Options.Refs` 的四个钩子（Resolve/CodeLink/Open/Preview）——话怎么说、
  跳到哪一页仍归宿主，本包只管画与记账；连视图偏好也交给 `Options.LoadView/SaveView`，
  因为「怎么看」是宿主 settings 里那一条。定在第 7 层（shell 之下、examples 之上）：
  它要开窗、要表格与弹层，而 `registry_gen.go` 会把每个有导出件的包 import 进
  examples/demo，demo 因此升到第 8 层。正文按「契约、视图、状态、草稿、库操作、编辑、树、
  窗口」分文件守每文件 < 500 行的规矩；窗口内容包在 `ui.DynamicOn(Options.Rev.Get, …)`
  里，宿主必须传应用级那个重装配信号，否则切换主题推不动正文。正文行距另留一格
  `Options.EditorLineHeight`（留 0 即用内核默认的 1.5）：各支侧栏标签自己的字号不同，
  同一个倍数摆出来的松紧不是一回事，本包不替宿主拿这个主意。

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
  那条通道；界面层（窗口、编辑器、渲染）见上面的 `notebook` 包。

- **`software` 软件分享货架包**：把原本住在 `tmai-iotgo-modbus` 里的「平台软件
  展示 + 下载 + 安装」整页上收到库，六个宿主仓共用一份。公开面为
  `New(Options) *Shelf` / `(*Shelf).Page()` / `(*Shelf).Take()`，外加
  `ParseApps`/`ParseCatalog`/`SafeName`/`Fetch`/`VerifySHA256` 等纯函数。库不做
  的事一律注入：发布服务的会话与三次 HTTP 往返走 `Cloud` 接口，工作线程回主
  线程走 `Post`，落包目录走 `PackagesDir`（库不引 xdg 依赖），取字节的唯一可信
  地址走 `Service`，界面文案走 `Words`（默认英文，宿主传 `T()` 覆盖），日志走
  `Logf`，把包交给系统运行与在文件夹里显示走 `Launch`/`Reveal`（不传则退到
  `mygo.Shell`，宿主测试可递一个假的进去）。开窗、标题、主题与 toast 仍归宿主：
  本包定在第 5 层，够不到 `shell`。
  货架为左右分栏（左软件列表、右版本流），发布说明默认折叠三行可展开，本机
  平台高亮描边；Download 只落包，Install 落包后交给系统运行。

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
- **`icon`/`flag` 陈列件**、**`chat` 会话状态与玻璃输入区**。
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

### 修复

- **`layout.TriPane` 在右面板合着时不再让右侧工具条脱离窗口缘**：旧实现于装配那一刻把中栏
  钉成「窗口宽 − 条宽 − 左栏宽」的 DIP 数，并把这个数同时当成 `FirstMin`。MyGo 的
  `SplitLimits.fit` 里「a minimum wins over the room」，于是拖过左栏手柄之后那个数就成了陈值：
  中栏抱着旧宽不放，多出来（或不够）的一段全落进第二格，而工具条是定宽、`NoShrink` 的一列，
  只贴在那一格的头里——条与窗口缘之间因此空出一条带，看到的就是「拖左栏，工具条不跟着走」。
  拖动只改布局不重装配，所以任何装配期算出的定值拖完都是陈值。现改为合着时手柄量的是工具条
  那一格（`SplitElement.Second()`，内核正是为「贴在窗口末端的面板」准备这个模式）：条钉在
  `RailWidth`（下限等于上限，仍拖不动，视觉上还是那条 1 DIP 的线），中栏拿剩余，地板交给
  `CenterMin`。右面板打开、以及没有 `RightRail` 的两条分支未动，导出签名也不变。
  `TriPaneOptions.CenterSize` 的文档补写了这一条例外。宿主侧「面板合着时不要按剩余反推面板宽」
  仍要自己守卫——那是各 app 仓 `OnChange` 里的事，库不替它记账。

### 优化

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

- `layout.TestTriPaneFoldedRailStaysAtTheEdge` 锁住「右栏合着时拖左柄，工具条仍贴住窗口缘、
  让出宽度的是中栏」：断言的是条的 X 与中栏右缘这两个几何量，不依赖任何文案。
- `layout.ControlStack` 锁定竖排默认间距等于 `theme.ControlGap`，防默认档被抹平。
- `internal/archtest` 新增图标尺寸守卫：非测试的图标行不得再写裸 `.Size(16, 16)`/`.Size(14, 14)`，须取 `theme` token。
- `components` 的脸等高契约按密度档参数化：文字脸（`TextBox`/`ChooseFixed`/`Button`）
  在 `Spacing` 4/6/8 下仍同行等高、dense 仍更矮，锁住「走 `theme.ControlPadY` 才能随密度整排收放」。
  经此发现 `button.IconButton` 的方格是定长 `Space(8)`（仅在默认密度与文字线对齐，非由线盒导出），
  故不随密度同速收放——属已知设计取舍，跨密度对齐只在默认档断言。
- `internal/archtest` 新增 face 内衬守卫，双向夹住「脸必须走单一源」：
  正向按文件守——`button`/`input`/`choice` 三个已知触发脸文件必须引用 `theme.ControlPadY`，
  谁换回裸 `t.Space` 即失败；负向 AST 扫——纯控件包（`button`/`input`/`components`，只住脸不住
  列表行）里任何 `.Padding` 纵向首参手抄成档值 `Space(1.5)` 即失败，新写的脸也抓得到。
  `choice` 不进负向扫，因其 `.Padding(t.Space(1.5), …)` 是下拉 option 行的列表密度，tie 到
  `ControlPadY` 反是错误耦合，改由正向按文件守 + 跨密度等高兜住。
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
