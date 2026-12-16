// Package toolkit 是内置的那份小工具目录：它把 tmaitools 自摆的四十二件计算面板与
// code 现成的五件面板拼成一份 Builtin(Options{})，喂给 tmaitools.Page 就是一页工具箱。
// 页面、目录数据结构、那四十二件面板本身都在 tmaitools——这一包只剩「拼目录」一件事。
//
// 为什么拼合不能放进 tmaitools：分层严格向下，同层不能互相 import。tmaitools 与
// code 都在 tier 5，彼此够不到，能把两边摆进同一份目录的只有 tier 6 的这一包。
// 只要页面、不要内置目录的宿主直接 import tmaitools 自己拼 Group 就行。
//
//	groups := toolkit.Builtin(toolkit.Options{T: i18n.T})
//	page := tmaitools.Page(&a.section, &a.tool, groups, tmaitools.PageOptions{})
//
// 目录里每一句给人看的话都过一遍 Options.T，所以宿主递进自己的 T() 就不必再逐字段补
// 翻译；换语言是重建那一页（与 tmaitools.PageWords 同一条口径），库不记「此刻说什么话」。
//
// 内置那几件共用的草稿值住在本包的 draft、nums、parts、signals、heat、copper 与 proto 里，整应用一份：换页重装不会把
// 人算到一半的东西清掉，代价是同仓开两页工具箱会读到同一串字。要各窗独立或落盘，
// 就别用 Builtin，在自己的 Group 里把 Build 绑宿主自己的变量。
package toolkit
