package packager

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// Names add version, platform and a windows suffix.
func TestName(t *testing.T) {
	c := Config{Bin: "app", Version: "1.2.3"}
	if got := c.Name(Target{"windows", "amd64"}); got != "app_1.2.3_windows_amd64.exe" {
		t.Errorf("windows name = %q", got)
	}
	if got := c.Name(Target{"linux", "amd64"}); got != "app_1.2.3_linux_amd64" {
		t.Errorf("linux name = %q", got)
	}
}

// Ldflags stamp only the fields that are set.
func TestLdflags(t *testing.T) {
	c := Config{Version: "v1", Commit: "abc"}
	got := c.Ldflags()
	if !strings.Contains(got, "-s -w") || !strings.Contains(got, "-X main.Version=v1") ||
		!strings.Contains(got, "-X main.Commit=abc") || strings.Contains(got, "main.Date") {
		t.Errorf("ldflags = %q", got)
	}
	d := Config{Var: "pkg.App.Version", Version: "v2"}.Ldflags()
	if !strings.Contains(d, "-X pkg.App.Version=v2") {
		t.Errorf("custom var = %q", d)
	}
}

// Plan yields one job per default target with a cross env.
func TestPlan(t *testing.T) {
	c := Config{Pkg: "./cmd/app", Bin: "app"}
	jobs := c.Plan()
	if len(jobs) != len(DefaultTargets()) {
		t.Fatalf("got %d jobs, want %d", len(jobs), len(DefaultTargets()))
	}
	first := jobs[0]
	if first.Args[0] != "build" || first.Args[len(first.Args)-1] != "./cmd/app" {
		t.Errorf("args = %v", first.Args)
	}
	joined := strings.Join(first.Env, " ")
	if !strings.Contains(joined, "GOOS=") || !strings.Contains(joined, "GOARCH=") {
		t.Errorf("env = %v", first.Env)
	}
}

// Build runs every job once and stops on the first error.
func TestBuild(t *testing.T) {
	calls := 0
	c := Config{Pkg: "./p", Bin: "b", Targets: []Target{{"linux", "amd64"}}}
	if err := c.Build(func(*exec.Cmd) error { calls++; return nil }); err != nil || calls != 1 {
		t.Errorf("run: calls %d err %v", calls, err)
	}
	boom := errors.New("nope")
	if err := c.Build(func(*exec.Cmd) error { return boom }); err == nil || !strings.Contains(err.Error(), "linux/amd64") {
		t.Errorf("want wrapped target error, got %v", err)
	}
	if err := (Config{Bin: "b"}).Build(nil); err == nil {
		t.Error("empty package should error")
	}
}
