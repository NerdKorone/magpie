// Package hoard stores the shiny things: small, local, and boring on purpose.
// One JSON file, atomic writes, no database, no network.
package hoard

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SchemaVersion is written into every hoard file so future versions can migrate.
const SchemaVersion = 1

// Entry is one hoarded command.
type Entry struct {
	ID       string    `json:"id"`
	Label    string    `json:"label,omitempty"`
	Cmd      string    `json:"cmd"`
	Tags     []string  `json:"tags,omitempty"`
	Dir      string    `json:"dir,omitempty"`
	Pinned   bool      `json:"pinned,omitempty"`
	Created  time.Time `json:"created"`
	LastUsed time.Time `json:"last_used,omitempty"`
	Uses     int       `json:"uses,omitempty"`
	Runs     int       `json:"runs,omitempty"`
}

// Title is what a human reads first: the label if there is one, else the command.
func (e Entry) Title() string {
	if e.Label != "" {
		return e.Label
	}
	return e.Cmd
}

// Shine is the hoard's measure of usefulness: copied often, run often.
func (e Entry) Shine() int { return e.Uses*3 + e.Runs*2 }

// Hoard is the whole file.
type Hoard struct {
	Version int     `json:"version"`
	Entries []Entry `json:"entries"`
}

// ErrNotFound means no entry answers to that reference.
var ErrNotFound = errors.New("no entry matches that reference")

// AmbiguousError is returned when a reference matches several entries.
type AmbiguousError struct {
	Ref        string
	Candidates []Entry
}

func (e *AmbiguousError) Error() string {
	return fmt.Sprintf("%q matches %d entries", e.Ref, len(e.Candidates))
}

// Home is the directory holding the hoard. MAGPIE_HOME overrides it.
func Home() (string, error) {
	if h := os.Getenv("MAGPIE_HOME"); h != "" {
		return h, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate the user config directory: %w", err)
	}
	return filepath.Join(dir, "magpie"), nil
}

// Path is the full path of the hoard file.
func Path() (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "hoard.json"), nil
}

// Load reads the hoard, returning an empty one when the file does not exist yet.
func Load() (*Hoard, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return &Hoard{Version: SchemaVersion}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", p, err)
	}
	var h Hoard
	if err := json.Unmarshal(data, &h); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	if h.Version == 0 {
		h.Version = SchemaVersion
	}
	return &h, nil
}

// Save writes the hoard atomically: a temp file in the same directory, then a rename.
func (h *Hoard) Save() error {
	p, err := Path()
	if err != nil {
		return err
	}
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the hoard: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".hoard-*.json")
	if err != nil {
		return fmt.Errorf("create a temp file in %s: %w", dir, err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", tmp.Name(), err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmp.Name(), err)
	}
	if err := os.Rename(tmp.Name(), p); err != nil {
		return fmt.Errorf("replace %s: %w", p, err)
	}
	return nil
}

// Add appends a new entry and returns it. Call Save to persist.
func (h *Hoard) Add(cmd, label string, tags []string, dir string) (Entry, error) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return Entry{}, errors.New("the command is empty")
	}
	e := Entry{
		ID:      h.newID(),
		Label:   strings.TrimSpace(label),
		Cmd:     cmd,
		Tags:    cleanTags(tags),
		Dir:     strings.TrimSpace(dir),
		Created: time.Now().UTC(),
	}
	h.Entries = append(h.Entries, e)
	return e, nil
}

// Remove deletes an entry by exact id.
func (h *Hoard) Remove(id string) bool {
	for i := range h.Entries {
		if h.Entries[i].ID == id {
			h.Entries = append(h.Entries[:i], h.Entries[i+1:]...)
			return true
		}
	}
	return false
}

// Touch records that an entry was used, and optionally executed.
func (h *Hoard) Touch(id string, ran bool) bool {
	for i := range h.Entries {
		if h.Entries[i].ID != id {
			continue
		}
		h.Entries[i].Uses++
		if ran {
			h.Entries[i].Runs++
		}
		h.Entries[i].LastUsed = time.Now().UTC()
		return true
	}
	return false
}

// TogglePin flips the pinned flag and reports the new value.
func (h *Hoard) TogglePin(id string) (pinned, found bool) {
	for i := range h.Entries {
		if h.Entries[i].ID == id {
			h.Entries[i].Pinned = !h.Entries[i].Pinned
			return h.Entries[i].Pinned, true
		}
	}
	return false, false
}

// Match is a search result.
type Match struct {
	Entry Entry
	Score int
}

// Find ranks entries against a query. An empty query lists everything.
func (h *Hoard) Find(query string, limit int) []Match {
	q := strings.TrimSpace(query)
	out := make([]Match, 0, len(h.Entries))

	for _, e := range h.Entries {
		var score int
		if q == "" {
			score = 1
		} else {
			label := Score(q, e.Label)
			cmd := Score(q, e.Cmd)
			tags := Score(q, strings.Join(e.Tags, " "))
			if label == 0 && cmd == 0 && tags == 0 {
				continue
			}
			score = label*2 + cmd + tags + e.Shine()/4
		}
		out = append(out, Match{Entry: e, Score: score})
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Entry.Pinned != out[j].Entry.Pinned {
			return out[i].Entry.Pinned
		}
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Entry.LastUsed.After(out[j].Entry.LastUsed)
	})

	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// Resolve turns a reference into exactly one entry: an id, an id prefix, or a
// search that happens to match a single thing.
func (h *Hoard) Resolve(ref string) (Entry, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return Entry{}, ErrNotFound
	}
	lower := strings.ToLower(ref)

	var byID []Entry
	for _, e := range h.Entries {
		if e.ID == lower {
			return e, nil
		}
		if strings.HasPrefix(e.ID, lower) {
			byID = append(byID, e)
		}
	}
	switch len(byID) {
	case 1:
		return byID[0], nil
	case 0:
		// fall through to search
	default:
		return Entry{}, &AmbiguousError{Ref: ref, Candidates: byID}
	}

	matches := h.Find(ref, 0)
	switch len(matches) {
	case 0:
		return Entry{}, ErrNotFound
	case 1:
		return matches[0].Entry, nil
	default:
		candidates := make([]Entry, 0, len(matches))
		for _, m := range matches {
			candidates = append(candidates, m.Entry)
		}
		return Entry{}, &AmbiguousError{Ref: ref, Candidates: candidates}
	}
}

// All returns entries in display order: pinned first, then most recently used.
func (h *Hoard) All() []Entry {
	out := make([]Entry, len(h.Entries))
	copy(out, h.Entries)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Pinned != out[j].Pinned {
			return out[i].Pinned
		}
		if !out[i].LastUsed.Equal(out[j].LastUsed) {
			return out[i].LastUsed.After(out[j].LastUsed)
		}
		return out[i].Created.After(out[j].Created)
	})
	return out
}

// TotalShine is the sum of every entry's usefulness score.
func (h *Hoard) TotalShine() int {
	total := 0
	for _, e := range h.Entries {
		total += e.Shine()
	}
	return total
}

// ActiveToday reports whether anything was added or used today.
func (h *Hoard) ActiveToday() bool {
	today := time.Now().Format("2006-01-02")
	for _, e := range h.Entries {
		if !e.LastUsed.IsZero() && e.LastUsed.Local().Format("2006-01-02") == today {
			return true
		}
		if e.Created.Local().Format("2006-01-02") == today {
			return true
		}
	}
	return false
}

// TagCount is one row of the tag summary.
type TagCount struct {
	Tag   string
	Count int
}

// Tags returns every tag with how often it is used, most common first.
func (h *Hoard) Tags() []TagCount {
	counts := map[string]int{}
	for _, e := range h.Entries {
		for _, t := range e.Tags {
			counts[t]++
		}
	}
	out := make([]TagCount, 0, len(counts))
	for tag, n := range counts {
		out = append(out, TagCount{Tag: tag, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Tag < out[j].Tag
	})
	return out
}

// Merge adds entries from another hoard, skipping exact duplicates.
func (h *Hoard) Merge(in *Hoard) (added, skipped int) {
	seen := make(map[string]bool, len(h.Entries))
	for _, e := range h.Entries {
		seen[e.Cmd+"\x00"+e.Label] = true
	}
	for _, e := range in.Entries {
		key := e.Cmd + "\x00" + e.Label
		if seen[key] {
			skipped++
			continue
		}
		if e.ID == "" || h.hasID(e.ID) {
			e.ID = h.newID()
		}
		if e.Created.IsZero() {
			e.Created = time.Now().UTC()
		}
		h.Entries = append(h.Entries, e)
		seen[key] = true
		added++
	}
	return added, skipped
}

func (h *Hoard) hasID(id string) bool {
	for _, e := range h.Entries {
		if e.ID == id {
			return true
		}
	}
	return false
}

func (h *Hoard) newID() string {
	const alphabet = "0123456789abcdefghjkmnpqrstvwxyz" // no i, l, o, u: nothing to misread
	used := make(map[string]bool, len(h.Entries))
	for _, e := range h.Entries {
		used[e.ID] = true
	}
	for try := 0; try < 512; try++ {
		var b [4]byte
		if _, err := rand.Read(b[:]); err != nil {
			break
		}
		id := make([]byte, 4)
		for i, c := range b {
			id[i] = alphabet[int(c)%len(alphabet)]
		}
		if !used[string(id)] {
			return string(id)
		}
	}
	for n := 0; ; n++ {
		id := fmt.Sprintf("%04x", n)
		if !h.hasID(id) {
			return id
		}
	}
}

func cleanTags(tags []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		for _, part := range strings.Split(raw, ",") {
			tag := strings.ToLower(strings.TrimSpace(part))
			if tag == "" || seen[tag] {
				continue
			}
			seen[tag] = true
			out = append(out, tag)
		}
	}
	return out
}
