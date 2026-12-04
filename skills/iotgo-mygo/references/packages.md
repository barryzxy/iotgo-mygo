# 分包与分层

本库各组件包按 tier 组织，由 `internal/archtest` 在 CI 校验三条硬规则（包数随演进变化，以
`internal/archtest/rules_test.go` 的 `tiers` 为权威来源）：

1. **只允许向下 import**：被依赖包的 tier 必须 `<` 依赖方（`to < from`）。
2. **每个含 `.go` 的目录都必须在 tier 表登记**，否则报 "package not in a tier"。
3. **类目包（tier 2–5）的组件签名**：一个文件最多一个导出的无接收者函数；首参名必须是
   `c *ui.Context`；若带 Options，类型名为 `<件名>Options` 且处于末位（或倒数第二 + 单个尾
   `func()`）；返回 `ui.Element`；恰好一个导出函数时文件名 = 蛇形件名（`ProviderButton` →
   `provider_button.go`）。导出的 type/方法/常量不计入这条约束。

## tier 一览

| tier | 角色 | 包 |
| --- | --- | --- |
| 0 | 资产 / 音效 / 主题 token，仅依赖 MyGo | `theme`、`icons`、`icons/lucide`、`icon`、`brand`、`flag`、`sound` |
| 1 | 纯逻辑，可放任意导出符号（非类目，免签名规则） | `kit`、`series`、`ansi`、`flow` |
| 2 | 版式与基础件 | `layout`、`typography`、`button`、`display`、`components` |
| 3 | 输入与反馈 | `input`、`choice`、`feedback`、`motion`、`fx` |
| 4 | 结构容器 | `form`、`datetime`、`color`、`navigation`、`overlay`、`data`、`chart`、`media`、`diagram` |
| 5 | 领域件 | `account`、`agent`、`chat`、`code`、`content`、`dashboard`、`desktop`、`devtools`、`files`、`finance`、`game`、`geo`、`health`、`home`、`learn`、`mail`、`marketing`、`project`、`schedule`、`shop`、`social` |
| 6 | 示例与工具（不发布为组件） | `examples`、`examples/demo`、`gallery`、`tools`、`tools/demogen` |
| 7 | 命令入口 | `cmd/gallery` |

## 依赖例外

编译期只依赖 `github.com/egoist/mygo`，两处按包隔离的第三方：

- `components/qrcode` → `rsc.io/qr`
- `diagram` → `pele-go`（Mermaid 渲染）

新增这两个包之外的依赖前，先确认无法用 MyGo 原生能力替代。

## 落位原则（放哪一层）

- 纯算术 / 解析 / 状态机（如指标计算、ANSI 解析、相机与贝塞尔、撤销栈）放 **tier-1 纯函数包**
  并在该包单测；UI 层只做绘制与事件，不掺业务算术。
- 新组件归入语义最贴近的类目包，遵守上面的签名规则。
- 新增顶层包必须在 `internal/archtest/rules_test.go` 的 `tiers` 里登记，否则 archtest 失败。
- 彩色素材（品牌 logo、国旗）另起 tier-0 资产包，**不要混进 `icon` 的单色线件池**
  （`icon/icon_test.go` 硬断言数量为 2159）。
