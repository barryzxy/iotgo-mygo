package input

import (
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlugFieldOptions 调整 SlugField。
type SlugFieldOptions struct {
	// Label 是调用方给的文案。
	Label string
}

// slugState 是 SlugField 派生 slug 所凭的那两样东西。
type slugState struct {
	title  string
	locked bool
}

// SlugField 从标题派生 slug，直到上锁为止。
//
// 标题是透过一个函数读的，1.0 的视图就是这样跟上应用改名的；
// slug 与锁都归应用自己，由字段镜像。
//
// Usage:
//
//	title := ui.NewSignal("My First Post")
//	input.SlugField(title.Get, &slug, &locked, input.SlugFieldOptions{})
func SlugField(title func() string, slug *string, locked *bool, o SlugFieldOptions) ui.Element {
	c := ui.Current()
	if title == nil {
		panic("input: SlugField needs a title")
	}
	if slug == nil || locked == nil {
		panic("input: SlugField needs slug and lock state")
	}
	if o.Label == "" {
		o.Label = "Slug"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	sig_locked := ptrBool(locked)
	sig_slug := ptrString(slug)
	// slug 跟着标题走直到字段上锁，这是盯着信号做的，而不是在视图
	// 做成时一次定夺：1.0 的视图只跑一趟。
	ui.Watch(func() slugState {
		return slugState{title: title(), locked: sig_locked.Get()}
	}, func(now, was slugState) {
		if now.locked || now.title == was.title {
			return
		}
		if text := slugify(now.title); text != sig_slug.Peek() {
			sig_slug.Set(text)
		}
	})
	return root.Children(func() {
		ui.Text(o.Label).Style(style.FontWeight(500))
		row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		row.Children(func() {
			in := ui.TextInputBase(sig_slug).Placeholder(o.Label).Style(style.Grow(1), style.Padding(t.Space(2), t.Space(3)))
			wireChanged(root, in, func() {
				sig_slug.Set(slugify(sig_slug.Get()))
				sig_locked.Set(true)
			})
			lock := ui.ButtonBase().Label("Lock "+o.Label).Style(style.Padding(t.Space(2)), style.TextColor(style.Palette.TextMuted))
			kit.Press(lock).Children(func() {
				// 图标按锁的状态给成一个函数，这正是 Icon 会跟的：
				// 只选一次的话，它就会永远开着。
				ui.Icon(func() *ui.SVG {
					if sig_locked.Get() {
						return icon.Must("lock")
					}
					return icon.Must("lock-open")
				}).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
			kit.Click(lock, sound.Toggle, func() {
				sig_locked.Set(!sig_locked.Peek())
				root.SetChanged()
				kit.Log("SlugField", "locked", "locked", sig_locked.Peek())
			})
		})
	})
}

// slugify 写出小写的词，用连字符接起来。
func slugify(s string) string {
	var out strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			out.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(out.String(), "-")
}
