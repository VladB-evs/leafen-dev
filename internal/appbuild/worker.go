// Package appbuild builds an app's Go worker one way wherever it is built —
// `leafen app validate`, `build` and `dev`, and the build of Leafen's own
// apps (scripts/build-app-worker) — so the same source makes the same bytes.
// It builds the worker as its own module, without a go.work above it, without
// paths of the machine or the Git revision, and with the Go release its go.mod
// names.
package appbuild

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

var (
	toolchainLine = regexp.MustCompile(`(?m)^toolchain[ \t]+(go\d+\.\d+\.\d+)[ \t]*(?://.*)?\r?$`)
	goLine        = regexp.MustCompile(`(?m)^go[ \t]+(\d+\.\d+\.\d+)[ \t]*(?://.*)?\r?$`)
)

// Toolchain is the Go release a worker's go.mod names to build it with: its
// toolchain line, else a go line naming a release (go 1.27.4). It is "" for
// one naming none: a go line like 1.24 says only the oldest that will do.
func Toolchain(goMod []byte) string {
	if named := toolchainLine.FindSubmatch(goMod); named != nil {
		return string(named[1])
	}
	if named := goLine.FindSubmatch(goMod); named != nil {
		return "go" + string(named[1])
	}
	return ""
}

// Available says why the go command can't run a release here, when it has
// neither it nor a way to get it.
func Available(source, toolchain string) error {
	command := exec.Command("go", "env", "GOVERSION")
	command.Dir = source
	command.Env = environment(toolchain)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.Join(strings.Fields(string(output)), " "))
	}
	return nil
}

// Build builds the Go worker module in source to target, an absolute path,
// with toolchain, or the installed Go when that is "".
func Build(source, target, toolchain string, output io.Writer) error {
	command := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-buildmode=c-shared", "-o", target, ".")
	command.Dir, command.Stdout, command.Stderr = source, output, output
	command.Env = environment(toolchain)
	return command.Run()
}

func environment(toolchain string) []string {
	variables := append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "GOWORK=off")
	if toolchain != "" {
		variables = append(variables, "GOTOOLCHAIN="+toolchain)
	}
	return variables
}
