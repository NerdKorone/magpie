// Package clip copies text to the system clipboard using whatever tool the
// platform ships, and says clearly when nothing is available.
package clip

import (
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// ErrNoTool means no supported clipboard program was found.
var ErrNoTool = errors.New("no clipboard tool found")

type tool struct {
	name string
	args []string
}

func candidates() []tool {
	switch runtime.GOOS {
	case "windows":
		return []tool{{"clip", nil}}
	case "darwin":
		return []tool{{"pbcopy", nil}}
	default:
		return []tool{
			{"wl-copy", nil},
			{"xclip", []string{"-selection", "clipboard"}},
			{"xsel", []string{"--clipboard", "--input"}},
		}
	}
}

// Copy writes text to the clipboard.
func Copy(text string) error {
	var notes []string
	for _, c := range candidates() {
		path, err := exec.LookPath(c.name)
		if err != nil {
			notes = append(notes, c.name+": not installed")
			continue
		}
		cmd := exec.Command(path, c.args...)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err != nil {
			notes = append(notes, c.name+": "+err.Error())
			continue
		}
		return nil
	}
	return fmt.Errorf("%w (%s)", ErrNoTool, strings.Join(notes, ", "))
}
