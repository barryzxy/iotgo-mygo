package kit

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IndexFold 在 s 中忽略大小写找 q，返回字节界。
func IndexFold(s, q string) (int, int) {
	n := utf8.RuneCountInString(q)
	for i := range s {
		end := i
		for k := 0; k < n && end < len(s); k++ {
			_, w := utf8.DecodeRuneInString(s[end:])
			end += w
		}
		if strings.EqualFold(s[i:end], q) {
			return i, end
		}
	}
	return -1, -1
}

// Marked 用 accent 把 s 的 lo..hi 加粗。
func Marked(t *ui.Theme, s string, lo, hi int) []ui.Span {
	if lo < 0 || lo == hi {
		return []ui.Span{{Text: s}}
	}
	return []ui.Span{{Text: s[:lo]}, {Text: s[lo:hi], Style: style.Of(style.TextColor(t.Accent), style.FontWeight(700))}, {Text: s[hi:]}}
}
