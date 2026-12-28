package screen

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/form"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// windowCats 是一扇最小的设置窗：两个分类、一节、一条开关。Toggle 绑的是宿主那个
// bool——页把它交给 form.SettingsPage，自己一份副本都不留。
func windowCats(on *bool) []form.SettingsCategory {
	return []form.SettingsCategory{
		{ID: "conn", Title: "Connection", Icon: "network", Sections: []form.SettingsSection{
			{ID: "conn-main", Title: "Link", Items: []form.SettingsItem{
				{ID: "static", Title: "Static address", Description: "Pin the lease", Toggle: on},
			}},
		}},
		{ID: "logs", Title: "Logging", Icon: "server", Sections: []form.SettingsSection{
			{ID: "logs-main", Title: "Sink", Items: []form.SettingsItem{
				{ID: "verbose", Title: "Verbose", Description: "Frame by frame", Toggle: on},
			}},
		}},
	}
}

// 按下保存与放弃，叫的是宿主递进来的那两只手：页自己不写数据，也不在绘制轮次里等谁。
func TestSettingsWindowHandlers(t *testing.T) {
	on, cat, applied, reverted := false, "conn", 0, 0
	tt := uitest.Open(t, uitest.Padded(func() {
		SettingsWindow(&cat, windowCats(&on), func() bool { return true }, SettingsWindowOptions{
			Title: "Gateway", Apply: func() { applied++ }, Revert: func() { reverted++ },
		})
	}), 780, 520)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Save")
	uitest.Click(t, tt, "Discard")
	tt.Advance(20 * time.Millisecond)
	if applied != 1 || reverted != 1 {
		t.Errorf("applied = %d, reverted = %d，想要各 1", applied, reverted)
	}
	// 那两声是脏条自己带的：本件只把点击转成回调，不改它的声音口径。
	uitest.Cues(t, before, sound.Success, sound.Close)
	uitest.Rests(t, tt, "SettingsWindow handlers")
}

// 没递手的那一颗直接按住：宁可点下去没反应，也不让一次点击假成一个已经成了的动作。
func TestSettingsWindowNoHandler(t *testing.T) {
	on, cat, applied := false, "conn", 0
	tt := uitest.Open(t, uitest.Padded(func() {
		SettingsWindow(&cat, windowCats(&on), func() bool { return true }, SettingsWindowOptions{
			Title: "Gateway", Apply: func() { applied++ },
		})
	}), 780, 520)
	before := uitest.Baseline()
	// 没递 Revert 的那颗被页自己按住了：不管 MyGo 是报「点不动」还是把这一击吞下，
	// 口径只有一个——不响、也不叫到任何人的手里。
	_ = tt.Click("Discard")
	tt.Advance(20 * time.Millisecond)
	uitest.Cues(t, before)
	// 递了 Apply 的那一颗照旧叫得动。
	uitest.Click(t, tt, "Save")
	tt.Advance(20 * time.Millisecond)
	if applied != 1 {
		t.Errorf("递了 Apply 那一颗却没叫：applied = %d", applied)
	}
	uitest.Rests(t, tt, "SettingsWindow no handler")
}

// 不脏时那一横整条按住：点不到它，也就一声也不会响、宿主的手也不会被叫。
func TestSettingsWindowClean(t *testing.T) {
	on, cat, applied := false, "conn", 0
	tt := uitest.Open(t, uitest.Padded(func() {
		SettingsWindow(&cat, windowCats(&on), func() bool { return false }, SettingsWindowOptions{
			Title: "Gateway", Apply: func() { applied++ },
		})
	}), 780, 520)
	before := uitest.Baseline()
	if err := tt.Click("Save"); err == nil {
		t.Error("不脏时那一横还点得动 Save")
	}
	tt.Advance(20 * time.Millisecond)
	if applied != 0 {
		t.Errorf("没改动也存了一次：applied = %d", applied)
	}
	uitest.Cues(t, before)
	uitest.Rests(t, tt, "SettingsWindow clean")
}

// 返回两件都是活的：root 是整页，panel 是设置页正文那一列——顶横的插槽真把宿主的话
// 摆出来了，而条目在 panel 里画着。
func TestSettingsWindowReturns(t *testing.T) {
	on, cat := false, "conn"
	var head, body ui.Element
	tt := uitest.Open(t, uitest.Padded(func() {
		head, body = SettingsWindow(&cat, windowCats(&on), func() bool { return true }, SettingsWindowOptions{
			Title: "Gateway", Hint: "Applies to this gateway",
			Actions: func() { ui.Text("Export") },
		})
	}), 780, 520)
	if head.ID() == 0 || body.ID() == 0 {
		t.Fatalf("root/panel 有一件是零值：%d, %d", head.ID(), body.ID())
	}
	for _, want := range []string{"Applies to this gateway", "Export", "Static address", "Connection"} {
		if !tt.HasExactText(want) {
			t.Errorf("屏上找不到 %q：%q", want, tt.Texts())
		}
	}
	uitest.Rests(t, tt, "SettingsWindow returns")
}

// 分类、分类表、脏标志三样缺任一，这一页就没有「改了什么、往哪存」这件事：当场说清。
func TestSettingsWindowNeedsState(t *testing.T) {
	uitest.Panics(t, "screen: SettingsWindow needs a category, categories and a dirty flag", func() {
		ui.Render(func() {
			SettingsWindow(nil, nil, nil, SettingsWindowOptions{})
		}, 780, 520, 1)
	})
}
