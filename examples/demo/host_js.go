//go:build js

package main

import "github.com/egoist/mygo"

// adapt 让 Web 版的示例铺满承载它的页面，而不是撑一个固定窗口。
//
// 桌面版有独立窗口，MinWidth/MinHeight 防用户拖太窄；浏览器里画布就是
// #mygo 容器本身，再设下限会挤掉滚动与响应式布局，故清零。标题加 (Web)
// 便于和桌面窗口区分。
func adapt(o *mygo.WindowOptions) {
	o.Title = "iotgo-mygo 组件示例 (Web)"
	o.MinWidth, o.MinHeight = 0, 0
}
