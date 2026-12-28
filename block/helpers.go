package block

import (
	"slices"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// def 填默认文案：Options 里的空串是「宿主没说话」，不是「要说空话」。
// 界面文字默认英文（与本库其余包同一条口径），宿主递 T() 就换过来。
func def(to *string, by string) {
	if *to == "" {
		*to = by
	}
}

// unit 把一个布尔换成 0/1：颜色与位移的算式里少写一处 if。
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// host 把宿主指针镜像成信号。块自己不存状态（见 doc.go 那条红线），
// 要现问就经这里，两边因此始终是同一个数。
func host[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("block: nil state")
	}
	return kit.MirrorPtr(p)
}

// spent 把一个时长写成 45s 或 1m 12s。与 code 里那一份同形：
// 那处是包内私有，抄一份比为一句话开导出面干净。
func spent(d time.Duration) string {
	switch {
	case d < 10*time.Second:
		return strconv.FormatFloat(d.Seconds(), 'f', 1, 64) + "s"
	case d < time.Minute:
		return strconv.Itoa(int(d.Seconds())) + "s"
	}
	return strconv.Itoa(int(d.Minutes())) + "m " + strconv.Itoa(int(d.Seconds())%60) + "s"
}

// list 把宿主的 *[]T 镜像成信号，与 host 同一条规矩：两头始终是一个数。
//
// 切片不满足 comparable，所以 kit.MirrorPtr 进不去；input 包里那份同形的
// ptrList 是包内私有，跨包撑开它不如在这里抄一份（库内每个包各存一份
// 小助手本就是现有口径）。
func list[T comparable](p *[]T) *ui.Signal[[]T] {
	if p == nil {
		panic("block: nil list")
	}
	sig := ui.NewSignalFunc(slices.Clone(*p), slices.Equal[[]T])
	last, alive := slices.Clone(*p), true
	ui.OnCleanup(func() { alive = false })
	ui.WatchFunc(sig.Get, func(v, _ []T) { last, *p = slices.Clone(v), slices.Clone(v) }, slices.Equal[[]T])
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := slices.Clone(*p); !slices.Equal(v, last) {
			last = v
			sig.Set(v)
		}
	})
	return sig
}
