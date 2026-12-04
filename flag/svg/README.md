# flag/svg

放置国家/地区旗帜（SVG 原样解析，保留自带配色，不做 currentColor 替换）。

文件名即 ISO 3166-1 alpha-2 代码，需与 `Countries` 里的 Code 对齐，例如：

- `CN.svg`
- `US.svg`
- `JP.svg`

本目录默认不含任何旗帜：`Has`/`Get` 对缺失项分别返回 `false`/`nil`，调用方可回退
到 `Lookup` 取到的国名文字。宿主投放真实旗帜后即生效，无需改代码。`Countries`
只是常用种子表（含 Code/Name/Region 事实数据），宿主可按需扩充。
