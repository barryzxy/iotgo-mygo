# flag/svg

国家/地区旗帜，彩色 SVG（保留自带配色，不做 currentColor 替换）。文件名即 ISO 3166-1
alpha-2 代码，用小写，与 `Countries` 的 Code 一一对应（查表已做大小写折叠）：

- `cn.svg` `us.svg` `jp.svg` `de.svg` `gb.svg` `fr.svg` `it.svg` `es.svg`
- `ru.svg` `br.svg` `in.svg` `au.svg` `ca.svg` `kr.svg` `sg.svg` `ae.svg`

来源与许可：旗帜取自 flag-icons（MIT，图案多为公有领域）。当前已随包内嵌上述 16 面常用
旗帜；`Countries` 只是常用种子表（含 Code/Name/Region 事实数据），按需扩充并投放同名
SVG 即生效。缺失项 `Has`/`Get` 返回 `false`/`nil`，调用方（`geo.RegionSelect`）回退到
Globe 图标或国名文字。
