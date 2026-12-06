// Package ui keeps terminal output readable: colour only when it is safe,
// plain text when output is piped or the user asked for no colour.
package ui

import (
	"io"
	"os"
)

// Painter emits ANSI escapes only when the destination is a terminal and
// neither NO_COLOR nor TERM=dumb says otherwise.
type Painter struct {
	Enabled bool
}

// NewPainter inspects w and returns a painter that is safe to use with it.
func NewPainter(w io.Writer) Painter {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return Painter{}
	}
	f, ok := w.(*os.File)
	if !ok {
		return Painter{}
	}
	st, err := f.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return Painter{}
	}
	EnableVT(f.Fd())
	return Painter{Enabled: true}
}

func (p Painter) paint(code, s string) string {
	if !p.Enabled || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (p Painter) Bold(s string) string    { return p.paint("1", s) }
func (p Painter) Dim(s string) string     { return p.paint("2", s) }
func (p Painter) Red(s string) string     { return p.paint("31", s) }
func (p Painter) Green(s string) string   { return p.paint("32", s) }
func (p Painter) Yellow(s string) string  { return p.paint("33", s) }
func (p Painter) Blue(s string) string    { return p.paint("34", s) }
func (p Painter) Magenta(s string) string { return p.paint("35", s) }
func (p Painter) Cyan(s string) string    { return p.paint("36", s) }
func (p Painter) Gray(s string) string    { return p.paint("90", s) }
