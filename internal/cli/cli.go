package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/NerdKorone/magpie/internal/hoard"
	"github.com/NerdKorone/magpie/internal/pet"
	"github.com/NerdKorone/magpie/internal/ui"
)

// Version is printed by "mp version" and in the help banner.
const Version = "0.1.0"

type app struct {
	out  io.Writer
	errw io.Writer
	in   io.Reader
	p    ui.Painter
	h    *hoard.Hoard
}

// Run is the whole program: it returns the process exit code.
func Run(args []string, stdout, stderr io.Writer, stdin io.Reader) int {
	a := &app{out: stdout, errw: stderr, in: stdin, p: ui.NewPainter(stdout)}
	if len(args) == 0 {
		return a.dashboard()
	}
	return a.dispatch(args)
}

func (a *app) dispatch(args []string) int {
	verb, rest := normalize(args[0]), args[1:]
	switch verb {
	case "add", "a":
		return a.cmdAdd(rest)
	case "find", "f", "search":
		return a.cmdFind(rest)
	case "ls", "list", "l":
		return a.cmdList(rest)
	case "show", "cat":
		return a.cmdShow(rest)
	case "copy", "cp", "yank":
		return a.cmdCopy(rest)
	case "run", "r":
		return a.cmdRun(rest)
	case "rm", "remove", "del":
		return a.cmdRemove(rest)
	case "pin", "unpin":
		return a.cmdPin(rest)
	case "pick", "roll":
		return a.cmdPick(rest)
	case "shine", "top":
		return a.cmdShine(rest)
	case "stats":
		return a.cmdStats(rest)
	case "pet":
		return a.cmdPet(rest)
	case "export":
		return a.cmdExport(rest)
	case "import":
		return a.cmdImport(rest)
	case "doctor":
		return a.cmdDoctor(rest)
	case "completion":
		return a.cmdCompletion(rest)
	case "version", "v":
		fmt.Fprintf(a.out, "magpie %s\n", Version)
		return 0
	case "help", "h":
		return a.help(rest)
	default:
		return a.unknown(args[0])
	}
}

func normalize(s string) string {
	return strings.TrimLeft(strings.ToLower(strings.TrimSpace(s)), "-")
}

var commandNames = []string{
	"add", "find", "ls", "show", "copy", "run", "rm", "pin", "pick",
	"shine", "stats", "pet", "export", "import", "doctor", "completion",
	"version", "help",
}

func (a *app) unknown(name string) int {
	best, bestDist := "", 99
	for _, c := range commandNames {
		if d := distance(strings.ToLower(name), c); d < bestDist {
			best, bestDist = c, d
		}
	}
	hints := []string{`fix: "mp help" lists every command`}
	if bestDist <= 3 && best != "" {
		hints = append([]string{"did you mean \"mp " + best + "\"?"}, hints...)
	}
	return a.fail("unknown command \""+name+"\"", hints...)
}

// fail prints an error the way the rest of the tool talks: what broke, then
// why and how to fix it.
func (a *app) fail(msg string, hints ...string) int {
	fmt.Fprintln(a.errw, a.p.Red("magpie:")+" "+msg)
	for _, h := range hints {
		fmt.Fprintln(a.errw, "  "+a.p.Dim(h))
	}
	return 1
}

func (a *app) store() (*hoard.Hoard, bool) {
	if a.h != nil {
		return a.h, true
	}
	h, err := hoard.Load()
	if err != nil {
		a.fail("cannot read the hoard file",
			"why: "+err.Error(),
			"fix: run \"mp doctor\" to inspect it, or move it aside and start fresh")
		return nil, false
	}
	a.h = h
	return h, true
}

func (a *app) save() bool {
	if err := a.h.Save(); err != nil {
		a.fail("cannot save the hoard",
			"why: "+err.Error(),
			"fix: check the folder is writable, or point MAGPIE_HOME somewhere else")
		return false
	}
	return true
}

func (a *app) resolve(ref string) (hoard.Entry, bool) {
	e, err := a.h.Resolve(ref)
	if err == nil {
		return e, true
	}

	var amb *hoard.AmbiguousError
	switch {
	case errors.As(err, &amb):
		a.fail("that reference is not specific enough",
			"why: "+amb.Error(),
			"fix: use a longer id, for example \""+amb.Candidates[0].ID+"\"")
		for i, c := range amb.Candidates {
			if i == 5 {
				fmt.Fprintln(a.errw, "     "+a.p.Dim("..."))
				break
			}
			fmt.Fprintf(a.errw, "     %s  %s\n", a.p.Cyan(c.ID), truncate(firstLine(c.Cmd), 60))
		}
	case errors.Is(err, hoard.ErrNotFound):
		a.fail("nothing in the hoard matches \""+ref+"\"",
			"fix: hoard it with: mp add \""+ref+"\"",
			"fix: or see everything with: mp ls")
	default:
		a.fail("cannot resolve that reference", "why: "+err.Error())
	}
	return hoard.Entry{}, false
}

func (a *app) dashboard() int {
	h, ok := a.store()
	if !ok {
		return 1
	}
	entries := h.All()
	pet.Render(a.p, a.out, pet.State{
		Shine:   h.TotalShine(),
		Entries: len(entries),
		Stamp:   h.ActiveToday(),
	})

	fmt.Fprintf(a.out, "\n  %s %s\n",
		a.p.Bold(fmt.Sprintf("%d", len(entries))),
		plural(len(entries), "shiny thing", "shiny things"))

	ranked := h.Find("", 0)
	sort.SliceStable(ranked, func(i, j int) bool {
		return ranked[i].Entry.Shine() > ranked[j].Entry.Shine()
	})
	if len(ranked) > 0 && ranked[0].Entry.Shine() > 0 {
		fmt.Fprintf(a.out, "\n  %s\n", a.p.Dim("shiniest"))
		for i, m := range ranked {
			if i == 3 {
				break
			}
			fmt.Fprintf(a.out, "   %s  %s  %s\n",
				a.p.Cyan(m.Entry.ID),
				truncate(firstLine(m.Entry.Cmd), 54),
				a.p.Dim(fmt.Sprintf("*%d", m.Entry.Shine())))
		}
	}

	fmt.Fprintf(a.out, "\n  %s\n", a.p.Dim("mp add \"cmd\" -l \"label\"  ·  mp find <words>  ·  mp help"))
	return 0
}

func (a *app) printEntry(e hoard.Entry) {
	flags := ""
	if e.Pinned {
		flags = "  " + a.p.Yellow("pinned")
	}
	fmt.Fprintf(a.out, "  %s%s  %s%s\n", pet.Sparkle(a.p, e.Shine()), a.p.Cyan(e.ID), a.p.Bold(e.Title()), flags)
	fmt.Fprintf(a.out, "         %s\n", a.p.Green(commandBlock(e.Cmd)))

	var meta []string
	if s := e.Shine(); s > 0 {
		meta = append(meta, fmt.Sprintf("*%d", s))
	}
	switch {
	case e.Runs > 0:
		meta = append(meta, fmt.Sprintf("%d %s", e.Runs, plural(e.Runs, "run", "runs")))
	case e.Uses > 0:
		meta = append(meta, fmt.Sprintf("%d %s", e.Uses, plural(e.Uses, "copy", "copies")))
	}
	if len(e.Tags) > 0 {
		meta = append(meta, strings.Join(e.Tags, ", "))
	}
	if e.Dir != "" {
		meta = append(meta, shortDir(e.Dir))
	}
	if !e.LastUsed.IsZero() {
		meta = append(meta, "used "+ago(e.LastUsed))
	} else {
		meta = append(meta, "added "+ago(e.Created))
	}
	fmt.Fprintf(a.out, "         %s\n", a.p.Dim(strings.Join(meta, " · ")))
}

func (a *app) printJSON(matches []hoard.Match) int {
	type row struct {
		ID       string   `json:"id"`
		Label    string   `json:"label,omitempty"`
		Cmd      string   `json:"cmd"`
		Tags     []string `json:"tags,omitempty"`
		Dir      string   `json:"dir,omitempty"`
		Pinned   bool     `json:"pinned,omitempty"`
		Shine    int      `json:"shine"`
		Uses     int      `json:"uses"`
		Runs     int      `json:"runs"`
		Created  string   `json:"created,omitempty"`
		LastUsed string   `json:"last_used,omitempty"`
	}
	rows := make([]row, 0, len(matches))
	for _, m := range matches {
		e := m.Entry
		r := row{
			ID: e.ID, Label: e.Label, Cmd: e.Cmd, Tags: e.Tags, Dir: e.Dir,
			Pinned: e.Pinned, Shine: e.Shine(), Uses: e.Uses, Runs: e.Runs,
		}
		if !e.Created.IsZero() {
			r.Created = e.Created.Format(time.RFC3339)
		}
		if !e.LastUsed.IsZero() {
			r.LastUsed = e.LastUsed.Format(time.RFC3339)
		}
		rows = append(rows, r)
	}
	enc := json.NewEncoder(a.out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rows); err != nil {
		return a.fail("cannot write JSON", "why: "+err.Error())
	}
	return 0
}

func (a *app) mark() string {
	if a.p.Enabled {
		return a.p.Green("+")
	}
	return "+"
}

func (a *app) help(args []string) int {
	if len(args) > 0 {
		if text, ok := commandHelp[normalize(args[0])]; ok {
			fmt.Fprintln(a.out, strings.TrimSpace(text))
			return 0
		}
	}
	fmt.Fprint(a.out, strings.TrimSpace(mainHelp)+"\n")
	return 0
}

// --- small helpers -------------------------------------------------------

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

func commandBlock(cmd string) string {
	lines := strings.Split(strings.TrimRight(cmd, "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, "\n         ")
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max || max < 2 {
		return s
	}
	return string(r[:max-1]) + "~"
}

func shortDir(dir string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if rel, err := filepath.Rel(home, dir); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			return "~/" + filepath.ToSlash(rel)
		}
	}
	parts := strings.Split(filepath.ToSlash(dir), "/")
	if len(parts) > 2 {
		return ".../" + strings.Join(parts[len(parts)-2:], "/")
	}
	return dir
}

func ago(when time.Time) string {
	d := time.Since(when)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return when.Local().Format("2006-01-02")
	}
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit && exp < 4; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTP"[exp])
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// distance is plain Levenshtein distance, used only for "did you mean".
func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	curr := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		curr[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			curr[j] = minOf(prev[j]+1, curr[j-1]+1, prev[j-1]+cost)
		}
		prev, curr = curr, prev
	}
	return prev[len(rb)]
}

func minOf(values ...int) int {
	m := values[0]
	for _, v := range values[1:] {
		if v < m {
			m = v
		}
	}
	return m
}
