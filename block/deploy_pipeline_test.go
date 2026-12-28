package block

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/devtools"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// runs 是三段流水线：跑完的一段、正在跑的一段、还没轮到的一段。
func runs() []Stage {
	return []Stage{
		{Name: "Build", Env: devtools.StageDevelopment, State: devtools.StepDone, Run: 42 * time.Second, Note: "sha 9f2c1a"},
		{Name: "Staging", Env: devtools.StageStaging, State: devtools.StepRunning, Note: "warming pods"},
		{Name: "Production", Env: devtools.StageProduction, State: devtools.StepPending},
	}
}

// 点一行写回的是宿主的下标，步骤条读的就是同一个数：断的是数，不是屏上的字。
func TestDeployPipelinePicks(t *testing.T) {
	selected := 0
	tt := uitest.Open(t, uitest.Padded(func() {
		DeployPipeline(runs(), &selected, DeployPipelineOptions{})
	}), 700, 400)
	uitest.Click(t, tt, "Staging")
	tt.Advance(20 * time.Millisecond)
	if selected != 1 {
		t.Errorf("selected = %d，想要 1", selected)
	}
	uitest.Rests(t, tt, "DeployPipeline pick")
}

// 用时只在跑完的那段上屏，合计那一句吃的是全表之和。
func TestDeployPipelineTimes(t *testing.T) {
	selected := 0
	tt := uitest.Open(t, uitest.Padded(func() {
		DeployPipeline(runs(), &selected, DeployPipelineOptions{})
	}), 700, 400)
	if !tt.HasExactText("42s") {
		t.Errorf("跑完那段没显用时：%q", tt.Texts())
	}
	if !tt.HasExactText("42s in total") {
		t.Errorf("合计那句不对：%q", tt.Texts())
	}
	// 环境徽章那两句话来自 devtools 的默认命名，块不替它改口。
	if !tt.HasExactText("Development") || !tt.HasExactText("Production") {
		t.Errorf("环境徽章没上屏：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "DeployPipeline times")
}

// 下标得落在段数以内：步骤条对越界直接 panic，这里先挡下来并说清是哪一格。
func TestDeployPipelineKeepsRange(t *testing.T) {
	outsider := 7
	uitest.Panics(t, "block: DeployPipeline stage 7 of 3", func() {
		ui.Render(func() {
			DeployPipeline(runs(), &outsider, DeployPipelineOptions{})
		}, 700, 400, 1)
	})
}
