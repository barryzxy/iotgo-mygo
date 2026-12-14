package input

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// triggerInput 把选中的一项插到它的触发符后面。
func triggerInput(label string, value *string, items []string, trigger byte, component string) ui.Element {
	c := ui.Current()
	if value == nil || len(items) == 0 {
		panic("input: " + component + " needs a value and items")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	dismissed := ui.NewSignal[string]("")
	// mentionToken 是光标底下的那个触发符词元；插入符没在写词元
	// 时为空串。
	mentionToken := func(text string) (token string, start int) {
		start = strings.LastIndexByte(text, trigger)
		if start < 0 || strings.ContainsAny(text[start+1:], " \n") {
			return "", 0
		}
		return text[start:], start
	}
	mentionMatches := func(text string) []string {
		token, _ := mentionToken(text)
		if token == "" {
			return nil
		}
		query := strings.ToLower(token[1:])
		var matches []string
		for _, item := range items {
			if query == "" || strings.Contains(strings.ToLower(item), query) {
				matches = append(matches, item)
			}
		}
		return matches
	}
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value)
		in.Label(label)
		in.Placeholder(label)
		in.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		wireChanged(root, in, nil)
		// 有没有正在写的提及是字段动起来才会变的状态，所以弹层是盯着它的文字
		// 打开的，而不是从视图体里开的——视图体只跑一趟。
		ui.Watch(func() string { token, _ := mentionToken(sig_value.Get()); return token }, func(token, before string) {
			if token == "" {
				open.Set(false)
				dismissed.Set("")
				return
			}
			if token != before {
				dismissed.Set("")
			}
			if len(mentionMatches(sig_value.Get())) > 0 && dismissed.Peek() != token {
				open.Set(true)
			}
		})
		// 没选任何东西就把弹层挥掉，不得为同一个词元再把它开回来。
		ui.Watch(open.Get, func(on, was bool) {
			if !on && was {
				token, _ := mentionToken(sig_value.Get())
				dismissed.Set(token)
			}
		})
		ui.Popover(in.Element, open, func(panel ui.Element) {
			ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
				ui.For(func() []string { return mentionMatches(sig_value.Get()) }, func(item string) string { return item }, func(item string) {
					row := ui.Button(item)
					row.Style(s.Width(s.Fill), s.Justify(s.Start))
					kit.Click(row, sound.Select, func() {
						text := sig_value.Get()
						_, start := mentionToken(text)
						sig_value.Set(text[:start] + string(trigger) + item + " ")
						open.Set(false)
						root.SetChanged()
						kit.Log(component, "selected", "item", item)
					})
				})
			})
		})
	})
}

// MentionInput 敲 @ 唤出人名建议，并把选中的一项作为提及插进去。
func MentionInput(label string, value *string, people []string) ui.Element {
	return triggerInput(label, value, people, '@', "MentionInput")
}
