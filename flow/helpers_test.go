package flow

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// pt 为 Tester 移动/按下/点击用的指针坐标（1.0 将两数合一参数）。
func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func moveXY(tt *ui.Tester, x, y float32) { tt.MoveTo(pt(x, y)) }

func pressXY(tt *ui.Tester, x, y float32) { tt.Press(pt(x, y), 0) }

func releaseXY(tt *ui.Tester, x, y float32) { tt.Release(pt(x, y)) }

func clickXY(tt *ui.Tester, x, y float32) { tt.ClickAt(pt(x, y)) }

// scrolled 返回画布相对画面起点的滚动量；未绘制过的 view 无滚动状态可查。
func scrolled(view *View) (float32, float32) {
	sc := view.scroll()
	return sc.X(), sc.Y()
}

// scrollTheCanvas 像操作员拖滚动条一样滚动画布并过一帧。
func scrollTheCanvas(tt *ui.Tester, view *View, x, y float32) {
	view.scroll().ScrollTo(x, y)
	tt.Advance(time.Second)
	tt.Frame()
}

// quiet 检查 1.0 屏未留下非法 Untracked 读、静态 Effect 或未拥有的 signal 写。
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("effects that never run again: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("writes to signals not owned: %v", got)
	}
}

// baseline 用 Warning 填满 Recent，flow 测试不会播它。
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Warning)
	}
	return sound.Recent()
}

// cues 检查自 baseline 起 flow 播放的音序（旧者在前）。
func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Warning {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}
