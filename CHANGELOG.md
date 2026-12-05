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

### 新增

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

### 优化

- **工具条「脸等高」立成契约**（`components/faces_test.go`）：无边框按钮补回
  1 DIP 边框槽，使 `Button`/`TextBox`/`ChooseFixed`/`IconButton` 落在同一行高。
- `shell` 侧栏品牌图标与文字间加间距；`components.NavItem` 加滑动胶囊动画并移除
  与选中态重复的 `Selected` 语义；`rail`/`nav` 行点击补 `select` 音效，与 `NavRail` 一致。

### 测试与守卫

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
