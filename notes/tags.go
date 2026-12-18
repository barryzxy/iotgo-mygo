package notes

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

// 主机与主机组的挂接不另开一张关联表，而是把身份编进标签里（取证见 竞品.md §11.1
// 第 4 条）。结构串与普通标签共用一个列，全靠 `{@` 这个保留前缀分流：所以普通
// 标签绝不允许以它开头，否则人自己打出来的三个字就是一台假机器。

const (
	hostTagHead      = "{@Host:"
	groupTagHead     = "{@HostGroup:"
	appTagHead       = "{@App:"
	tagTail          = "@}"
	structuralPrefix = "{@"
)

// HostRef 是一个 host 标签带的四格：ID 是身份，其余三格是缓存下来给人看与搜的。
//
// 为什么要缓存而不是每次回查配置档：配置档改名或换了地址之后，标签里那一份旧值是
// 「这篇笔记当时说的是哪台机器」的证据，追平（ReconcileTags）负责把缓存刷新，而不
// 是让 UI 拿着 ID 满世界找——那会把一段编码的显示规则散到各处去。
type HostRef struct {
	ID      string
	Address string
	User    string
	Label   string
}

// DisplayName 是这台机器该显示成什么：配置档名，没有就地址，再没有就那个 ID。
// 顺序与 motty 的 noteHostLabel 一致，因为操作员认的就是这个名字。
func (h HostRef) DisplayName() string {
	if h.Label != "" {
		return h.Label
	}
	if h.Address != "" {
		return h.Address
	}
	return h.ID
}

// Known 说这一台认不认得出来：ID 与地址都空，就是人从菜单或托盘进来的，没有哪一台
// 可认。范围筛选与那一挡该不该露面都走这一句，别让这条判断在 UI 里各写一遍。
func (h HostRef) Known() bool { return h.ID != "" || h.Address != "" }

// HostKeep 是一篇说的是不是这台机器：它挂的 host 标签里任一条与同一台就算。
//
// ID 在时只认 ID——配置档改了名、换了地址，那一台还是那一台，拿地址比会把旧笔记筛掉。
// ID 空（宿主持有的是一台只认得地址的机器，台账里没登记过它）才退回 Address+User 一起比：
// 同一地址不同用户是两台机器，只比地址会把别人的那几篇端过来。标签那一路的 ID 不会是空
// （ParseHostTag 认不出没有身份的串），所以要比的总是「有身份的标签」对「可能没有身份的问句」。
//
// 认不出机器时给 nil，而不是「一篇都不留」的那一个函数：调用方把 nil 当作「这一挡不筛」，
// 与 TreeOptions.Keep 的零值同义。选「全部笔记」那一挡本就不该拿标签筛人，把判词接在非
// 已的 HostRef 上，没挂机的笔记会在选「全部」时也一起消失。
func HostKeep(h HostRef) func(Note) bool {
	if !h.Known() {
		return nil
	}
	return func(n Note) bool {
		for _, tag := range n.Tags {
			got, ok := ParseHostTag(tag)
			if !ok {
				continue
			}
			if h.ID != "" {
				if got.ID == h.ID {
					return true
				}
				continue
			}
			if got.Address == h.Address && got.User == h.User {
				return true
			}
		}
		return false
	}
}

// unreserved 是 RFC 3986 里不用转义的那一批。为什么不用 url.PathEscape 凑：它留下
// 的字符集与这里不同（`/`、`:`、`@` 都原样放行），而那些字符正是这套编码的分隔符。
func unreserved(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' ||
		strings.IndexByte("-._~", ch) >= 0
}

func encodeField(value string) string {
	var b strings.Builder
	for _, ch := range []byte(value) {
		if unreserved(ch) {
			b.WriteByte(ch)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", ch)
	}
	return b.String()
}

// decodeField 读一个字段。任何不是未保留字符也不是 %XX 的字节都算这一条标签不是
// 我们写出来的（可能是别人手打的、可能是旧版留下的），一律整条认不出而不是将错就错：
// 认出一台错机器比认不出更糟。
func decodeField(raw string) (string, bool) {
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if ch == '%' {
			if i+2 >= len(raw) {
				return "", false
			}
			i += 2
			continue
		}
		if !unreserved(ch) {
			return "", false
		}
	}
	decoded, err := url.PathUnescape(raw)
	if err != nil || !utf8.ValidString(decoded) {
		return "", false
	}
	return decoded, true
}

// EncodeHostTag 把一台机器编成标签。段数与顺序都定死（ID、Address、User、Label），
// 解析严格按这个走，所以以后要加字段只能往末尾加、并给旧串留出读不出的宽容。
func EncodeHostTag(h HostRef) string {
	return hostTagHead + encodeField(h.ID) +
		"@Address:" + encodeField(h.Address) +
		"@User:" + encodeField(h.User) +
		"@Label:" + encodeField(h.Label) + tagTail
}

// ParseHostTag 读回一台机器。ID 为空的串认不出：那已经不是一台机器，是一段垃圾。
func ParseHostTag(tag string) (HostRef, bool) {
	var h HostRef
	if !strings.HasPrefix(tag, hostTagHead) || !strings.HasSuffix(tag, tagTail) {
		return h, false
	}
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(tag, hostTagHead), tagTail), "@")
	if len(parts) != 4 {
		return h, false
	}
	prefixes := []string{"", "Address:", "User:", "Label:"}
	values := []*string{&h.ID, &h.Address, &h.User, &h.Label}
	for i, part := range parts {
		if !strings.HasPrefix(part, prefixes[i]) {
			return HostRef{}, false
		}
		decoded, ok := decodeField(strings.TrimPrefix(part, prefixes[i]))
		if !ok {
			return HostRef{}, false
		}
		*values[i] = decoded
	}
	return h, h.ID != ""
}

// EncodeGroupTag 把一条斜杠路径编成主机组标签。复用 host 那一套字段编码，因为两边
// 要认的字符集一模一样；自己另写一遍只会让两边有一天飘开。
func EncodeGroupTag(path string) string {
	return groupTagHead + encodeField(path) + tagTail
}

// ParseGroupTag 读回一条主机组路径。空路径认不出：根不是一个可以挂接的分组。
func ParseGroupTag(tag string) (string, bool) {
	if !strings.HasPrefix(tag, groupTagHead) || !strings.HasSuffix(tag, tagTail) {
		return "", false
	}
	path, ok := decodeField(strings.TrimSuffix(strings.TrimPrefix(tag, groupTagHead), tagTail))
	if !ok || path == "" {
		return "", false
	}
	return path, true
}

// EncodeAppTag 把「这篇是哪个 app 写的」编成标签。共享库对各 app 平铺可见，而
// 「哪来的」必须随笔记一起走——它存在标签里而不是索引的一个列，是为了这篇笔记被拷到
// 另一本库里（导出、手动丢进 notes/）时这句来路不会洩掉。
//
// 名字走 host 那套字段编码：app 名可能带空格或中文，而标签里的分隔符（@ 与 @}）不能被
// 内容里的字假扮。一篇只留一个（NormalizeTags），所以「在 modbus 里新建、到 modsim 里
// 编辑」那句不会把来源改写。
func EncodeAppTag(name string) string {
	return appTagHead + encodeField(name) + tagTail
}

// ParseAppTag 读回一个来源 app 的名字。空名字认不出：那不是来源，是一段垃圾。
func ParseAppTag(tag string) (string, bool) {
	if !strings.HasPrefix(tag, appTagHead) || !strings.HasSuffix(tag, tagTail) {
		return "", false
	}
	name, ok := decodeField(strings.TrimSuffix(strings.TrimPrefix(tag, appTagHead), tagTail))
	if !ok || name == "" {
		return "", false
	}
	return name, true
}

// AppTagOf 取一篇的来源。没有来源是常态（人从文件管理器里丢进来的那一篇没有 app
// 可认），所以它返回空串而不报错。
func AppTagOf(tags []string) string {
	for _, tag := range tags {
		if name, ok := ParseAppTag(tag); ok {
			return name
		}
	}
	return ""
}

// HasAppTag 报告一组标签里是不是已经有一个来源。新建那一路要据此不覆盖已经写上的
// 来源（迁移进来的篇带着旧库的来路，那一句比当前 app 更准）。
func HasAppTag(tags []string) bool { return AppTagOf(tags) != "" }

// replaceAppTag 换掉那一句来源。不能只追加：一篇只留一个来源，而 NormalizeTags 是
// 先到先得（SetAppSource 就靠这一条不改写别人的来路），追加的那一句会被丢掉——改分区
// 那样的「用户明确说了换」就永远换不动。原位换掉是为了其余标签不因一次拖放重排顺序。
func replaceAppTag(tags []string, name string) []string {
	out := make([]string, 0, len(tags)+1)
	done := false
	for _, tag := range tags {
		if _, isApp := ParseAppTag(tag); isApp {
			if !done {
				out = append(out, EncodeAppTag(name))
				done = true
			}
			continue // 老库里脏出来的第二句来源一并丢掉
		}
		out = append(out, tag)
	}
	if !done {
		out = append(out, EncodeAppTag(name))
	}
	return NormalizeTags(out)
}

// AppSources 列出库里出现过的来源，按名字排序（筛选条上那一串不能每次重画换一个顺序）。
func AppSources(l Library) []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range l.Notes {
		if name := AppTagOf(n.Tags); name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// IsStructuralTag 认一条是不是我们编出来的挂接串。只认前缀不算：`{@` 开头的普通
// 文本在输入框里是可能被敲出来的，得按段数解一遍才算数。
func IsStructuralTag(tag string) bool {
	if _, ok := ParseHostTag(tag); ok {
		return true
	}
	if _, ok := ParseAppTag(tag); ok {
		return true
	}
	_, ok := ParseGroupTag(tag)
	return ok
}

// ErrBadTag 是一条普通标签不合法。UI 拿它说一句「这种名字当不了标签」。
var ErrBadTag = errors.New("notes: invalid tag")

// ValidPlainTag 检查一条普通标签：非空、不含逗号（逗号是那一栏的分隔符）、不以
// `{@` 开头（那是结构串的保留前缀）。
//
// 命中的后果是整笔拒绝而不是悄悄丢掉那一项：motty 在 notes_library.go 里就是这么
// 做的。批量加标签时静默少一条，比一句「这一条不行」难查得多——人会以为已经加上了。
func ValidPlainTag(tag string) error {
	if tag == "" || strings.Contains(tag, ",") || strings.HasPrefix(tag, structuralPrefix) {
		return fmt.Errorf("%w: %q", ErrBadTag, tag)
	}
	return nil
}

// NormalizeTags 把一组标签写成规范形：每条先 TrimSpace；普通标签空的与重的丢掉；
// 结构串按身份去重（同一个 CatalogID / 同一条路径 / 同一个来源 app 只留一份），并把字段
// 按当前值重新编一次，免得同一个 ID 因为大小写或百分号写法不同在屏幕上出现两个 pill。
//
// 以 `{@` 开头又解不出来的那一条也丢掉：它既不是挂接串（段数或转义不对），也不是
// 合法的普通标签（那个前缀是保留的）。留着它会多出一个点不动又删不干净的 pill。
//
// 顺序照 motty：保留原有相对顺序，只在出现重复时丢后面的那一个。排序会让人刚加的那
// 一条不知道跳去哪儿。
func NormalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seenHost := map[string]bool{}
	seenGroup := map[string]bool{}
	seenApp := map[string]bool{}
	seenPlain := map[string]bool{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if h, ok := ParseHostTag(tag); ok {
			if seenHost[h.ID] {
				continue
			}
			seenHost[h.ID] = true
			out = append(out, EncodeHostTag(h))
			continue
		}
		if name, ok := ParseAppTag(tag); ok {
			// 一篇只留一个来源：先到先得，后面那一个（名字相同还是不同都一样）丢掉。
			// 那一句是这篇刚被建出来时写上的来路，比后来被别的 app 追上去的那一句准。
			if len(seenApp) > 0 {
				continue
			}
			seenApp[name] = true
			out = append(out, EncodeAppTag(name))
			continue
		}
		if path, ok := ParseGroupTag(tag); ok {
			if seenGroup[path] {
				continue
			}
			seenGroup[path] = true
			out = append(out, EncodeGroupTag(path))
			continue
		}
		if strings.HasPrefix(tag, structuralPrefix) {
			continue // 假结构串：两头都不是，留下就是删不掉的垃圾
		}
		if seenPlain[tag] {
			continue
		}
		seenPlain[tag] = true
		out = append(out, tag)
	}
	return out
}

// GroupWithin 判断 path 落在 prefix 之下（含自身）。主机组是斜杠路径，所以「在
// 机房/A 下」就是「等于它」或「以它加一个斜杠开头」——拿裸前缀比会把 "机房/AB"
// 也算进 "机房/A" 里。
func GroupWithin(path, prefix string) bool {
	if path == "" || prefix == "" {
		return false
	}
	if path == prefix {
		return true
	}
	return strings.HasPrefix(path, prefix+"/")
}

// GroupChain 把一条主机所在路径摊成它自己与每一级祖先："机房/A/3 柜" 出
// ["机房", "机房/A", "机房/A/3 柜"]。「只看这台机器」那一挡要同时认得整条链，
// 因为挂接可以挂在任意一级分组上。
func GroupChain(path string) []string {
	if path == "" {
		return nil
	}
	var chain []string
	for i, part := range strings.Split(path, "/") {
		if i == 0 {
			chain = append(chain, part)
			continue
		}
		chain = append(chain, chain[i-1]+"/"+part)
	}
	return chain
}

// ReconcileTags 按现在的机器与分组名单刷新一次标签：认得出的 host 串把三个缓存字段
// 换成新值，认不出的整条丢掉并计个数；分组串同理。普通标签原样留下。
//
// dropped 只计结构串：那才是「这台机器已经不在了」这句话的依据。普通标签永远算认得，
// 它们是人自己写的，没人有资格替机器名单裁决。
//
// groups 要传「全部存在的分组路径」——分组表里那一项，以及配置档 Group 落出来的每一
// 级前缀（一个分组可以只活在配置档的路径里，表里根本没有那一行）。这两路由调用方合好
// 再进来，因为这个包不该知道配置档长什么样。
func ReconcileTags(tags []string, hosts []HostRef, groups []string) (out []string, dropped int) {
	byID := make(map[string]HostRef, len(hosts))
	for _, h := range hosts {
		byID[h.ID] = h
	}
	known := make(map[string]bool, len(groups))
	for _, g := range groups {
		known[g] = true
	}
	out = make([]string, 0, len(tags))
	seenHost := map[string]bool{}
	seenGroup := map[string]bool{}
	seenApp := map[string]bool{}
	for _, tag := range tags {
		if h, ok := ParseHostTag(tag); ok {
			cur, found := byID[h.ID]
			if !found || seenHost[h.ID] {
				if !found {
					dropped++
				}
				continue
			}
			seenHost[h.ID] = true
			out = append(out, EncodeHostTag(cur))
			continue
		}
		if name, ok := ParseAppTag(tag); ok {
			// 来源标签只刷新不丢弃：没有哪个 app 有资格拿着「我这本地没这个 app」
			// 裁决别人的来路不存在——那正是共享库要防的那件事。
			if len(seenApp) > 0 {
				continue
			}
			seenApp[name] = true
			out = append(out, EncodeAppTag(name))
			continue
		}
		if path, ok := ParseGroupTag(tag); ok {
			if !known[path] || seenGroup[path] {
				if !known[path] {
					dropped++
				}
				continue
			}
			seenGroup[path] = true
			out = append(out, EncodeGroupTag(path))
			continue
		}
		if strings.HasPrefix(tag, structuralPrefix) {
			continue // 假结构串：跟 NormalizeTags 同一个口径，两头都不是就都不是
		}
		out = append(out, tag)
	}
	return out, dropped
}

// HostsInGroup 从机器名单里挑出落在某个分组（含子孙分组）之下的那几台。给「只看
// 这台机器/这一组」那一挡用：它比的是路径而不是 ID，所以配置档换了机器名也在。
func HostsInGroup(hosts []HostRef, groupPaths func(HostRef) string, prefix string) []HostRef {
	if prefix == "" {
		return slices.Clone(hosts)
	}
	var out []HostRef
	for _, h := range hosts {
		if GroupWithin(groupPaths(h), prefix) {
			out = append(out, h)
		}
	}
	return out
}
