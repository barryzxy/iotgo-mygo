package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestAutoRenderIsQuiet 逐包走完示例页时，1.0 的巡检不该在**本库**的装配体里
// 报出两类问题：
//
//   - 读了一次就再也不会跟的信号：主题、校验读数这类起手快照，等于宿主的信号
//     在件里冻住，真窗口里表现为「换了主题洗不掉」「数字停在第一帧」；
//   - 装配体里写信号：订阅它的人跟不上这一笔，真窗口里表现为「采集一来整页重来」。
//
// 第三类「首轮没读到信号的 Watch/Effect」不在这里断言：样例页是按导出件的签名
// 自动造参摆上 stage 的，凡是收 func() T 的字段都喂了常量 getter，于是
// AnimateTo/AnimateColorTo 的常目标、Watch 的常 prop 全成了「首轮读不到信号」。
// 那是造参的产物，不是件的缺陷——同一个件在宿主手里拿到的是真信号。要看这类报告
// 就开真窗口的开发者工具，它的 Issues 页只列真实装配体。
//
// 以 github.com/egoist/mygo@ 开头的路径是本库内嵌的 mygo 自己的件（编辑器、markdown），
// 不归这里判。
func TestAutoRenderIsQuiet(t *testing.T) {
	a := newApp()
	if len(a.items) == 0 {
		t.Fatal("注册表里没有可自动渲染的导出件，生成物大概是空的")
	}
	tt := ui.NewTester(a.view, 1280, 860)
	// 与 TestAutoRenderSurvives 同一套走法：逐包切换，每包留几帧收敛。
	for nav := 1; nav <= len(a.pkgs); nav++ {
		a.nav = nav
		a.bump()
		for settle := 0; settle < 12; settle++ {
			tt.Frame()
		}
	}
	ours := func(at string) bool {
		return strings.HasPrefix(at, "github.com/barryzxy/iotgo-mygo/")
	}
	for _, at := range tt.Untracked() {
		if ours(at) {
			t.Errorf("装配体里读了一次就再也不会跟的信号：%s", at)
		}
	}
	for _, at := range tt.OwnedWrites() {
		if ours(at) {
			t.Errorf("装配体里写了信号：%s", at)
		}
	}
}
