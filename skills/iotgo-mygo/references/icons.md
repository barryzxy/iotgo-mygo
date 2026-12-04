# 图标系统

图标分四个包，按"单色线件 vs 彩色素材"、"编译期即名 vs 按名取"两条轴划开，别混用。

| 包 | 取法 | 内容 | 何时用 |
| --- | --- | --- | --- |
| `icons/lucide` | `lucide.Search()` 直接调 | 自研函数表，解析一次缓存 | 代码里写死、编译期可校验的图标 |
| `icon` | `icon.Must("search")`、`icon.Filled("heart")`、`icon.Names()` | 2159 个 Lucide 原始 kebab SVG，单色可 `fill=currentColor` | 名字来自数据/配置的通用线件 |
| `brand` | `brand.Has/Get/Lookup/Names` | AI 服务商**彩色** logo，`svg/` 默认为空 | 模型选择、第三方登录品牌标识 |
| `flag` | `flag.Get/Lookup/CodeByName/Countries` | 国旗 + `Country{Code,Name,Region}` 元数据，`svg/` 默认为空 | 语言/地区选择、地域标签 |

## 彩色素材的投放契约（brand / flag）

`brand/svg/` 与 `flag/svg/` 默认只有一份 `README.md` 占位，让 `//go:embed` 在空集下也能编译：

- 文件名即键：`brand` 用服务商 id（`openai.svg`），`flag` 用 ISO alpha-2 代码（`CN.svg`）。
- 空集时 `Get` 返回 `nil`、`Has` 返回 `false`；调用方（`button.ProviderButton`、
  `agent.ModelPicker`、`account.Providers`、`geo.RegionSelect`）自动回退到 Lucide 图标或字母块，
  **渲染与未接入时完全一致**。宿主投放真实 SVG 后即生效，无需改代码。
- 本库**不凭记忆内置** logo / 国旗：商标与旗帜画错即误导用户，属第三方素材，由宿主投放权威副本。
- `brand.Known` / `flag.Countries` 是常用事实种子（id/名称/地区），可作下拉默认项与查表；
  宿主可按需扩充 `Countries`。

## 三档决策（沿用 always_on 规则）

核心原则：图标省"可见文字占的宽度"，绝不省"文字本身"。任何 icon 必须带一条译文作为无障碍名
（label / tooltip / 相邻文字），可藏进 tooltip 但不能不存在。

- **A 图标为主、文字进 label/tooltip**：跨语言通用动作、空间紧张容器（工具条 / rail / 密集行 /
  分页条）、纯状态指示。
- **B 图标 + 文字并存**：空态、侧栏项、带前导图标的 Tabs、输入框前导图标（字段仍需 label）。
- **C 只用文字、不配图标**：主行动按钮（Primary CTA）、高危二次确认、领域专有 / 无通用符号的动作。

四条红线：

1. 禁止 icon-only 而无无障碍 label。
2. 图标语义唯一稳定：同一件事同一图标；橡皮擦（清空当前显示）≠ 垃圾桶（删除已存条目）。
3. 高危 / 破坏性动作不能只靠图标 + 颜色（颜色对色盲不友好），须保留文字或 tooltip。
4. 图标不替代翻译量：label 一律走宿主 `T()`。

## 语义 → lucide 基准映射

- 动作：开始 `Play`｜停止 `CircleStop`｜录制停止 `Square`｜暂停 `Pause`｜保存 `Save`｜
  删除已存条目 `Trash`(Danger)｜清空当前显示 `Eraser`(中性)｜新增 `Plus`｜重置 `RotateCcw`｜
  导出 `Download`｜发布上传 `Upload`｜导入 `Import`｜搜索 `Search`｜折叠 `PanelLeftClose`/`PanelLeftOpen`。
- 状态（badge 图标 + tone + 文字）：运行 `Activity`(Success)｜暂停 `Pause`(Warning)｜
  错误/告警 `CircleAlert`(Danger/Warning)。
- 输入前导：主机/IP `Globe`｜串口 `Usb`｜用户名 `User`｜密码 `Lock`｜设备 ID `IdCard`。
- 导航 / 空态：连接空态 `Network`｜趋势 `TrendingUp`｜文件/模板 `FileText`。

各宿主仓按域就近取用；新增图标按钮若引入新英文 key，由宿主仓同步其 `internal/i18n/zh_cn.go`。
