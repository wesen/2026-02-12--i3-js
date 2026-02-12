package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type runner struct {
	harness string
	env     []string
	timeout time.Duration
}

func (r runner) run(step string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, r.harness, args...)
	cmd.Env = append(os.Environ(), r.env...)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s failed: %w\ncommand: %s %v\noutput:\n%s", step, err, r.harness, args, string(out))
	}

	fmt.Printf("== %s ==\n%s\n", step, string(out))
	return nil
}

func main() {
	harnessPath := flag.String("harness", "scripts/i3-xvfb-harness.sh", "path to harness script")
	display := flag.String("display", ":109", "X display for the smoke run")
	stateDir := flag.String("state-dir", ".tmp/i3-harness-smoke", "harness state directory")
	outDir := flag.String("out-dir", ".tmp/i3-harness-smoke/artifacts", "artifact directory")
	timeout := flag.Duration("timeout", 20*time.Second, "timeout per harness command")
	flag.Parse()

	if _, err := os.Stat(*harnessPath); err != nil {
		fmt.Fprintf(os.Stderr, "harness not found: %s (%v)\n", *harnessPath, err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create out dir %s: %v\n", *outDir, err)
		os.Exit(1)
	}

	r := runner{
		harness: *harnessPath,
		env: []string{
			"I3_HARNESS_DISPLAY=" + *display,
			"I3_HARNESS_STATE_DIR=" + *stateDir,
		},
		timeout: *timeout,
	}

	if err := r.run("start", "start"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	defer func() {
		if err := r.run("stop", "stop"); err != nil {
			fmt.Fprintf(os.Stderr, "cleanup failed: %v\n", err)
		}
	}()

	if err := r.run("status", "status"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := r.run("i3 version", "i3-msg", "-t", "get_version"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := r.run("command run", "run", "--", "sh", "-lc", "printf 'smoke-ok\\n' > /tmp/i3-harness-smoke.txt"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	screenshot := filepath.Join(*outDir, "smoke-root.png")
	if err := r.run("screenshot", "screenshot", screenshot); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	info, err := os.Stat(screenshot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "expected screenshot missing: %s (%v)\n", screenshot, err)
		os.Exit(1)
	}
	if info.Size() == 0 {
		fmt.Fprintf(os.Stderr, "screenshot is empty: %s\n", screenshot)
		os.Exit(1)
	}

	fmt.Printf("Smoke test passed. Screenshot: %s (%d bytes)\n", screenshot, info.Size())
}
