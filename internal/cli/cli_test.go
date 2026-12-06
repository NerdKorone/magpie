package cli

import (
	"bytes"
	"strings"
	"testing"
)

func run(t *testing.T, stdin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Run(args, &out, &errOut, strings.NewReader(stdin))
	return out.String(), errOut.String(), code
}

func TestAddThenFindJSON(t *testing.T) {
	t.Setenv("MAGPIE_HOME", t.TempDir())

	out, errOut, code := run(t, "", "add", "make", "test", "-l", "run the test suite", "-t", "go,ci")
	if code != 0 {
		t.Fatalf("add exited %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	if !strings.Contains(out, "run the test suite") {
		t.Fatalf("add output does not mention the label: %s", out)
	}

	out, errOut, code = run(t, "", "find", "suite", "--json")
	if code != 0 {
		t.Fatalf("find exited %d: %s %s", code, out, errOut)
	}
	if !strings.Contains(out, `"cmd": "make test"`) {
		t.Fatalf("find JSON missing the command: %s", out)
	}
	if !strings.Contains(out, `"tags"`) {
		t.Fatalf("find JSON missing tags: %s", out)
	}
}

func TestAddFromStdin(t *testing.T) {
	t.Setenv("MAGPIE_HOME", t.TempDir())

	out, errOut, code := run(t, "printf 'a\\nb\\n'\n", "add", "-", "-l", "multi line")
	if code != 0 {
		t.Fatalf("add - exited %d: %s %s", code, out, errOut)
	}
	out, _, _ = run(t, "", "ls", "--json")
	if !strings.Contains(out, `"cmd": "printf 'a\\nb\\n'"`) {
		t.Fatalf("stdin command not stored as given: %s", out)
	}
}

func TestAddWithoutCommandExplains(t *testing.T) {
	t.Setenv("MAGPIE_HOME", t.TempDir())

	_, errOut, code := run(t, "", "add")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "fix:") || !strings.Contains(errOut, "why:") {
		t.Fatalf("error message lacks why/fix lines: %s", errOut)
	}
}

func TestUnknownCommandSuggestsClosest(t *testing.T) {
	t.Setenv("MAGPIE_HOME", t.TempDir())

	_, errOut, code := run(t, "", "fnd", "x")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "find") {
		t.Fatalf("no suggestion offered: %s", errOut)
	}
}

func TestCopyPrintAndRemove(t *testing.T) {
	t.Setenv("MAGPIE_HOME", t.TempDir())

	out, _, code := run(t, "", "add", "git switch -", "-l", "back to the last branch")
	if code != 0 {
		t.Fatalf("add failed: %s", out)
	}

	out, errOut, code := run(t, "", "copy", "back", "-p")
	if code != 0 {
		t.Fatalf("copy -p failed: %s %s", out, errOut)
	}
	if strings.TrimSpace(out) != "git switch -" {
		t.Fatalf("copy -p printed %q", out)
	}

	if out, errOut, code = run(t, "", "rm", "back"); code != 0 {
		t.Fatalf("rm failed: %s %s", out, errOut)
	}
	if out, _, _ = run(t, "", "ls", "--json"); strings.Contains(out, "git switch -") {
		t.Fatalf("entry survived rm: %s", out)
	}
}

func TestDashboardOnEmptyHoard(t *testing.T) {
	t.Setenv("MAGPIE_HOME", t.TempDir())

	out, errOut, code := run(t, "")
	if code != 0 {
		t.Fatalf("dashboard exited %d: %s %s", code, out, errOut)
	}
	if !strings.Contains(out, "Swee") || !strings.Contains(out, "0 shiny things") {
		t.Fatalf("dashboard output unexpected: %s", out)
	}
}
