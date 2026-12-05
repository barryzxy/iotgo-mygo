# Notices

`github.com/barryzxy/iotgo-mygo` 当前**未附带仓库级许可证文件**（自研部分的授权条款
另行确定）。但无论下游如何使用，本文件记录的第三方素材与内置源码仍需遵守它们
各自的许可——下列 MIT/ISC 文本都要求随副本一并保留署名。本文件记录本库随附
或参考的第三方素材与它们的许可，便于下游合规使用。

## 运行时依赖

本库编译期只依赖下列模块（见 `go.mod`），不转引任何其它 UI 框架：

- `github.com/egoist/mygo` v0.11.1（MIT）—— MyGo 原生 UI 与 `ui/chart` 基元。
- `rsc.io/qr` v0.2.0（Go BSD-3-Clause）—— 仅 `components` 的 qrcode 使用。
- `github.com/Broderick-Westrope/pele-go` v0.2.0（MIT）—— Mermaid 的 Go 移植
  （上游为 kepano 的 Pele），仅 `diagram` 导入它；不碰 `diagram` 的程序不链接，
  体积约增 6 MB。

## 内置组件包（源自 CrychicUI，MIT）

除 `theme`、`components`、`icons` 三处为本库自研外，其余 **42 个顶层组件包**是从
[CrychicUI](https://github.com/ELY-Open-Source/CrychicUI)（模块路径
`github.com/ELY-Open-Source/CrychicUI`）的源码整体内置进来的，按本库的分包约定
拆开摆放，并在其上换了本库自己的 token 层（`theme`）：

```
account agent button chart chat choice code color content dashboard data
datetime desktop devtools diagram display feedback files finance form fx
game geo health home icon input kit layout learn mail marketing media
motion navigation overlay project schedule shop social sound typography
```

- 与本表同义的重复自研件已删除，以 CrychicUI 的实现为准；`components`
  只保留本库独有的 qrcode、hotkey、hotkey_input。
- `theme` 是本库自写的 token 引擎，不是 CrychicUI 的那份；组件读主题一律经
  `c.Theme()` 与 `theme.Palette/Style/Metrics`。
- `icon/svg` 随 `icon` 包一起搬入，其素材归因见下一节。

CrychicUI 的授权（MIT License）：

```text
MIT License

Copyright (c) 2026 CrychicUI contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## 内置图标数据（两套 Lucide 副本）

本库带两份同源的 Lucide 图标，形态不同，版本也不同，分别记录以免混为一谈：

### icons/lucide（自研生成，1.70.0）

`icons/lucide/icons_gen.go` 内联了 Lucide 的 SVG `path` **数据**（非任何 Go 代码），
由本库自己的解析器用原生 `ui.MustParseSVG` 渲染，每个图标一个类型安全的 Go 函数
（`func Activity() *ui.SVG`）：

- **Lucide Icons** — https://lucide.dev，ISC License，`lucide-static` **1.70.0**；
  每个图标仅提取 24×24 视口下的 path 字符串，其余外壳、解析与缓存由本库自研。

ISC License (Lucide)：

```text
ISC License

Copyright (c) 2026 Lucide Icons and Contributors

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```

### icon/svg（随 CrychicUI 内置，1.58.0）

`icon/svg` 是 2159 个原始 `.svg` 文件，由 `icon` 包 `//go:embed` 后按 kebab 名字
解析（`icon.Must`/`icon.Filled`/`icon.Names`）。它们随 CrychicUI 的组件一起搬入，
上游取自 npm `lucide-static` **1.58.0**，除删掉文件头的许可注释行外未作修改：

- **Lucide Icons** — https://lucide.dev，ISC License，版本 1.58.0；许可文本同上。
- 其中若干图标派生自 **Feather** 项目，那部分另受 MIT License 约束
  （Copyright (c) 2013-present Cole Bemis）。派生图标的完整名单见 CrychicUI 的
  `THIRD_PARTY_NOTICES.md`；MIT 许可文本与上文 CrychicUI 段一致。

两套副本是同一批图标的不同承载形态，本库不合并它们：`icons/lucide` 给类型安全的
函数调用，`icon/svg` 给 `icon` 包里按名取图的组件（按钮、标签、侧栏导航等）使用。
新增图标需求时优先用 `icons/lucide`，别再往 `icon/svg` 里加文件。

## 迁移源码（源自 mygox-ui，MIT）

本库的若干节点画布、动效与交互块能力是从 [mygox-ui](https://github.com/margbug01/mygox-ui)
（模块路径 `github.com/margbug01/mygox-ui`，依赖 mygo v0.10.0）迁移而来的。迁移按本库
约定逐件处理：撞名件先与现有实现对比、功能相同则合并两者优点为单一权威实现，缺失件
才新迁入对应 tier 包；**不引入 mygox-ui 为 go.mod 依赖**，`go.mod` 与编译产物中都不出现
该模块，搬入的是经改写、换用本库 `theme` token 与生命周期约定的源码。

涉及的上游子集：`flow`（React Flow 画布件）、`motion`（motion-primitives 件）、
`coss`（基元与 particles 组合件）、`bencho`（交互块）。

mygox-ui 的授权（MIT License）：

```text
MIT License

Copyright (c) 2026 margbug01

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## 测试数据（diagram/testdata/corpus.json）

`diagram` 的语料是 Mermaid 语法文档里的示例集合（Pele 1.13.0 的 `tests/corpus`
合并成一份），仅作测试数据。来源 https://github.com/mermaid-js/mermaid 与
https://github.com/obsidianmd/pele ，均为 MIT License（Knut Sveidqvist 2014-2022、
kepano 2026），许可文本同上，需一并随副本分发。

## 设计参考（未引入代码，仅作 API/交互参考）

以下三库在本库开发中只作为**设计与 API 形态参考**，`go.mod` 中不出现它们，编译产物
也不含它们的任何代码。列出以便说明本库若干命名与契约的由来：

- **mygoui**（MIT）—— 语义 token 系统、日期族与图表族的 API 形态，以及“每组件配
  keyboard/a11y/RTL/motion 测试”的工程纪律参考。
- **lobe-mygo**（ISC）—— hotkey / floating / draggable / upload 的选项与状态机契约。
- **Onevra**（见其仓库许可）—— 主题 / 密度 / 图标语义习惯的参考；本库已移除对它的依赖。

上述三库不构成代码衍生。**CrychicUI 不在此列**——它的组件包是按其 MIT 许可整体
内置的源码，见上文「内置组件包」。修改这些区域时请保持本文件的归因准确。
