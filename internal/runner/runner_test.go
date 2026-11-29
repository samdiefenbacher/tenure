package runner

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// Echo programs that read one line of stdin and print "hello <line>".
var echo = map[string]string{
	"python":     "name = input()\nprint('hello', name)\n",
	"javascript": "const s = require('fs').readFileSync(0, 'utf8').trim();\nconsole.log('hello ' + s);\n",
	"go":         "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar s string\n\tfmt.Scan(&s)\n\tfmt.Println(\"hello\", s)\n}\n",
	"cpp":        "#include <iostream>\n#include <string>\nint main() { std::string s; std::cin >> s; std::cout << \"hello \" << s << std::endl; }\n",
	"java":       "import java.util.Scanner;\npublic class Main {\n  public static void main(String[] a) {\n    Scanner sc = new Scanner(System.in);\n    System.out.println(\"hello \" + sc.next());\n  }\n}\n",
}

func requireLang(t *testing.T, lang string) {
	t.Helper()
	if !Languages()[lang] {
		if os.Getenv("CI") != "" {
			t.Fatalf("%s toolchain missing in CI", lang)
		}
		t.Skipf("%s toolchain not installed", lang)
	}
}

func TestEveryLanguageRunsAndPassesTests(t *testing.T) {
	for lang, code := range echo {
		t.Run(lang, func(t *testing.T) {
			requireLang(t, lang)
			ctx := context.Background()

			// Free run with custom stdin.
			rep, err := Execute(ctx, lang, code, "world\n", nil)
			if err != nil {
				t.Fatal(err)
			}
			if rep.CompileError != "" {
				t.Fatalf("compile error: %s", rep.CompileError)
			}
			if got := strings.TrimSpace(rep.Run.Stdout); got != "hello world" || rep.Run.ExitCode != 0 {
				t.Fatalf("run = %q (exit %d, stderr %q)", got, rep.Run.ExitCode, rep.Run.Stderr)
			}

			// Graded run: visible pass, hidden pass, and one wrong expectation.
			tests := []Test{
				{Input: "a\n", Output: "hello a"},
				{Input: "bob\n", Output: "hello   bob  \n", Hidden: true}, // whitespace is normalized
				{Input: "c\n", Output: "goodbye c"},
			}
			rep, err = Execute(ctx, lang, code, "", tests)
			if err != nil {
				t.Fatal(err)
			}
			if rep.Total != 3 || rep.Passed != 2 {
				t.Fatalf("passed %d/%d: %+v", rep.Passed, rep.Total, rep.Cases)
			}
			if !rep.Cases[0].Passed || !rep.Cases[1].Passed || rep.Cases[2].Passed {
				t.Fatalf("wrong per-case results: %+v", rep.Cases)
			}
			// Hidden cases never echo their input or expected output back.
			if h := rep.Cases[1]; h.Input != "" || h.Expected != "" || h.Actual != "" {
				t.Fatalf("hidden case leaked details: %+v", h)
			}
		})
	}
}

func TestCompileErrorsAreReported(t *testing.T) {
	for lang, code := range map[string]string{
		"cpp":  "int main() { this is not c++ }",
		"go":   "package main\nfunc main() { undefinedThing() }\n",
		"java": "public class Main { public static void main(String[] a) { int x = ; } }",
	} {
		t.Run(lang, func(t *testing.T) {
			requireLang(t, lang)
			rep, err := Execute(context.Background(), lang, code, "", []Test{{Input: "", Output: "x"}})
			if err != nil {
				t.Fatal(err)
			}
			if rep.CompileError == "" || rep.Passed != 0 || rep.Total != 1 {
				t.Fatalf("expected a compile error, got %+v", rep)
			}
		})
	}
}

func TestRuntimeErrorFailsTheCase(t *testing.T) {
	requireLang(t, "python")
	rep, err := Execute(context.Background(), "python", "raise ValueError('boom')\n", "", []Test{{Output: ""}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Passed != 0 || rep.Cases[0].ExitCode == 0 || !strings.Contains(rep.Cases[0].Stderr, "boom") {
		t.Fatalf("runtime error not surfaced: %+v", rep.Cases[0])
	}
}

func TestInfiniteLoopTimesOut(t *testing.T) {
	requireLang(t, "python")
	if testing.Short() {
		t.Skip("slow")
	}
	start := time.Now()
	rep, err := Execute(context.Background(), "python", "while True:\n    pass\n", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Run.TimedOut {
		t.Fatalf("expected a timeout, got %+v", rep.Run)
	}
	if d := time.Since(start); d > runTimeout+5*time.Second {
		t.Fatalf("timeout took %s", d)
	}
}

// Submitted code must not see the server's secrets.
func TestEnvironmentIsScrubbed(t *testing.T) {
	requireLang(t, "python")
	t.Setenv("ANTHROPIC_API_KEY", "ci-canary-secret")
	t.Setenv("DATABASE_URL", "postgres://canary")
	rep, err := Execute(context.Background(), "python", "import os\nprint(sorted(os.environ.items()))\n", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rep.Run.Stdout, "canary") {
		t.Fatalf("secret leaked into the sandbox: %s", rep.Run.Stdout)
	}
}

func TestRejectsBadInput(t *testing.T) {
	if _, err := Execute(context.Background(), "cobol", "x", "", nil); err == nil {
		t.Fatal("expected unsupported-language error")
	}
	if _, err := Execute(context.Background(), "python", strings.Repeat("x", 200_001), "", nil); err == nil {
		t.Fatal("expected code-too-large error")
	}
}

func TestNormalize(t *testing.T) {
	cases := map[[2]string]bool{
		{"1 2 3", "1  2\t3"}: true,
		{"a\r\nb\n", "a\nb"}: true,
		{" x \n\n", "x"}:     true,
		{"a\nb", "a b"}:      false,
		{"10", "1 0"}:        false,
	}
	for in, want := range cases {
		if got := normalize(in[0]) == normalize(in[1]); got != want {
			t.Errorf("normalize(%q) == normalize(%q): got %v want %v", in[0], in[1], got, want)
		}
	}
}
