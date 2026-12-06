package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/NerdKorone/magpie/internal/clip"
	"github.com/NerdKorone/magpie/internal/hoard"
	"github.com/NerdKorone/magpie/internal/pet"
)

func (a *app) cmdAdd(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}

	var label, dir string
	var tags []string
	global, readStdin := false, false
	var words []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-l" || arg == "--label":
			i++
			if i >= len(args) {
				return a.fail("-l needs a value", `fix: mp add "cmd" -l "what it does"`)
			}
			label = args[i]
		case strings.HasPrefix(arg, "--label="):
			label = strings.TrimPrefix(arg, "--label=")
		case arg == "-t" || arg == "--tag" || arg == "--tags":
			i++
			if i >= len(args) {
				return a.fail("-t needs a value", `fix: mp add "cmd" -t git,undo`)
			}
			tags = append(tags, args[i])
		case strings.HasPrefix(arg, "--tag="):
			tags = append(tags, strings.TrimPrefix(arg, "--tag="))
		case strings.HasPrefix(arg, "--tags="):
			tags = append(tags, strings.TrimPrefix(arg, "--tags="))
		case arg == "-g" || arg == "--global":
			global = true
		case arg == "-d" || arg == "--dir":
			i++
			if i >= len(args) {
				return a.fail("-d needs a value", `fix: mp add "cmd" -d ./project`)
			}
			dir = args[i]
		case arg == "-":
			readStdin = true
		case arg == "-h" || arg == "--help":
			return a.help([]string{"add"})
		default:
			words = append(words, arg)
		}
	}

	cmd := strings.TrimSpace(strings.Join(words, " "))
	if readStdin {
		data, err := io.ReadAll(a.in)
		if err != nil {
			return a.fail("cannot read standard input", "why: "+err.Error())
		}
		cmd = strings.TrimSpace(string(data))
	}
	if cmd == "" {
		return a.fail("nothing to hoard",
			"why: no command was given",
			`fix: mp add "git reset --hard HEAD@{1}" -l "undo last reset"`,
			`fix: or pipe it: cat setup.sh | mp add - -l "that setup script"`)
	}
	if dir == "" && !global {
		if cwd, err := os.Getwd(); err == nil {
			dir = cwd
		}
	}

	e, err := h.Add(cmd, label, tags, dir)
	if err != nil {
		return a.fail("cannot add that entry", "why: "+err.Error())
	}
	if !a.save() {
		return 1
	}

	fmt.Fprintf(a.out, "%s %s  %s\n", a.mark(), a.p.Cyan(e.ID), a.p.Bold(e.Title()))
	fmt.Fprintf(a.out, "   %s\n", a.p.Green(commandBlock(e.Cmd)))
	if len(e.Tags) > 0 {
		fmt.Fprintf(a.out, "   %s\n", a.p.Dim("tags: "+strings.Join(e.Tags, ", ")))
	}
	return 0
}

func (a *app) cmdFind(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}

	limit, asJSON := 10, false
	var words []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-n" || arg == "--limit":
			i++
			if i >= len(args) {
				return a.fail("-n needs a value", `fix: mp find words -n 5`)
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 0 {
				return a.fail("-n needs a non-negative number, got \""+args[i]+"\"", `fix: mp find words -n 5`)
			}
			limit = n
		case strings.HasPrefix(arg, "--limit="):
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "--limit="))
			if err != nil || n < 0 {
				return a.fail("--limit needs a non-negative number", `fix: mp find words --limit=5`)
			}
			limit = n
		case arg == "-a" || arg == "--all":
			limit = 0
		case arg == "--json":
			asJSON = true
		case arg == "-h" || arg == "--help":
			return a.help([]string{"find"})
		default:
			if strings.HasPrefix(arg, "-") && len(arg) > 1 {
				return a.fail("unknown option \""+arg+"\"", `fix: mp find <words> [-n N] [--json]`)
			}
			words = append(words, arg)
		}
	}

	query := strings.Join(words, " ")
	matches := h.Find(query, limit)

	if asJSON {
		return a.printJSON(matches)
	}
	if len(matches) == 0 {
		if query == "" {
			return a.fail("the hoard is empty",
				`fix: mp add "the command you keep retyping" -l "why it matters"`)
		}
		fmt.Fprintf(a.out, "  nothing matches %s\n", a.p.Bold(query))
		fmt.Fprintf(a.out, "  %s\n", a.p.Dim(`hoard it with: mp add "`+query+`"`))
		return 0
	}

	for _, m := range matches {
		a.printEntry(m.Entry)
	}
	fmt.Fprintf(a.out, "\n  %s\n", a.p.Dim(fmt.Sprintf("%d of %d · mp copy <id> to use one",
		len(matches), len(h.Entries))))
	return 0
}

func (a *app) cmdList(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}

	tag, asJSON := "", false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-t" || arg == "--tag":
			i++
			if i >= len(args) {
				return a.fail("-t needs a value", `fix: mp ls -t git`)
			}
			tag = strings.ToLower(strings.TrimSpace(args[i]))
		case strings.HasPrefix(arg, "--tag="):
			tag = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(arg, "--tag=")))
		case arg == "--json":
			asJSON = true
		case arg == "-h" || arg == "--help":
			return a.help([]string{"ls"})
		default:
			return a.fail("unexpected argument \""+arg+"\"", `fix: mp ls [-t tag] [--json]`)
		}
	}

	var entries []hoard.Entry
	for _, e := range h.All() {
		if tag == "" || hasTag(e, tag) {
			entries = append(entries, e)
		}
	}

	if asJSON {
		matches := make([]hoard.Match, 0, len(entries))
		for _, e := range entries {
			matches = append(matches, hoard.Match{Entry: e})
		}
		return a.printJSON(matches)
	}

	if len(entries) == 0 {
		if tag != "" {
			fmt.Fprintf(a.out, "  no entries tagged %s\n", a.p.Bold(tag))
			return 0
		}
		return a.fail("the hoard is empty", `fix: mp add "the command you keep retyping"`)
	}

	for _, e := range entries {
		a.printEntry(e)
	}
	fmt.Fprintf(a.out, "\n  %s\n", a.p.Dim(fmt.Sprintf("%d %s", len(entries), plural(len(entries), "entry", "entries"))))
	return 0
}

func (a *app) cmdShow(args []string) int {
	if _, ok := a.store(); !ok {
		return 1
	}
	if len(args) == 0 {
		return a.fail("nothing to show", `fix: mp show <id>`, `fix: find an id with: mp find <words>`)
	}
	e, ok := a.resolve(strings.Join(args, " "))
	if !ok {
		return 1
	}

	fmt.Fprintf(a.out, "  %s  %s\n", a.p.Cyan(e.ID), a.p.Bold(e.Title()))
	fmt.Fprintf(a.out, "         %s\n\n", a.p.Green(commandBlock(e.Cmd)))

	rows := [][2]string{
		{"id", e.ID},
		{"label", orDash(e.Label)},
		{"tags", orDash(strings.Join(e.Tags, ", "))},
		{"dir", orDash(e.Dir)},
		{"pinned", strconv.FormatBool(e.Pinned)},
		{"shine", strconv.Itoa(e.Shine())},
		{"uses", strconv.Itoa(e.Uses)},
		{"runs", strconv.Itoa(e.Runs)},
		{"added", e.Created.Local().Format("2006-01-02 15:04")},
	}
	if !e.LastUsed.IsZero() {
		rows = append(rows, [2]string{"last used", e.LastUsed.Local().Format("2006-01-02 15:04")})
	}
	for _, r := range rows {
		fmt.Fprintf(a.out, "  %s %s\n", a.p.Dim(fmt.Sprintf("%-10s", r[0])), r[1])
	}
	return 0
}

func (a *app) cmdCopy(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}

	printOnly := false
	var words []string
	for _, arg := range args {
		switch arg {
		case "-p", "--print":
			printOnly = true
		case "-h", "--help":
			return a.help([]string{"copy"})
		default:
			if strings.HasPrefix(arg, "-") && len(arg) > 1 {
				return a.fail("unknown option \""+arg+"\"", `fix: mp copy <id> [-p]`)
			}
			words = append(words, arg)
		}
	}
	if len(words) == 0 {
		return a.fail("nothing to copy", `fix: mp copy <id>`, `fix: find an id with: mp find <words>`)
	}

	e, ok := a.resolve(strings.Join(words, " "))
	if !ok {
		return 1
	}
	if printOnly {
		fmt.Fprintln(a.out, e.Cmd)
		return 0
	}
	if err := clip.Copy(e.Cmd); err != nil {
		fmt.Fprintln(a.out, e.Cmd)
		fmt.Fprintln(a.errw, "  "+a.p.Dim("clipboard unavailable ("+err.Error()+"); printed it instead"))
		return 0
	}

	h.Touch(e.ID, false)
	if !a.save() {
		return 1
	}
	fmt.Fprintf(a.out, "%s copied %s  %s\n", a.mark(), a.p.Cyan(e.ID), a.p.Dim(firstLine(e.Cmd)))
	return 0
}

func (a *app) cmdRun(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}

	yes := false
	var words []string
	for _, arg := range args {
		switch arg {
		case "-y", "--yes":
			yes = true
		case "-h", "--help":
			return a.help([]string{"run"})
		default:
			if strings.HasPrefix(arg, "-") && len(arg) > 1 {
				return a.fail("unknown option \""+arg+"\"", `fix: mp run <id> [-y]`)
			}
			words = append(words, arg)
		}
	}
	if len(words) == 0 {
		return a.fail("nothing to run", `fix: mp run <id>`, `fix: find an id with: mp find <words>`)
	}

	e, ok := a.resolve(strings.Join(words, " "))
	if !ok {
		return 1
	}

	if !yes {
		fmt.Fprintf(a.out, "  about to run %s\n", a.p.Green(commandBlock(e.Cmd)))
		fmt.Fprint(a.out, "  press Enter to run, anything else to cancel: ")
		line, err := bufio.NewReader(a.in).ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			fmt.Fprintln(a.errw, "\n  cancelled")
			return 1
		}
		if strings.TrimSpace(line) != "" {
			fmt.Fprintln(a.errw, "  cancelled")
			return 1
		}
	}

	// The child inherits our real stdin so interactive programs still work, but
	// output goes through the app's writers: identical in a terminal, captured
	// in tests.
	child := shellCommand(e.Cmd)
	child.Stdin = os.Stdin
	child.Stdout = a.out
	child.Stderr = a.errw
	runErr := child.Run()

	h.Touch(e.ID, true)
	_ = a.save()

	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			return a.fail("the command exited with status "+strconv.Itoa(exitErr.ExitCode()),
				"why: the program itself reported a failure; this is not a magpie problem",
				"fix: read the output above, or inspect it with: mp show "+e.ID)
		}
		return a.fail("the command could not start",
			"why: "+runErr.Error(),
			"fix: check the executable name with: mp show "+e.ID)
	}
	return 0
}

func shellCommand(cmd string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		comspec := os.Getenv("COMSPEC")
		if comspec == "" {
			comspec = "cmd.exe"
		}
		return exec.Command(comspec, "/C", cmd)
	}
	sh := os.Getenv("SHELL")
	if sh == "" {
		sh = "/bin/sh"
	}
	return exec.Command(sh, "-c", cmd)
}

func (a *app) cmdRemove(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}
	var refs []string
	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			return a.help([]string{"rm"})
		default:
			refs = append(refs, arg)
		}
	}
	if len(refs) == 0 {
		return a.fail("nothing to remove", `fix: mp rm <id>`, `fix: see the ids first with: mp ls`)
	}

	removed := 0
	for _, ref := range refs {
		e, ok := a.resolve(ref)
		if !ok {
			return 1
		}
		if h.Remove(e.ID) {
			removed++
			fmt.Fprintf(a.out, "%s tossed %s  %s\n", a.mark(), a.p.Cyan(e.ID), a.p.Dim(firstLine(e.Cmd)))
		}
	}
	if removed == 0 {
		return a.fail("nothing was removed")
	}
	if !a.save() {
		return 1
	}
	return 0
}

func (a *app) cmdPin(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}
	if len(args) == 0 {
		return a.fail("nothing to pin", `fix: mp pin <id>`)
	}
	e, ok := a.resolve(strings.Join(args, " "))
	if !ok {
		return 1
	}
	pinned, found := h.TogglePin(e.ID)
	if !found {
		return a.fail("that entry vanished while pinning", `fix: run "mp ls" and try again`)
	}
	if !a.save() {
		return 1
	}
	word := "unpinned"
	if pinned {
		word = "pinned"
	}
	fmt.Fprintf(a.out, "%s %s %s\n", a.mark(), word, a.p.Cyan(e.ID))
	return 0
}

func (a *app) cmdPick(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}
	if len(h.Entries) == 0 {
		return a.fail("the hoard is empty", `fix: mp add "something you keep retyping"`)
	}

	total := 0
	for _, e := range h.Entries {
		total += e.Shine() + 1
	}
	draw := rand.IntN(total)

	chosen := h.Entries[0]
	for _, e := range h.Entries {
		weight := e.Shine() + 1
		if draw < weight {
			chosen = e
			break
		}
		draw -= weight
	}

	fmt.Fprintf(a.out, "  %s\n\n", a.p.Dim("Swee rummages through the nest..."))
	a.printEntry(chosen)
	return 0
}

func (a *app) cmdShine(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}
	if len(h.Entries) == 0 {
		return a.fail("nothing has shine yet", `fix: mp add "something you keep retyping"`)
	}

	ranked := h.Find("", 0)
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].Entry.Shine() != ranked[j].Entry.Shine() {
			return ranked[i].Entry.Shine() > ranked[j].Entry.Shine()
		}
		return ranked[i].Entry.LastUsed.After(ranked[j].Entry.LastUsed)
	})
	if len(ranked) > 5 {
		ranked = ranked[:5]
	}

	best := ranked[0].Entry.Shine()
	for _, m := range ranked {
		bar := 0
		if best > 0 {
			bar = m.Entry.Shine() * 20 / best
			if bar == 0 && m.Entry.Shine() > 0 {
				bar = 1
			}
		}
		fmt.Fprintf(a.out, "  %s %s %s\n", a.p.Yellow("|"), a.p.Cyan(m.Entry.ID),
			truncate(firstLine(m.Entry.Cmd), 52))
		fmt.Fprintf(a.out, "    %s %s\n", a.p.Yellow(strings.Repeat("#", bar)+strings.Repeat("-", 20-bar)),
			a.p.Dim(strconv.Itoa(m.Entry.Shine())))
	}
	return 0
}

func (a *app) cmdStats(args []string) int {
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

	pinned, everRan := 0, 0
	for _, e := range entries {
		if e.Pinned {
			pinned++
		}
		if e.Runs > 0 {
			everRan++
		}
	}

	fmt.Fprintln(a.out)
	line := func(label string, value string) {
		fmt.Fprintf(a.out, "  %s %s\n", a.p.Dim(fmt.Sprintf("%-10s", label)), value)
	}
	line("entries", strconv.Itoa(len(entries)))
	line("pinned", strconv.Itoa(pinned))
	line("shine", strconv.Itoa(h.TotalShine()))
	line("ever run", strconv.Itoa(everRan))

	if tags := h.Tags(); len(tags) > 0 {
		fmt.Fprintln(a.out)
		fmt.Fprintf(a.out, "  %s\n", a.p.Dim("tags"))
		for i, t := range tags {
			if i == 8 {
				fmt.Fprintf(a.out, "    %s\n", a.p.Dim(fmt.Sprintf("...and %d more", len(tags)-8)))
				break
			}
			fmt.Fprintf(a.out, "    %-16s %d\n", t.Tag, t.Count)
		}
	}

	if path, err := hoard.Path(); err == nil {
		fmt.Fprintln(a.out)
		fmt.Fprintf(a.out, "  %s\n", a.p.Dim(path))
	}
	return 0
}

func (a *app) cmdPet(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}
	shine := h.TotalShine()
	pet.Render(a.p, a.out, pet.State{
		Shine:   shine,
		Entries: len(h.Entries),
		Stamp:   h.ActiveToday(),
	})

	lvl := pet.Level(shine)
	next := lvl*30 - shine
	if next <= 0 {
		next = 30
	}
	fmt.Fprintf(a.out, "  %s\n", a.p.Dim(fmt.Sprintf("%d shine until level %d", next, lvl+1)))
	fmt.Fprintf(a.out, "  %s\n", a.p.Dim("shine grows when you copy or run something from the hoard"))
	return 0
}

func (a *app) cmdExport(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}
	target := ""
	for _, arg := range args {
		switch {
		case arg == "-h" || arg == "--help":
			return a.help([]string{"export"})
		case strings.HasPrefix(arg, "-") && len(arg) > 1:
			return a.fail("unknown option \""+arg+"\"", `fix: mp export [file]`)
		default:
			target = arg
		}
	}

	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return a.fail("cannot encode the hoard", "why: "+err.Error())
	}
	data = append(data, '\n')

	if target == "" {
		if _, err := a.out.Write(data); err != nil {
			return a.fail("cannot write to standard output", "why: "+err.Error())
		}
		return 0
	}
	if err := os.WriteFile(target, data, 0o600); err != nil {
		return a.fail("cannot write "+target, "why: "+err.Error(), "fix: check the folder exists and is writable")
	}
	fmt.Fprintf(a.out, "%s exported %d %s to %s\n", a.mark(), len(h.Entries),
		plural(len(h.Entries), "entry", "entries"), target)
	return 0
}

func (a *app) cmdImport(args []string) int {
	h, ok := a.store()
	if !ok {
		return 1
	}
	target := ""
	for _, arg := range args {
		switch {
		case arg == "-h" || arg == "--help":
			return a.help([]string{"import"})
		case strings.HasPrefix(arg, "-") && len(arg) > 1:
			return a.fail("unknown option \""+arg+"\"", `fix: mp import <file>`)
		default:
			target = arg
		}
	}
	if target == "" {
		return a.fail("no file given", `fix: mp import hoard.json`)
	}

	data, err := os.ReadFile(target)
	if err != nil {
		return a.fail("cannot read "+target, "why: "+err.Error(), "fix: check the path and try again")
	}
	var incoming hoard.Hoard
	if err := json.Unmarshal(data, &incoming); err != nil {
		return a.fail(target+" is not a magpie hoard",
			"why: "+err.Error(),
			"fix: export one first with: mp export hoard.json")
	}

	added, skipped := h.Merge(&incoming)
	if !a.save() {
		return 1
	}
	fmt.Fprintf(a.out, "%s imported %d, skipped %d %s\n", a.mark(), added, skipped,
		plural(skipped, "duplicate", "duplicates"))
	return 0
}

func (a *app) cmdDoctor(args []string) int {
	_ = args
	fmt.Fprintf(a.out, "  magpie %s\n\n", Version)

	path, err := hoard.Path()
	if err != nil {
		return a.fail("cannot locate the hoard folder", "why: "+err.Error())
	}
	line := func(label, value string) {
		fmt.Fprintf(a.out, "  %s %s\n", a.p.Dim(fmt.Sprintf("%-9s", label)), value)
	}

	line("hoard", path)
	if st, err := os.Stat(path); err == nil {
		line("file", humanBytes(st.Size())+", changed "+ago(st.ModTime()))
	} else {
		line("file", a.p.Dim("not created yet (nothing lost)"))
	}

	h, err := hoard.Load()
	if err != nil {
		return a.fail("the hoard file could not be read",
			"why: "+err.Error(),
			"fix: move it aside to start fresh: "+path)
	}
	line("parsed", fmt.Sprintf("%d %s", len(h.Entries), plural(len(h.Entries), "entry", "entries")))
	line("shine", fmt.Sprintf("%d (level %d)", h.TotalShine(), pet.Level(h.TotalShine())))

	if err := clip.Copy("magpie clipboard check"); err != nil {
		line("clipboard", a.p.Yellow("unavailable: "+err.Error()))
	} else {
		line("clipboard", "ok")
	}

	colour := "plain (piped or NO_COLOR)"
	if a.p.Enabled {
		colour = "ansi"
	}
	line("colour", colour)
	line("env", "MAGPIE_HOME="+orDash(os.Getenv("MAGPIE_HOME"))+"  NO_COLOR="+orDash(os.Getenv("NO_COLOR")))
	return 0
}

func hasTag(e hoard.Entry, tag string) bool {
	for _, t := range e.Tags {
		if t == tag {
			return true
		}
	}
	return false
}
