package cli

import (
	"fmt"
	"strings"
)

const mainHelp = `
magpie ` + Version + ` — hoard the shiny things

usage
  mp <command> [args]
  mp                        the bird, the count, your shiniest finds

hoard things
  add <cmd> [-l label] [-t tags] [-g] [-d dir]
                            keep a command (or pipe one in: cat x | mp add -)
  find [words] [-n N] [--json]
                            fuzzy search over labels, commands and tags
  ls [-t tag] [--json]      everything, pinned first
  show <id|ref>             all the details of one entry

use things
  copy <id|ref> [-p]        put it on the clipboard (-p prints instead)
  run  <id|ref> [-y]        run it (asks before it does)
  pick                      let the bird choose for you

curate
  pin <id|ref>              pin or unpin
  rm <id|ref>...            toss entries out of the nest
  shine                     rank entries by real use
  stats                     counts, tags and the bird
  pet                       just the bird

housekeeping
  export [file]             write the hoard as JSON
  import <file>             merge a JSON hoard in
  doctor                    check the file, clipboard and colour support
  completion <shell>        bash | zsh | fish | powershell
  version                   print the version

ids are four characters; any unique prefix works. every command takes -h.
one JSON file, no network, no telemetry, no account.
`

var commandHelp = map[string]string{
	"add": `
mp add — keep a command

  mp add "git reset --hard HEAD@{1}" -l "undo last reset" -t git,undo
  cat setup.sh | mp add - -l "that setup script"

options
  -l, --label <text>   a human name; this is what search hits first
  -t, --tags <a,b>     comma separated tags
  -d, --dir <path>     remember it for that folder (defaults to here)
  -g, --global         no folder attached
`,

	"find": `
mp find — fuzzy search

  mp find reset            matches "undo last reset"
  mp find grh              matches "git reset --hard" (subsequence)
  mp find -n 3 deploy      top three
  mp find --json           machine readable

words are matched anywhere in the label, the command or the tags.
`,

	"ls": `
mp ls — list everything

  mp ls
  mp ls -t git
  mp ls --json
`,

	"show": `
mp show — everything about one entry

  mp show a3kf
`,

	"copy": `
mp copy — put a command on the clipboard

  mp copy a3kf
  mp copy reset -p        print instead of copying

copying raises the entry's shine, which is how the bird grows.
`,

	"run": `
mp run — run a hoarded command

  mp run a3kf
  mp run a3kf -y          skip the confirmation

the command runs in your shell, so pipes and redirection work.
`,

	"rm": `
mp rm — toss entries out

  mp rm a3kf
  mp rm a3kf b7qm
`,

	"pin": `
mp pin — pin or unpin

  mp pin a3kf
pinned entries always sort first.
`,

	"pick": `
mp pick — let the bird choose
weighted by shine, so your favourites win more often.
`,

	"shine": `
mp shine — the shiniest entries
ranked by copies and runs, which is the only thing the hoard measures.
`,

	"stats": `
mp stats — counts, tags, the bird.
`,

	"pet": `
mp pet — just the bird.
`,

	"export": `
mp export — write the hoard as JSON

  mp export                to standard output
  mp export hoard.json     to a file
`,

	"import": `
mp import — merge a hoard in

  mp import hoard.json
entries with the same command and label are skipped, never duplicated.
`,

	"doctor": `
mp doctor — check the plumbing
prints the hoard path, whether it parses, clipboard support and env vars.
`,

	"completion": `
mp completion — shell completion

  mp completion bash >> ~/.bashrc
  mp completion zsh  > "${fpath[1]}/_magpie"
  mp completion fish > ~/.config/fish/completions/mp.fish
  mp completion powershell | Out-String | Invoke-Expression
`,
}

func (a *app) cmdCompletion(args []string) int {
	if len(args) == 0 {
		return a.fail("no shell given", "fix: mp completion bash|zsh|fish|powershell")
	}
	switch strings.ToLower(args[0]) {
	case "bash":
		fmt.Fprint(a.out, bashCompletion)
	case "zsh":
		fmt.Fprint(a.out, zshCompletion)
	case "fish":
		fmt.Fprint(a.out, fishCompletion())
	case "powershell", "pwsh":
		fmt.Fprint(a.out, powershellCompletion())
	default:
		return a.fail("unknown shell \""+args[0]+"\"", "fix: mp completion bash|zsh|fish|powershell")
	}
	return 0
}

const bashCompletion = `# magpie completion for bash:  eval "$(mp completion bash)"
_magpie_complete() {
    local cur="${COMP_WORDS[COMP_CWORD]}"
    local cmds="add find ls show copy run rm pin pick shine stats pet export import doctor completion version help"
    if [ "$COMP_CWORD" -eq 1 ]; then
        COMPREPLY=( $(compgen -W "$cmds" -- "$cur") )
        return 0
    fi
    case "${COMP_WORDS[1]}" in
        completion)
            COMPREPLY=( $(compgen -W "bash zsh fish powershell" -- "$cur") ) ;;
        rm|show|copy|run|pin)
            COMPREPLY=( $(compgen -W "$(mp ls --json 2>/dev/null | grep -o '\"id\": \"[a-z0-9]*\"' | cut -d'\"' -f4)" -- "$cur") ) ;;
        *)
            COMPREPLY=() ;;
    esac
}
complete -F _magpie_complete magpie mp
`

const zshCompletion = `#compdef magpie mp
# magpie completion for zsh:  mp completion zsh > "${fpath[1]}/_magpie"
_magpie() {
    local -a cmds
    cmds=(add find ls show copy run rm pin pick shine stats pet export import doctor completion version help)
    if (( CURRENT == 2 )); then
        _describe 'command' cmds
        return
    fi
    case $words[2] in
        completion) _values 'shell' bash zsh fish powershell ;;
        (rm|show|copy|run|pin))
            local -a ids
            ids=(${(f)"$(mp ls --json 2>/dev/null | grep -o '\"id\": \"[a-z0-9]*\"' | cut -d'\"' -f4)"})
            _describe 'entry' ids ;;
    esac
}
_magpie "$@"
`

func fishCompletion() string {
	var b strings.Builder
	b.WriteString("# magpie completion for fish:  mp completion fish > ~/.config/fish/completions/mp.fish\n")
	b.WriteString("complete -c magpie -f\n")
	b.WriteString("complete -c mp -f\n")
	for _, name := range commandNames {
		fmt.Fprintf(&b, "complete -c magpie -n \"__fish_use_subcommand\" -a %s\n", name)
		fmt.Fprintf(&b, "complete -c mp -n \"__fish_use_subcommand\" -a %s\n", name)
	}
	return b.String()
}

func powershellCompletion() string {
	quoted := make([]string, 0, len(commandNames))
	for _, name := range commandNames {
		quoted = append(quoted, "'"+name+"'")
	}
	return `# magpie completion for PowerShell:  mp completion powershell | Out-String | Invoke-Expression
Register-ArgumentCompleter -Native -CommandName magpie,mp -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    @(` + strings.Join(quoted, ",") + `) |
        Where-Object { $_ -like "$wordToComplete*" } |
        ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
}
`
}
