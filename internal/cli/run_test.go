package cli

import (
	"strings"
	"testing"

	"github.com/NerdKorone/magpie/internal/hoard"
)

// seedHoard adds exactly one entry and returns its id.
func seedHoard(t *testing.T, cmd, label string) string {
	t.Helper()
	t.Setenv("MAGPIE_HOME", t.TempDir())
	if out, errOut, code := run(t, "", "add", cmd, "-l", label); code != 0 {
		t.Fatalf("seeding the hoard failed: exit %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	h, err := hoard.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(h.Entries) != 1 {
		t.Fatalf("expected one seeded entry, got %d", len(h.Entries))
	}
	return h.Entries[0].ID
}

// counters reads uses/runs back from the hoard file on disk, which is what the
// next command invocation would see.
func counters(t *testing.T, id string) (uses, runs int) {
	t.Helper()
	h, err := hoard.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	e, err := h.Resolve(id)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", id, err)
	}
	return e.Uses, e.Runs
}

func TestRunWithYesExecutesAndCounts(t *testing.T) {
	id := seedHoard(t, "echo run-ok", "say run ok")

	out, errOut, code := run(t, "", "run", id, "-y")
	if code != 0 {
		t.Fatalf("run exited %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	if !strings.Contains(out, "run-ok") {
		t.Fatalf("child output was not captured: %q", out)
	}
	if strings.Contains(out, "press Enter") {
		t.Fatalf("-y should not prompt: %q", out)
	}

	uses, runs := counters(t, id)
	if uses != 1 || runs != 1 {
		t.Fatalf("uses/runs = %d/%d after one run, want 1/1", uses, runs)
	}
}

func TestRunPromptsThenExecutesOnEnter(t *testing.T) {
	id := seedHoard(t, "echo interactive-ok", "say interactive ok")

	out, errOut, code := run(t, "\n", "run", id)
	if code != 0 {
		t.Fatalf("run exited %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	if !strings.Contains(out, "press Enter") {
		t.Fatalf("no confirmation prompt was shown: %q", out)
	}
	// The prompt echoes the command, so the marker appears twice only when the
	// child actually ran.
	if got := strings.Count(out, "interactive-ok"); got < 2 {
		t.Fatalf("child did not run after Enter (marker seen %d times): %q", got, out)
	}

	uses, runs := counters(t, id)
	if uses != 1 || runs != 1 {
		t.Fatalf("uses/runs = %d/%d after confirming, want 1/1", uses, runs)
	}
}

func TestRunCancelKeepsCounters(t *testing.T) {
	id := seedHoard(t, "echo should-not-run", "never runs")

	out, errOut, code := run(t, "n\n", "run", id)
	if code != 1 {
		t.Fatalf("cancelling should exit 1, got %d", code)
	}
	if !strings.Contains(errOut, "cancelled") {
		t.Fatalf("no cancellation message: %q", errOut)
	}
	// Nothing may follow the prompt: if the child had run, its output would.
	if !strings.HasSuffix(strings.TrimSpace(out), "cancel:") {
		t.Fatalf("the command ran despite being cancelled: %q", out)
	}

	uses, runs := counters(t, id)
	if uses != 0 || runs != 0 {
		t.Fatalf("a cancelled run counted uses/runs = %d/%d, want 0/0", uses, runs)
	}
}

func TestRunReportsChildFailure(t *testing.T) {
	id := seedHoard(t, "exit 3", "fail on purpose")

	out, errOut, code := run(t, "", "run", id, "-y")
	if code != 1 {
		t.Fatalf("a failing child should exit 1, got %d (stdout: %s)", code, out)
	}
	if !strings.Contains(errOut, "status 3") {
		t.Fatalf("the child's exit status is not reported: %q", errOut)
	}
	if !strings.Contains(errOut, "why:") || !strings.Contains(errOut, "fix:") {
		t.Fatalf("the failure message lacks why/fix lines: %q", errOut)
	}

	// The attempt happened, so it is recorded even though the child failed.
	uses, runs := counters(t, id)
	if uses != 1 || runs != 1 {
		t.Fatalf("uses/runs = %d/%d after a failed run, want 1/1", uses, runs)
	}
}

func TestRunRejectsUnknownReference(t *testing.T) {
	seedHoard(t, "echo hi", "something else")

	_, errOut, code := run(t, "", "run", "definitely-not-in-the-hoard", "-y")
	if code != 1 {
		t.Fatalf("an unknown reference should exit 1, got %d", code)
	}
	if !strings.Contains(errOut, "nothing in the hoard matches") {
		t.Fatalf("unexpected error text: %q", errOut)
	}
}

func TestRunRequiresAnEntry(t *testing.T) {
	t.Setenv("MAGPIE_HOME", t.TempDir())

	_, errOut, code := run(t, "", "run")
	if code != 1 {
		t.Fatalf("running with no entry should exit 1, got %d", code)
	}
	if !strings.Contains(errOut, "nothing to run") {
		t.Fatalf("unexpected error text: %q", errOut)
	}
}
