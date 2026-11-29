// Package runner compiles and executes user code against stdin/stdout tests.
//
// Inside the production container the server runs as root and every program runs as the
// unprivileged "nobody" user with a scrubbed environment, CPU/process limits and a wall-clock
// timeout, in a throwaway directory. That keeps API keys and the database out of reach of
// submitted code. It is not a hardened multi-tenant sandbox — the app is single-user and auth-gated.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	runTimeout     = 10 * time.Second
	compileTimeout = 60 * time.Second
	maxOutput      = 256 * 1024
	maxTests       = 30
)

type lang struct {
	file    string
	compile []string // nil when interpreted
	run     []string
}

func pythonBin() string {
	if runtime.GOOS == "windows" {
		return "python"
	}
	return "python3"
}

var langs = map[string]lang{
	"python":     {file: "main.py", run: []string{pythonBin(), "-u", "main.py"}},
	"javascript": {file: "main.js", run: []string{"node", "main.js"}},
	"go":         {file: "main.go", compile: []string{"go", "build", "-o", exeName("main"), "main.go"}, run: []string{"./" + exeName("main")}},
	"cpp":        {file: "main.cpp", compile: []string{"g++", "-O2", "-std=c++17", "-o", exeName("main"), "main.cpp"}, run: []string{"./" + exeName("main")}},
	"java":       {file: "Main.java", compile: []string{"javac", "Main.java"}, run: []string{"java", "-Xss64m", "-cp", ".", "Main"}},
}

func exeName(n string) string {
	if runtime.GOOS == "windows" {
		return n + ".exe"
	}
	return n
}

// Languages reports which toolchains exist on this machine.
func Languages() map[string]bool {
	out := map[string]bool{}
	for name, l := range langs {
		bin := l.run[0]
		if l.compile != nil {
			bin = l.compile[0]
		}
		_, err := exec.LookPath(bin)
		out[name] = err == nil
	}
	return out
}

type Test struct {
	Input  string `json:"input"`
	Output string `json:"output"`
	Hidden bool   `json:"hidden"`
}

type Result struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exitCode"`
	TimeMs   int64  `json:"timeMs"`
	TimedOut bool   `json:"timedOut"`
}

type CaseResult struct {
	Index    int    `json:"index"`
	Hidden   bool   `json:"hidden"`
	Input    string `json:"input,omitempty"`
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
	Passed   bool   `json:"passed"`
	TimeMs   int64  `json:"timeMs"`
	TimedOut bool   `json:"timedOut"`
	ExitCode int    `json:"exitCode"`
}

type Report struct {
	CompileError string       `json:"compileError,omitempty"`
	Run          *Result      `json:"run,omitempty"` // for free runs with custom stdin
	Cases        []CaseResult `json:"cases,omitempty"`
	Passed       int          `json:"passed"`
	Total        int          `json:"total"`
}

// Execute compiles once, then either runs with custom stdin (tests == nil) or runs every test.
func Execute(ctx context.Context, language, code, stdin string, tests []Test) (*Report, error) {
	l, ok := langs[language]
	if !ok {
		return nil, fmt.Errorf("unsupported language %q", language)
	}
	if len(code) > 200_000 {
		return nil, errors.New("code too large")
	}
	if len(tests) > maxTests {
		tests = tests[:maxTests]
	}
	dir, err := os.MkdirTemp("", "lms-run-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	os.Chmod(dir, 0o777)
	if err := os.WriteFile(filepath.Join(dir, l.file), []byte(code), 0o666); err != nil {
		return nil, err
	}

	rep := &Report{}
	if l.compile != nil {
		res := run(ctx, dir, l.compile, "", compileTimeout, true)
		if res.ExitCode != 0 || res.TimedOut {
			msg := strings.TrimSpace(res.Stderr + "\n" + res.Stdout)
			if res.TimedOut {
				msg = "compilation timed out\n" + msg
			}
			rep.CompileError = msg
			rep.Total = len(tests)
			return rep, nil
		}
	}

	if tests == nil {
		res := run(ctx, dir, l.run, stdin, runTimeout, false)
		rep.Run = &res
		return rep, nil
	}
	rep.Total = len(tests)
	for i, t := range tests {
		res := run(ctx, dir, l.run, t.Input, runTimeout, false)
		cr := CaseResult{Index: i, Hidden: t.Hidden, TimeMs: res.TimeMs, TimedOut: res.TimedOut, ExitCode: res.ExitCode}
		cr.Passed = !res.TimedOut && res.ExitCode == 0 && normalize(res.Stdout) == normalize(t.Output)
		if !t.Hidden {
			cr.Input, cr.Expected, cr.Actual, cr.Stderr = t.Input, t.Output, clip(res.Stdout, 4000), clip(res.Stderr, 4000)
		} else if !cr.Passed {
			cr.Stderr = clip(res.Stderr, 1000)
		}
		if cr.Passed {
			rep.Passed++
		}
		rep.Cases = append(rep.Cases, cr)
	}
	return rep, nil
}

func normalize(s string) string {
	lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(s), "\r\n", "\n"), "\n")
	for i, ln := range lines {
		lines[i] = strings.Join(strings.Fields(ln), " ")
	}
	return strings.Join(lines, "\n")
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n] + "\n…(truncated)"
	}
	return s
}

type capped struct {
	buf bytes.Buffer
}

func (c *capped) Write(p []byte) (int, error) {
	if room := maxOutput - c.buf.Len(); room > 0 {
		if len(p) > room {
			c.buf.Write(p[:room])
		} else {
			c.buf.Write(p)
		}
	}
	return len(p), nil
}

func run(ctx context.Context, dir string, argv []string, stdin string, timeout time.Duration, compiling bool) Result {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb capped
	cmd.Stdout, cmd.Stderr = &out, &errb
	cmd.Env = sandboxEnv(dir)
	sandbox(cmd, compiling)
	cmd.WaitDelay = time.Second

	start := time.Now()
	err := cmd.Run()
	res := Result{Stdout: out.buf.String(), Stderr: errb.buf.String(), TimeMs: time.Since(start).Milliseconds()}
	if ctx.Err() == context.DeadlineExceeded {
		res.TimedOut = true
		res.ExitCode = -1
		return res
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		res.ExitCode = ee.ExitCode()
		// Killed by the CPU-time rlimit (prlimit) rather than the wall clock.
		if res.ExitCode == -1 && time.Since(start) > timeout*8/10 {
			res.TimedOut = true
		}
	} else if err != nil {
		res.ExitCode = -1
		res.Stderr += err.Error()
	}
	return res
}

func sandboxEnv(dir string) []string {
	env := []string{
		"HOME=" + dir,
		"TMPDIR=" + dir,
		"LANG=C.UTF-8",
		"GOCACHE=" + goCache(),
		"GOPATH=" + filepath.Join(dir, "gopath"),
		"GO111MODULE=off",
		"CGO_ENABLED=0",
		"PYTHONDONTWRITEBYTECODE=1",
	}
	// Keep only PATH-like variables from the parent; never leak secrets.
	for _, k := range []string{"PATH", "SystemRoot", "SYSTEMROOT", "TEMP", "TMP", "JAVA_HOME", "GOROOT"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	return env
}

func goCache() string {
	d := filepath.Join(os.TempDir(), "lms-gocache")
	os.MkdirAll(d, 0o777)
	os.Chmod(d, 0o777)
	return d
}
