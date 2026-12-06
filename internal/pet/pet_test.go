package pet

import (
	"bytes"
	"strings"
	"testing"

	"github.com/NerdKorone/magpie/internal/ui"
)

func TestLevelAndTier(t *testing.T) {
	if got := Level(0); got != 1 {
		t.Fatalf("Level(0) = %d, want 1", got)
	}
	if Level(300) <= Level(30) {
		t.Fatal("level must grow with shine")
	}
	cases := []struct{ level, want int }{{1, 1}, {3, 1}, {4, 2}, {8, 2}, {9, 3}, {40, 3}}
	for _, c := range cases {
		if got := Tier(c.level); got != c.want {
			t.Errorf("Tier(%d) = %d, want %d", c.level, got, c.want)
		}
	}
}

func TestRenderAlwaysDrawsTheBird(t *testing.T) {
	for _, s := range []State{{}, {Shine: 40, Entries: 3, Stamp: true}, {Shine: 900, Entries: 90, Stamp: true}} {
		var buf bytes.Buffer
		Render(ui.Painter{}, &buf, s)
		out := buf.String()
		if !strings.Contains(out, "Swee") {
			t.Fatalf("output has no bird: %q", out)
		}
		if !strings.Contains(out, "(o o)") {
			t.Fatalf("output has no face: %q", out)
		}
		if strings.Contains(out, "\x1b[") {
			t.Fatalf("plain painter emitted escapes: %q", out)
		}
	}
}

func TestCommentChangesWithState(t *testing.T) {
	empty := Comment(State{})
	quiet := Comment(State{Entries: 2})
	busy := Comment(State{Entries: 2, Stamp: true})
	if empty == quiet || quiet == busy || empty == busy {
		t.Fatalf("comments should differ: %q / %q / %q", empty, quiet, busy)
	}
}
