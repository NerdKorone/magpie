// Package pet draws Swee, the magpie. She is made of ASCII, never blocks a
// command, and gets shinier as the hoard is used.
package pet

import (
	"fmt"
	"io"
	"strings"

	"github.com/NerdKorone/magpie/internal/ui"
)

// State is everything the drawing needs.
type State struct {
	Shine   int
	Entries int
	Stamp   bool // something was hoarded or used today
}

// Level grows with shine. It is deliberately slow so the first few finds matter.
func Level(shine int) int {
	lvl := 1 + shine/30
	if lvl > 99 {
		lvl = 99
	}
	return lvl
}

// Tier chooses the artwork: 1 fledgling, 2 collector, 3 glittering.
func Tier(level int) int {
	switch {
	case level >= 9:
		return 3
	case level >= 4:
		return 2
	default:
		return 1
	}
}

// TierName is the word shown next to the level.
func TierName(tier int) string {
	switch tier {
	case 3:
		return "glittering"
	case 2:
		return "collector"
	default:
		return "fledgling"
	}
}

var art = map[int][]string{
	1: {
		`   ,^.`,
		`  (o o)___`,
		`   \,__,  \____`,
		`     '--'--'`,
	},
	2: {
		`   ,^.       .`,
		`  (o o)___`,
		`   \,__,  \____`,
		`     '--'--'`,
	},
	3: {
		`   ,^.    *    .`,
		`  (o o)___   *`,
		`   \,__,  \____`,
		`     '--'--'      .`,
	},
}

// Render draws the bird and one line about her.
func Render(p ui.Painter, w io.Writer, s State) {
	lvl := Level(s.Shine)
	tier := Tier(lvl)

	for _, line := range art[tier] {
		line = strings.ReplaceAll(line, "*", p.Yellow("*"))
		line = strings.ReplaceAll(line, "(o o)", "("+p.Cyan("o o")+")")
		fmt.Fprintln(w, p.Gray(line))
	}

	fmt.Fprintf(w, "  %s %s %s level %d %s %s\n",
		p.Magenta("Swee"), p.Dim("the magpie"), p.Dim("·"), lvl, p.Dim("·"), p.Bold(TierName(tier)))
	fmt.Fprintf(w, "  %s\n", p.Dim(Comment(s)))
}

// Comment is the bird's one line of opinion.
func Comment(s State) string {
	switch {
	case s.Entries == 0:
		return "the nest is empty. hoard something with: mp add"
	case !s.Stamp:
		return "nothing shiny today. even magpies nap."
	case s.Entries >= 50:
		return "a very respectable hoard. she is pleased."
	default:
		return "shiny. keep going."
	}
}

// Sparkle is the small in-line marker used in lists.
func Sparkle(p ui.Painter, shine int) string {
	switch {
	case shine >= 30:
		return p.Yellow("*")
	case shine >= 9:
		return p.Yellow("+")
	case shine > 0:
		return p.Dim(".")
	default:
		return p.Gray(" ")
	}
}
