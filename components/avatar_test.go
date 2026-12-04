package components

// avatar_test.go 只看三件会坏的事：没名字时这张脸还认不认得出、状态点有没有
// 把话说明白、折起来的人数对不对。缩写取哪两个字母、无照片时哈希成什么色相
// 都是原生的事，不在这里复述。

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 没名字又没照片时不能留一个无名的圆圈：得有个可念的名字（Tip 优先，
// 什么都没有时用「Avatar」占位）。
func TestAvatarWithoutAPersonIsStillNamed(t *testing.T) {
	tt := newTester(t, column(func(c *ui.Context) {
		Avatar(c, AvatarProps{Tip: "未分配负责人"})
		Avatar(c, AvatarProps{})
	}))
	for _, want := range []string{"未分配负责人", "Avatar"} {
		if _, ok := tt.AccessByRole(ui.RoleImage, want); !ok {
			t.Fatalf("空头像丢了名字 %q: %v", want, tt.AccessAll())
		}
	}
}

// 状态点不能只靠颜色：色盲看不出绿与红的差别，读屏更是根本不念。
// 忘了写说明时退到色调名，至少树上还有一句能读的话。
func TestAvatarStatusIsSpelledOut(t *testing.T) {
	tt := newTester(t, column(func(c *ui.Context) {
		Avatar(c, AvatarProps{Name: "Barry", Status: &AvatarStatus{Tone: ToneSuccess, Label: "在线"}})
		Avatar(c, AvatarProps{Name: "Zxy", Status: &AvatarStatus{Tone: ToneDanger}})
	}))
	for _, want := range []string{"在线", "Danger"} {
		if _, ok := tt.AccessByRole(ui.RoleStatus, want); !ok {
			t.Fatalf("状态点没把话说明白（缺 %q）: %v", want, tt.AccessAll())
		}
	}
}

// 超出 Max 的人折成末尾一块「+N」：挤在工具条里的一排头像，「还有几个」比
// 「每个人是谁」更常用。没画出来的人也不该还留在无障碍树里报名。
func TestAvatarGroupFoldsExtraIntoCount(t *testing.T) {
	people := []AvatarProps{{Name: "Amy"}, {Name: "Bo"}, {Name: "Cy"}, {Name: "Di"}, {Name: "Ed"}}
	tt := newTester(t, column(func(c *ui.Context) {
		AvatarGroup(c, people, AvatarGroupProps{Max: 3})
	}))
	if !tt.HasText("+2") {
		t.Fatalf("五个人最多画三个，末尾该有的 +2 呢: %v", tt.Texts())
	}
	for _, name := range []string{"Di", "Ed"} {
		if _, ok := tt.AccessByRole(ui.RoleImage, name); ok {
			t.Fatalf("%s 已经折进 +2，不该还在树里", name)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "Amy"); !ok {
		t.Fatalf("排在最前的人丢了: %v", tt.AccessAll())
	}
}
