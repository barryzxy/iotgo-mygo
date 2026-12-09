package typography

import "github.com/egoist/mygo/ui"

// ExternalLink 是a link with an arrow nudging on hover。
func ExternalLink(label, url string) ui.Element {
	return link(label, url, true)
}
