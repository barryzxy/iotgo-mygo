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

## 组件源码（MIT）

下列 MIT 文本随组件源码一并保留：

```text
MIT License

Copyright (c) 2026 iotgo-mygo contributors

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

## 内置图标数据（Lucide）

本库只带一份 Lucide：`icon/svg`。原先的 `icons/lucide` 函数表已撤，避免两套入口并存。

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

### icon/svg（Lucide 1.88.0）

`icon/svg` 由 `icon` 包 `//go:embed` 后按 kebab 名字解析（`icon.Must`/`icon.Filled`/`icon.Names`）。
上游是 [Lucide 1.88.0](https://github.com/lucide-icons/lucide/releases/tag/1.88.0) 发布包
`lucide-icons-1.88.0.zip` 里的 svg，未改路径数据。其中 2181 个是当前正式名，另外 325 个是同包
json 里的旧名别名，文件内容与正式图标相同，所以 `trash-2` 这类旧名字仍能取到。

- **Lucide Icons** — https://lucide.dev，ISC License，版本 1.88.0；许可文本同上。
- 其中若干图标派生自 **Feather**（Copyright (c) 2013-present Cole Bemis），
  另受 MIT License 约束，许可文本与上面的 MIT 段一致。

新增图标放进 `icon/svg`，文件名即 kebab 名，用 `icon.Must` 取。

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

上述三库不构成代码衍生。修改这些区域时请保持本文件的归因准确。
