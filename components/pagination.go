package components

import (
	"strconv"

	"github.com/egoist/mygo/ui"
)

// PaginationWords 允许覆盖分页条上的文字，供 i18n 注入。
type PaginationWords struct {
	Prev string
	Next string
}

// PaginationProps 配置分页条。Current 为 1-based 当前页指针，组件在交互时直接写回。
type PaginationProps struct {
	Total      int
	PageSize   int
	Current    *int
	MaxVisible int
	Words      *PaginationWords
	Disabled   bool
}

// ellipsis 是页码序列里代表省略号的哨兵值。
const ellipsis = -1

// pageList 计算要显示的页码序列（含 ellipsis 占位）。
//
// 规则：始终显示首页、末页与当前页附近若干页，中间省略处用 ellipsis。
// 这是纯函数，单独在 pagination_test.go 里测边界，UI 只负责渲染结果。
func pageList(pages, current, maxVisible int) []int {
	if pages <= 0 {
		return nil
	}
	if maxVisible < 1 {
		maxVisible = 5
	}
	if pages <= maxVisible+2 { // 全放得下就无须省略
		out := make([]int, pages)
		for i := range pages {
			out[i] = i + 1
		}
		return out
	}
	// 当前页窗口在 [lo, hi]，两端各留首页/末页 + 省略号。
	side := (maxVisible - 1) / 2
	lo := current - side
	hi := current + side
	if lo < 2 {
		lo = 2
		hi = lo + maxVisible - 1
	}
	if hi > pages-1 {
		hi = pages - 1
		lo = hi - (maxVisible - 1)
		if lo < 2 {
			lo = 2
		}
	}
	out := []int{1}
	if lo > 2 {
		out = append(out, ellipsis)
	}
	for i := lo; i <= hi; i++ {
		out = append(out, i)
	}
	if hi < pages-1 {
		out = append(out, ellipsis)
	}
	out = append(out, pages)
	return out
}

// Pagination 渲染一条分页控件：上一页 / 页码 / 下一页，点击写回 *Current。
// 调用前应 c.Key("pagination") 给予稳定身份。
func Pagination(c *ui.Context, p PaginationProps) ui.Element {
	if p.Current == nil {
		panic("components.Pagination: Current must not be nil")
	}
	size := orDefaultInt(p.PageSize, 10)
	if size < 1 {
		size = 1
	}
	pages := (p.Total + size - 1) / size
	if pages < 1 {
		pages = 1
	}
	cur := *p.Current
	if cur < 1 {
		cur = 1
	}
	if cur > pages {
		cur = pages
	}
	prevLabel, nextLabel := "‹", "›"
	if p.Words != nil {
		if p.Words.Prev != "" {
			prevLabel = p.Words.Prev
		}
		if p.Words.Next != "" {
			nextLabel = p.Words.Next
		}
	}
	t := c.Theme()
	row := ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Label("Pagination")
	row.Children(func() {
		nav := func(label string, target int, disabled bool) {
			b := ui.ButtonBase(c).Label(label).Tooltip(label).
				MinWidth(28).Height(28).Radius(t.Radius).
				FontSize(t.FontSize).TextColor(t.Text).
				Disabled(disabled || p.Disabled)
			if target >= 1 && target <= pages && !p.Disabled {
				if b.Clicked() {
					*p.Current = target
				}
			}
		}
		nav(prevLabel, cur-1, cur <= 1)
		for _, pg := range pageList(pages, cur, p.MaxVisible) {
			if pg == ellipsis {
				ui.Text(c, "…").TextColor(t.TextMuted)
				continue
			}
			page := pg
			active := page == cur
			btn := ui.ButtonBase(c).Label("Page " + strconv.Itoa(page)).
				MinWidth(28).Height(28).Radius(t.Radius).
				FontSize(t.FontSize).
				Disabled(p.Disabled)
			if active {
				btn.Background(t.Accent).TextColor(t.AccentText)
			} else {
				btn.Background(t.Surface).TextColor(t.Text)
			}
			if btn.Clicked() && !active {
				*p.Current = page
			}
		}
		nav(nextLabel, cur+1, cur >= pages)
	})
	return row
}

// orDefaultInt 在 v<=0 时回退到 fallback，供分页等处的默认值复用。
func orDefaultInt(v, fallback int) int {
	if v <= 0 {
		return fallback
	}
	return v
}
