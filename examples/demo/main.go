// Command demo 是 examples/demo 的入口：go run ./examples/demo 打开本库的组件浏览器。
//
// 为什么自动渲染而不是手写示例：registry_gen.go 由 tools/demogen 从源码扫出来，
// 一千五百多个导出件写不完也维护不住。示例页拿反射造参数、逐卡调用，炸掉的卡片
// 就地记下原因；目录页则直接读 catalog.txt，把连参数都造不出来的件也列出来。
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	stats := flag.Bool("stats", false, "打印注册表与目录的条目数后退出")
	logs := flag.Bool("logs", false, "把组件的 debug 事件同时写到终端")
	flag.Parse()

	app := newApp()
	app.mirror = *logs
	if *stats {
		// 无窗口跑一遍，便于脚本确认生成物没有落后于源码。
		fmt.Printf("注册表 %d 条，目录 %d 行，可自动渲染 %d 条，包 %d 个\n",
			len(comps), len(entries), len(app.items), len(app.pkgs))
		return
	}
	mygo.App.WhenReady(func() {
		o := mygo.WindowOptions{
			Title:     "iotgo-mygo 组件示例",
			Width:     1320,
			Height:    860,
			MinWidth:  880,
			MinHeight: 560,
			Content:   ui.View(app.view),
		}
		adapt(&o)
		mygo.NewWindow(o)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
