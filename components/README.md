# components：宿主聚合层

这一层不是组件库，而是 **迁移层**。`tmai-iotgo-modbus`、`tmai-iotgo-bridge`
两仓的 `internal/app/ui_kit.go` 里有一批自造 helper，绝大多数在库里已有直接对应，
剩下四类真正没有对等的收在这里。迁移时只换 import 与调用名，不重写页面。

## 撞名必读

两仓现在 import 的是 `github.com/oneo-me/onevra/source/components`，本包叫
`github.com/barryzxy/iotgo-mygo/components`，**同名不同物**。同一文件里两者并存时
必须给本包起别名，仓库内的既有惯例是 `kitui`：

```go
import (
    kitui "github.com/barryzxy/iotgo-mygo/components"
    "github.com/oneo-me/onevra/source/components"
)
```

## 本层提供

| 入口 | 说明 |
|---|---|
| `Choose` / `ChooseFixed` / `ChooseSearch` / `ChooseSearchFixed` | 泛型值绑定下拉，底座是 `choice.Select[T]`，返回 bool 贴合宿主写法。 |
| `HoldDanger` | 两次点击 + 武装过期的高危确认，与 `button.HoldButton`（按住填充）语义不同。 |
| `Tabs` + `TabsResult` | 把 `navigation.TabBar` 的 `(root, panel)` 与回调包成宿主习惯的结构体。 |
| `RailItem` / `RailItemTip` | 侧栏折成图标条时的单独一行。 |
| `NavItem` / `NavExternal` / `NavChildRow` | 侧栏的单行、外链行与二级行。 |
| `NavMarkRow` / `NavMarkBox` | 给已在别处画好的行或卡片补上「路由选中」外观。 |

## 迁移对照

Onevra / 宿主调用 → 本库调用。图标入参一律 kebab 名字符串，`lucide.Save()` → `"save"`。

| 宿主在用 | 迁移后 |
|---|---|
| `appButton(c, label, variant)` | `button.Button(c, label, button.ButtonOptions{Variant: ...})` |
| `busyButton(c, label, variant, busy, idleIcon...)` | `button.LoadingButton(c, label, busy, button.LoadingButtonOptions{Icon: "send", Variant: ...})` |
| `iconButton(c, icon, _, _, label)` | `button.IconButton(c, label, "trash", button.IconButtonOptions{Flat: true})` |
| `denseIconButton(...)` | 同上再加 `Dense: true` |
| `labeledIconButton(...)` | `button.IconLabel(c, label, "save")` |
| `badge(c, text, options)` | `display.Badge(c, text, display.BadgeOptions{Variant: ..., Icon: "activity"}).AlignSelf(ui.Center).Shrink(0)` |
| `segmented` / `dialogSegmented` | `choice.Segments(c, label, labels, selected)` / `choice.IconSegments(...)`；要页签外观则 `TabsOptions{TabBarOptions: {Look: navigation.TabLookSegment, NoSlide: true}}` |
| `switchRow`（bridge） | `choice.ToggleRow(c, title, description, on)` |
| `accentSwatches` | `choice.ColorChoice(c, label, swatches, selected)` |
| `chipRow` | `choice.FilterChips` / `choice.ChipChoice`，纯展示走 `display` 的标签件 |
| `emptyState(c, emptyProps{...})` | `feedback.EmptyState(c, glyph, title, text, action)`，返回 `(root, act)`，`glyph` 是 kebab 图标名 |
| `SkeletonContent(c, loading, o, fn)` | `feedback.LoadingVeil(c, loading, feedback.LoadingVeilOptions{Lines: 4, Avatar: true}, fn)` |
| `appModal` / `infoModal` / `dialogPanel` | `overlay.Modal(c, title, open, overlay.ModalOptions{Width: 380, Confirm: T("OK"), Danger: true, Footer: func(){...}}, body)` |
| `hScroll(c, key)` | `layout.ScrollArea(c, layout.ScrollAreaOptions{Horizontal: true, KeepBars: true}, content)` |
| `choose[T](...)` / `chooseFixed` / `chooseSearch` / `chooseSearchFixed` | 本包 `Choose` 系列，多一个 `key` 参数 |
| `holdDanger(...)` | 本包 `HoldDanger(...)`，`tip` 由可变参数改成必填字符串（不传写 `""`） |
| `appTabs(...) tabsx.Result` | 本包 `Tabs(...) TabsResult`，`tabsx.Item.Icon` 由 `*ui.SVG` 改成 kebab 名 |
| `railItem` / `railItemTip` | 本包 `RailItem` / `RailItemTip`，图标同样走名字 |
| `navItem` / `navExternalItem` / `navChildRow` | 本包 `NavItem` / `NavExternal` / `NavChildRow` |
| `navMarkRow` / `navMarkBox` | 本包 `NavMarkRow` / `NavMarkBox`，`marked` 由调用方从路由算好后传入 |

## 本轮仍走 Onevra

`shells/plain`、`shells/sidebar`、Onevra 的 `theme`、以及 `components/command`
（库里对应 `overlay.CommandPalette`，另议）本层都不接管，迁移时保持原 import。
