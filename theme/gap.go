// gap.go 收拢「块与块之间」的那一档缝。Inset 六档管的是容器**内部**的留白，
// control.go 管的是**一张控件脸**的内衬与最小高度，两者都不回答「竖着排两块该隔
// 多远」。而 MyGo 的列默认 Gap 是 0，于是标题、页签条、工具条、表格会贴成一整块，
// 只能每处手写一个 12——手写就会漏写，漏写的那一处就是「页签和下面的筛选框之间
// 没有间距」。这里把这一档收成一个源，容器件取它作默认值，调用方不写也有。
package theme

import (
	"github.com/egoist/mygo/ui"
)

// blockGapUnits 是块间距的 Space 倍数。取 3（默认密度下 12 DIP）是为了把家族仓
// 里已经在用的那个数收成口径，而不是另立一档：页面顶栏的 pageGap、各工具条手写的
// 上下衬都是 12，观感已经定了，缺的只是让它别处也别漏。
const blockGapUnits = 3

// BlockGap 返回页面块与块竖排时应当留的间距（DIP，已按密度缩放）。
//
// 标题、页签条、工具条、表格堆在一列里时把它交给 Gap，默认就是分开的；
// layout.BlockStack 已经在用它。两个按钮那种控件级的紧排用 ControlGap，
// 别拿块间距去排它们——块间距是给「一屏里的几段」用的，比控件缝松。
func BlockGap(c *ui.Context) float32 {
	return Space(c, blockGapUnits)
}
