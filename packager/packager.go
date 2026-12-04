// Package packager plans and runs cross-platform builds of a MyGo app.
//
// 本仓是设计系统库，宿主是十几个桌面 App，发布时每个都要出 windows、
// darwin-amd64、darwin-arm64、linux 若干档。手写一串 go build 容易漏平台、
// 漏版本戳。packager 把这些拼成一组 Job：Plan 是纯函数，单测直接断言
// argv/env/产物名；Build 只把每个 Job 交给可注入的执行函数。真正的
// 原生打包（.app/.dmg、签名、上传）仍走 mygo build，这里只统一跨平台
// 交叉编译这一层。
package packager

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Target is one OS/arch combination to build for.
type Target struct{ OS, Arch string }

// DefaultTargets are the desktop platforms hosts usually ship.
func DefaultTargets() []Target {
	return []Target{
		{OS: "windows", Arch: "amd64"},
		{OS: "darwin", Arch: "amd64"},
		{OS: "darwin", Arch: "arm64"},
		{OS: "linux", Arch: "amd64"},
	}
}

// Config describes one cross-platform build.
type Config struct {
	// Pkg is the package to build, e.g. "./cmd/app".
	Pkg string
	// Bin is the output base name, e.g. "iotgo-serial".
	Bin string
	// OutDir holds artifacts; "build" when empty.
	OutDir string
	// Version, Commit and Date are stamped through -ldflags -X.
	Version, Commit, Date string
	// Targets empty means DefaultTargets.
	Targets []Target
	// Var is the ldflags symbol for Version; "main.Version" when empty.
	// Commit and Date reuse its package prefix.
	Var string
	// Tags are build tags, Extra adds raw -ldflags entries.
	Tags  []string
	Extra []string
}

// Name gives the artifact file name for one target.
func (c Config) Name(t Target) string {
	name := c.Bin
	if c.Version != "" {
		name += "_" + c.Version
	}
	name += "_" + t.OS + "_" + t.Arch
	if t.OS == "windows" {
		name += ".exe"
	}
	return name
}

// pkgPrefix is the package part of Var, for the Commit and Date symbols.
func (c Config) pkgPrefix() string {
	v := c.Var
	if v == "" {
		v = "main.Version"
	}
	if i := strings.LastIndex(v, "."); i >= 0 {
		return v[:i]
	}
	return v
}

// Ldflags builds the -ldflags value from the stamped fields.
func (c Config) Ldflags() string {
	prefix := c.pkgPrefix()
	flags := append([]string{"-s", "-w"}, c.Extra...)
	add := func(sym, val string) {
		if val != "" {
			flags = append(flags, "-X "+sym+"="+val)
		}
	}
	add(c.varOr("Version"), c.Version)
	add(prefix+".Commit", c.Commit)
	add(prefix+".Date", c.Date)
	return strings.Join(flags, " ")
}

// varOr returns Var when it names the given field, else the prefix default.
func (c Config) varOr(field string) string {
	if c.Var != "" {
		return c.Var
	}
	return "main." + field
}

// Job is one go build command and its environment.
type Job struct {
	Target Target
	Path   string
	Args   []string
	Env    []string
}

// Plan lists the builds without running them.
func (c Config) Plan() []Job {
	targets := c.Targets
	if len(targets) == 0 {
		targets = DefaultTargets()
	}
	dir := c.OutDir
	if dir == "" {
		dir = "build"
	}
	var jobs []Job
	for _, t := range targets {
		out := filepath.ToSlash(filepath.Join(dir, c.Name(t)))
		args := []string{"build", "-o", out, "-ldflags", c.Ldflags()}
		if len(c.Tags) > 0 {
			args = append(args, "-tags", strings.Join(c.Tags, ","))
		}
		args = append(args, c.Pkg)
		jobs = append(jobs, Job{
			Target: t,
			Path:   filepath.Join(dir, c.Name(t)),
			Args:   args,
			Env:    []string{"GOOS=" + t.OS, "GOARCH=" + t.Arch},
		})
	}
	return jobs
}

// Build runs each planned job through run; nil run uses os/exec.
func (c Config) Build(run func(*exec.Cmd) error) error {
	if c.Pkg == "" || c.Bin == "" {
		return fmt.Errorf("packager: build needs a package and a binary name")
	}
	if run == nil {
		run = func(cmd *exec.Cmd) error { return cmd.Run() }
	}
	for _, j := range c.Plan() {
		cmd := exec.Command("go", j.Args...)
		cmd.Env = append(os.Environ(), j.Env...)
		if err := run(cmd); err != nil {
			return fmt.Errorf("packager: %s/%s: %w", j.Target.OS, j.Target.Arch, err)
		}
	}
	return nil
}
