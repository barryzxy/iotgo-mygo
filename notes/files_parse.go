package notes

import (
	"os"
	"strings"

	_ "image/gif"  // 注册魔数：SniffImage 只解配置，但这几个包不引进来 DecodeConfig 不认识
	_ "image/jpeg" //
	_ "image/png"  //

	_ "golang.org/x/image/webp"
)

// stripFirstH1 把第一行 H1 从文里摘出来，返回标题与剩下的正文。与 NoteMarkdown 互补：
// 那边「正文自己以同一句 H1 开头就不补」，这边读回来就只剥一行——剥完再补出去必须
// 字节不变，这条 round-trip 在 store_file_test.go 里钉着。
//
// 定位靠结构而不是字符串相等：firstH1 认的是「第一个非空行且形如 # +空白+文字」，
// 这里就剥那同一行——拿 "# "+title 去比会把 "#\t题" 这种合法写法整篇剥空。
// H1 之前的空行是人的排版，留着；紧随的一个空行是补题时插的分隔，剥掉。
func stripFirstH1(content string) (title, body string) {
	t, ok := firstH1(content)
	if !ok {
		return "", content
	}
	rest := content
	for {
		line, tail, hasMore := strings.Cut(rest, "\n")
		if strings.TrimSpace(line) == "" {
			if !hasMore {
				return t, ""
			}
			rest = tail
			continue
		}
		// 这里就是 firstH1 认出的那一行：剥掉它，剩下的交回正文。
		if hasMore {
			rest = tail
		} else {
			rest = ""
		}
		break
	}
	return t, strings.TrimPrefix(rest, "\n")
}

// parseNoteFile 把磁盘上的一份 .md 摊成标题与正文。没有 H1 时标题用 fallback（索引里
// 那一句）：文件是用户在别的编辑器里写的可能性存在，但库里的名字不该被一次外部改名
// 吃掉——那是「怎么看」与「写了什么」的分工（notes_state.go 说过同一件事）。
func parseNoteFile(content, fallbackTitle string) (title, body string) {
	t, rest := stripFirstH1(content)
	if t == "" {
		return fallbackTitle, content
	}
	return t, rest
}

// titleFromName 从文件名倒推一句标题：去掉 .md 与 "-<id8>" 的尾巴。孤儿导入的第一行
// 不是 H1 时用它的多出来的那一段——盘上的名字比空标题说得清。
func titleFromName(name string) string {
	base := strings.TrimSuffix(name, ".md")
	if i := strings.LastIndex(base, "-"); i > 0 && len(base)-i-1 == 8 {
		tail := base[i+1:]
		if isHexish(tail) {
			return base[:i]
		}
	}
	return base
}

func isHexish(s string) bool {
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return len(s) > 0
}

// fileIsReadOnly 问库根下那一支文件是不是被明确设成了只读（Windows 的「只读」勾选与
// POSIX 的 chmod 444 都落在「owner 没有写位」这一条上）。文件不在不算只读——那是
// 「还没落过盘」，正是要写出去的那一种。
//
// 只查文件本身、不查它所在的目录：Windows 给目录返回的权限位由 ACL 推出来，正常可写
// 的目录经常报成没有写位，拿它当判据会让每一篇都被误说成只读。
func fileIsReadOnly(root, rel string) bool {
	if rel == "" {
		return false
	}
	info, err := os.Stat(absUnder(root, rel))
	if err != nil {
		return false
	}
	return info.Mode().Perm()&0o200 == 0
}
