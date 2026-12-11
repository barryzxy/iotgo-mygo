package notebook

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// noteFormatButton 是那一排里的一颗：id 进元素名，label 是可访问名，note 是提示。
// icon 是 kebab 名：appIconButton 走库自己的图标表，这里不再持 *ui.SVG。
type noteFormatButton struct {
	id     string
	icon   string
	label  string
	note   string
	before string
	after  string
}

// noteInlineFormats 是那八颗粒内标记。顺序照工具条上从左到右。
func noteInlineFormats() []noteFormatButton {
	return []noteFormatButton{
		{"bold", "bold", "Bold", "Make the chosen words heavy.", "**", "**"},
		{"italic", "italic", "Italic", "Slant the chosen words.", "*", "*"},
		{"underline", "underline", "Underline", "Draw a line under the chosen words.", "<u>", "</u>"},
		{"strike", "strikethrough", "Strikethrough", "Cross the chosen words out.", "~~", "~~"},
		{"mark", "highlighter", "Highlight", "Put a colour behind the chosen words.", "<mark>", "</mark>"},
		{"code", "code", "Inline Code", "Show the chosen words as they are written.", "`", "`"},
		{"sup", "superscript", "Superscript", "Raise the chosen words, as in x².", "<sup>", "</sup>"},
		{"sub", "subscript", "Subscript", "Lower the chosen words, as in U₁.", "<sub>", "</sub>"},
	}
}

// noteListFormats 是那一排里改「这一块是什么」的四颗。引用也算一种块，所以跟在这里而不是
// 另找一处：人眼里的「这段变成那样」就是这五样。
func noteListFormats() []noteFormatButton {
	return []noteFormatButton{
		{"bullet", "list", "Bulleted List", "Turn this block into a list of things.", "", ""},
		{"ordered", "list-ordered", "Numbered List", "Turn this block into steps in order.", "", ""},
		{"task", "list-checks", "Task List", "Turn this block into boxes to tick.", "", ""},
		{"quote", "quote", "Quote", "Turn this block into cited words.", "", ""},
	}
}

// noteListKind 认那一颗对应哪一种块。画与按都从这一条走，免得两处名单飘开。
func noteListKind(id string) notes.BlockKind {
	switch id {
	case "bullet":
		return notes.BlockList
	case "ordered":
		return notes.BlockOrdered
	case "task":
		return notes.BlockTask
	case "quote":
		return notes.BlockQuote
	}
	return notes.BlockParagraph
}

// noteFormatInserts 是那一排右边那五颗与「插入」那一列共用的骨架。caret 是插完之后光标
// 落在骨架里的第几个字节（负数是末尾）——人要的从来不是「插好了然后自己去找到该写的地方」，
// 而是光标已经站在那一个空位上。
type noteInsert struct {
	id     string
	icon   string
	label  string
	note   string
	insert string
	caret  int
	block  bool // 这是自己占一块的那一种：光标在行中就先换一个行
	group  string
}

// insertSkeletons 造那一张表。标题、图片地址那几串要过译文，所以每次现算而不是
// 包级变量：语言是可以不换重启就改的。
func (b *Book) insertSkeletons() []noteInsert {
	col := b.tr("Column")
	alt := b.tr("Picture description")
	code := "```\n\n```\n"
	math := "$$\n\n$$\n"
	table := "| " + col + " | " + col + " |\n| --- | --- |\n|  |  |\n"
	link := "[" + b.tr("Link text") + "](https://)"
	image := "![" + alt + "](https://)"
	return []noteInsert{
		{"code-block", "square-code", "Code Block", "A fence for a command or a snippet. Type the language after the first three ticks.", code, 4, true, "Blocks"},
		{"table", "table", "Table", "Three rows to start: names, a rule, one row of your own.", table, strings.Index(table, "\n|  |") + 4, true, "Blocks"},
		{"divider", "minus", "Divider", "A line across the page.", "\n---\n", -1, true, "Blocks"},
		{"mermaid", "workflow", "Diagram", "A fenced block for a chart. It stays code here: this app draws no charts.", "```mermaid\ngraph TD\n\tA[" + b.tr("Start") + "]\n```\n", 14, true, "Blocks"},
		{"math-block", "sigma", "Formula", "A TeX of its own. It shows as it is written: this app typesets nothing.", math, 4, true, "Math"},
		{"math-inline", "superscript", "Inline Formula", "TeX within a sentence.", "$$", 1, false, "Math"},
		{"alert", "info", "Callout", "A note beside your words: a block quote GitHub writes as > [!NOTE].", "> [!NOTE]\n> ", -1, true, "Blocks"},
		{"footnote", "book-open", "Footnote", "A mark here and its words at the end of the page.", "[^1]", 2, false, "Math"},
		{"link", "link", "Link", "Words that point somewhere.", link, 1, false, "Inline"},
		{"image", "image", "Image", "A picture by its address.", image, 2, false, "Inline"},
		{"wiki", "link-2", "Wiki Link", "Point at another note by its title. It shows as that title once typed.", "[[]]", 2, false, "Inline"},
	}
}

// insertByID 认那一列里被按下的是哪一项。
func (b *Book) insertByID(id string) (noteInsert, bool) {
	for _, one := range b.insertSkeletons() {
		if one.id == id {
			return one, true
		}
	}
	return noteInsert{}, false
}

// formatGap 是那一排里的小竖线：分组靠空白分不开，二十来颗挤在一起会数错位置。which 是
// 那一道缝的名字：同一个父元素底下两颗同 key 的 Box 会共享一份状态，内核会直接报出来。
func formatGap(p ink, which string) {
	ui.Box().Key("note-format-gap-"+which).Style(style.Margin(0, 4), style.Background(p.hairline), style.NoShrink(true), style.Height(16), style.Width(1))
}

// formatTrigger 是那一排里两个下拉的那一颗：图标 + 现在的名字 + 一个向下的箭头。它得是
// 一个元素而不是按钮控件，因为菜单要拿它当开合的那一颗，而库的按钮自己带内边距，摆在这一
// 排里会比旁边的图标按钮高出一截。iconName 是 kebab 名，交给 icon.Must 取图。
func formatTrigger(p ink, iconName string, label string, disabled bool) ui.Element {
	// 灰了这一颗就换个颜色并把图标也换淡：元素没有整块透明度可改，而一颗看上去还能按
	// 的下拉比一颗灰掉的下拉更容易让人白按一次。
	color, iconColor := p.text, p.muted
	if disabled {
		color, iconColor = p.faint, p.faint
	}
	el := ui.Row().Key("note-format-trigger-"+label).Style(style.NoShrink(true), style.Cursor(style.CursorPointer), style.Radius(4), style.Padding(3, 6), style.Align(style.Center), style.Gap(3))
	el.Disabled(disabled)
	el.Children(func() {
		icon.View(icon.Must(iconName)).Style(style.Shrink(0), style.TextColor(iconColor), style.Height(13), style.Width(13))
		typography.Text(label, typography.TextOptions{Lines: 1,
			Color: color,
			Size:  11.5}).Style(style.Shrink(0))
		icon.View(icon.Must("chevron-down")).Style(style.Shrink(0), style.TextColor(iconColor), style.Height(11), style.Width(11))
	})
	return el
}

// noteKindName 说这一块现在是什么，给「标题」那一列的触发那颗当名字。标题自己不走这里：
// 那一级要说成「%d 级标题」，与菜单里那六行同一个说法。列表与引用各有自己的按钮，所以
// 那里只说「这是一块列表」而不是教人去点哪一颗。
func noteKindName(kind notes.BlockKind) string {
	switch kind {
	case notes.BlockList:
		return "Bulleted List"
	case notes.BlockOrdered:
		return "Numbered List"
	case notes.BlockTask:
		return "Task List"
	case notes.BlockQuote:
		return "Quote"
	case notes.BlockCode:
		return "Code Block"
	case notes.BlockTable:
		return "Table"
	case notes.BlockDivider:
		return "Divider"
	}
	return "Plain Text"
}
