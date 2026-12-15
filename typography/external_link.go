package typography

import "github.com/egoist/mygo/ui"

// ExternalLink 是一条链接，悬停时箭头往外让一步。
func ExternalLink(label, url string) ui.Element {
	return link(label, url, true)
}
