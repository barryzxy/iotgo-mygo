# Notices

`github.com/barryzxy/iotgo-mygo` 的源码在本仓库 `LICENSE` 下以 GNU AGPL-3.0 授权。
本文件记录本库随附或参考的第三方素材与它们的许可，便于下游合规使用。

## 运行时依赖

本库运行/编译期只依赖下列模块（见 `go.mod`），不封装、不转引任何其它 UI 库：

- `github.com/egoist/mygo` —— MyGo 原生 UI 与 `ui/chart` 基元。

## 内置图标数据（icons/lucide）

`icons/lucide/icons_gen.go` 内联了 Lucide 的 SVG `path` **数据**（非任何 Go 代码），
由本库自己的解析器用原生 `ui.MustParseSVG` 渲染。数据来源与授权：

- **Lucide Icons** — https://lucide.dev
  - 授权：ISC License
  - 版本：`lucide-static` 1.70.0
  - 每个图标仅提取 24×24 视口下的 path 字符串，其余外壳与缓存由本库自研。

ISC License (Lucide)：

```
Copyright for Lucide icons resides with the respective authors.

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

- **lobe-mygo** —— 图标生成文件的“外壳 + `load` + 缓存”形态的参考。仅借鉴其生成
  结构，未复制其 Go 代码；本库的 `load`、解析、缓存均为自研。lobe-mygo 亦为 ISC。

## 设计参考（未引入代码，仅作 API/交互参考）

以下三库在本库开发中只作为**设计与 API 形态参考**，`go.mod` 中不出现它们，编译产物
也不含它们的任何代码。列出以便说明本库若干命名与契约的由来：

- **mygoui**（MIT）—— 语义 token 系统、日期族与图表族的 API 形态，以及“每组件配
  keyboard/a11y/RTL/motion 测试”的工程纪律参考。
- **lobe-mygo**（ISC）—— hotkey / floating / draggable / upload 的选项与状态机契约。
- **Onevra**（见其仓库许可）—— 主题 / 密度 / 图标语义习惯的参考；本库已移除对它的依赖。

上述参考不构成代码衍生；若某功能明显脱胎于某一参考库的公开 API 设计，本库仍以
AGPL-3.0 独立实现。修改这些区域时请保持本文件的归因准确。
