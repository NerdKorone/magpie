package hoard

import (
	"errors"
	"testing"
)

func tempHoard(t *testing.T) *Hoard {
	t.Helper()
	t.Setenv("MAGPIE_HOME", t.TempDir())
	h, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return h
}

func TestAddSaveLoadRoundTrip(t *testing.T) {
	h := tempHoard(t)
	e, err := h.Add(`git reset --hard HEAD@{1}`, "undo last reset", []string{"Git", "undo", " git "}, "")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if len(e.ID) != 4 {
		t.Fatalf("id %q should be four characters", e.ID)
	}
	if err := h.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	reloaded, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(reloaded.Entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(reloaded.Entries))
	}
	got := reloaded.Entries[0]
	if got.Cmd != e.Cmd || got.Label != e.Label {
		t.Fatalf("round trip changed the entry: %+v", got)
	}
	if len(got.Tags) != 2 || got.Tags[0] != "git" || got.Tags[1] != "undo" {
		t.Fatalf("tags not normalised: %v", got.Tags)
	}
}

func TestAddRejectsEmptyCommand(t *testing.T) {
	h := tempHoard(t)
	if _, err := h.Add("   ", "", nil, ""); err == nil {
		t.Fatal("expected an error for an empty command")
	}
}

func TestResolveByPrefixAndSearch(t *testing.T) {
	h := tempHoard(t)
	e, err := h.Add("git push --force-with-lease", "safe force push", []string{"git"}, "")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if got, err := h.Resolve(e.ID[:2]); err != nil || got.ID != e.ID {
		t.Fatalf("prefix resolve: %v, %v", got, err)
	}
	if got, err := h.Resolve("lease"); err != nil || got.ID != e.ID {
		t.Fatalf("search resolve: %v, %v", got, err)
	}
	if _, err := h.Resolve("zzzz"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestResolveAmbiguous(t *testing.T) {
	h := tempHoard(t)
	if _, err := h.Add("git push", "push", nil, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Add("git push --tags", "push tags", nil, ""); err != nil {
		t.Fatal(err)
	}

	_, err := h.Resolve("push")
	var amb *AmbiguousError
	if !errors.As(err, &amb) {
		t.Fatalf("want AmbiguousError, got %v", err)
	}
	if len(amb.Candidates) != 2 {
		t.Fatalf("got %d candidates, want 2", len(amb.Candidates))
	}
}

func TestTouchAndShine(t *testing.T) {
	h := tempHoard(t)
	e, _ := h.Add("make test", "tests", nil, "")
	if e.Shine() != 0 {
		t.Fatalf("a new entry should have no shine, got %d", e.Shine())
	}
	h.Touch(e.ID, false)
	h.Touch(e.ID, true)
	h.Touch(e.ID, true)

	got, err := h.Resolve(e.ID)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.Uses != 3 || got.Runs != 2 {
		t.Fatalf("uses/runs = %d/%d, want 3/2", got.Uses, got.Runs)
	}
	if got.Shine() != 13 {
		t.Fatalf("shine = %d, want 13", got.Shine())
	}
}

func TestMergeSkipsDuplicates(t *testing.T) {
	h := tempHoard(t)
	if _, err := h.Add("docker compose up -d", "start services", nil, ""); err != nil {
		t.Fatal(err)
	}
	incoming := &Hoard{Entries: []Entry{
		{Cmd: "docker compose up -d", Label: "start services"},
		{Cmd: "docker compose down", Label: "stop services"},
	}}
	added, skipped := h.Merge(incoming)
	if added != 1 || skipped != 1 {
		t.Fatalf("added/skipped = %d/%d, want 1/1", added, skipped)
	}
	if h.Entries[1].ID == "" {
		t.Fatal("merged entry has no id")
	}
}

func TestActiveToday(t *testing.T) {
	h := tempHoard(t)
	if h.ActiveToday() {
		t.Fatal("an empty hoard cannot be active today")
	}
	if _, err := h.Add("echo hi", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	if !h.ActiveToday() {
		t.Fatal("a fresh entry should count as active today")
	}
}
