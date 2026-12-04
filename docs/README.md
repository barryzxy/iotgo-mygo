# 文档工程

本目录的内容由工具从源码生成，**请勿手改**；改了源码后重新运行下面的命令。

## API 文档（`docs/api/`）

`tools/demogen` 扫描全库导出件，每包渲染一个 markdown，并生成索引 `docs/api/README.md`：

```sh
go run ./tools/demogen -api docs/api
```

之所以复用 `demogen` 而不是另起扫描器：库里上千导出件，两处解析早晚和源码脱节——
一个 scanner 同时喂 demo 的 catalog/registry 和这份对外文档，永远同步。

## 组件样张（`docs/shots/`）

`tools/genshots` 用 MyGo 的离屏软渲染（`ui.NewTester → Advance → Image`）把代表性
组件画成 PNG，浅色与深色各一张，CI 无显示也能出图：

```sh
go run ./tools/genshots -out docs/shots
```

要加新样张，改 `tools/genshots/main.go` 里的 `shots()` 列表；`tools/genshots` 的测试会
断言每张样张确实画出了内容（非空白）且深浅两版不同，漏调组件或主题没生效都会失败。
