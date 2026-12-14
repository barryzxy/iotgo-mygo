package main

import (
	"os"
	"path/filepath"
	"runtime"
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
// 报来的路径是编译期的**绝对源文件路径**（Z:/…/iotgo-mygo/overlay/x.go:47），不是模块路径，
// 所以判归属只能拿本模块目录作前缀：早先写的是 "github.com/barryzxy/iotgo-mygo/"，
// 永远比不中，下面两条断言因此始终空转。MyGo 自己的件（编辑器、markdown）落在
// pkg/mod 下，不在本模块目录里，因此天然被排除。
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
		return strings.HasPrefix(strings.ToLower(filepath.ToSlash(at)), strings.ToLower(moduleRoot(t)))
	}
	// 自检：拿本文件自己的 runtime.Caller 路径当尺子，量一下前缀判不判得中。
	// 这一发不是凑数：先前就是拿模块路径当绝对路径的前缀，两边永不相交，
	// 下面两条断言空转了很久也没人发现。
	if _, here, _, _ := runtime.Caller(0); !ours(filepath.ToSlash(here)) {
		t.Fatalf("模块根 %q 判不出本文件 %q 的归属，ours 又在空转", moduleRoot(t), here)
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

// moduleRoot 从工作目录（测试跑在 examples/demo）往上找到放 go.mod 的那一层，
// 返回带斜杠结尾的绝对路径，供 ours 比前缀用。
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("取工作目录：%v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.ToSlash(dir) + "/"
		}
		up := filepath.Dir(dir)
		if up == dir {
			t.Fatal("往上找不到 go.mod，判不了巡检报告的归属")
		}
		dir = up
	}
}
