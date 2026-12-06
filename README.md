# Magpie

**Hoard the shiny things.**

A tiny Go CLI for the commands you keep retyping. Save one in a second, find it in
milliseconds, put it on the clipboard, or just run it. No account, no network, no
database — one JSON file, one binary, and a bird who grows shinier as you actually
use what you saved.

```
   ,^.
  (o o)___
   \,__,  \____
     '--'--'
  Swee the magpie · level 1 · fledgling
  shiny. keep going.
```

## Why

You solve the same problem twice a week: the `find` incantation, the docker reset,
that one git command with the braces. It lives in a note you cannot search, or in
your shell history where it is buried between 400 lines of `ls`.

Magpie is the smallest possible fix: a local hoard, a fuzzy search that matches
what you half-remember, and a clipboard shortcut. Everything else is deliberately
left out.

## Install

```sh
go install github.com/NerdKorone/magpie@latest
```

Or from a clone:

```sh
git clone https://github.com/NerdKorone/magpie
cd magpie
go build -o magpie .
```

The binary is called `magpie`; the examples below use `mp`, which is what most
people will alias it to.

```sh
# bash / zsh
alias mp=magpie
# PowerShell
Set-Alias mp magpie
```

Shell completion:

```sh
mp completion bash >> ~/.bashrc
mp completion zsh  > "${fpath[1]}/_magpie"
mp completion fish > ~/.config/fish/completions/mp.fish
mp completion powershell | Out-String | Invoke-Expression
```

## Quickstart

```sh
mp add "git reset --hard HEAD@{1}" -l "undo the last reset" -t git,undo
mp add "docker compose down -v && docker compose up -d" -l "fresh containers" -t docker

mp find reset          # matches the label
mp find grh            # also matches "git reset --hard" (subsequence)
mp copy reset          # on the clipboard
mp run reset           # or run it right here
mp                     # the bird, the count, your shiniest finds
```

Piping works too, which is the fastest way to keep a script:

```sh
cat setup.sh | mp add - -l "project bootstrap"
```

## Commands

| Command | What it does |
| --- | --- |
| `mp add <cmd> [-l label] [-t tags]` | hoard a command; `-` reads it from stdin |
| `mp find [words] [-n N] [--json]` | fuzzy search over label, command and tags |
| `mp ls [-t tag]` | everything, pinned first |
| `mp show <id>` | all the details of one entry |
| `mp copy <id> [-p]` | clipboard, or `-p` to print |
| `mp run <id> [-y]` | run it in your shell, confirms first |
| `mp pick` | let the bird choose, weighted by shine |
| `mp pin <id>` | pin or unpin |
| `mp rm <id>...` | toss entries out |
| `mp shine` | rank entries by real use |
| `mp stats`, `mp pet` | counts, tags, and the bird |
| `mp export [file]` / `mp import <file>` | JSON out, JSON in (duplicates skipped) |
| `mp doctor` | check the file, clipboard and colour support |
| `mp completion <shell>` | bash, zsh, fish, powershell |
| `mp version`, `mp help` | the usual |

Ids are four characters and any unique prefix works. A word that is not an id is
treated as a search, so `mp copy fresh containers` usually just works.

## The bird

Swee is not a badge you collect; she is the hoard's own scoreboard. Copying or
running an entry adds **shine**, shine raises her level, and the level changes the
artwork from *fledgling* to *collector* to *glittering*. An entry that only sits
there never shines, which is the point: a hoard is worth what you actually use.

She never blocks anything. Empty nest, level 1 — every command still works.
`NO_COLOR=1`, a pipe, or `TERM=dumb` and she is plain ASCII.

## Where things live

| | |
| --- | --- |
| hoard file | `%AppData%\magpie\hoard.json` on Windows, otherwise the OS config dir |
| override | `MAGPIE_HOME=/some/dir` |
| writes | atomic: temp file, then rename — a crash cannot leave half a hoard |
| permissions | `0600` file, `0700` folder |

Nothing leaves the machine. There is no telemetry, no sync, no account. To back
it up, `mp export hoard.json`.

## Scripting

`--json` is available on `find` and `ls`:

```sh
mp find deploy --json | jq -r '.[].cmd'
```

## Errors

Every failure says what happened, why, and how to fix it — in English, in the
same shape everywhere:

```
magpie: nothing in the hoard matches "syc"
  fix: hoard it with: mp add "syc"
  fix: or see everything with: mp ls
```

Exit codes: `0` success, `1` anything else.

## Bắt đầu nhanh (tiếng Việt)

```sh
go install github.com/NerdKorone/magpie@latest

magpie add "git reset --hard HEAD@{1}" -l "hoàn tác lần reset trước" -t git
magpie find reset       # tìm mờ, gõ tắt cũng được: "grh"
magpie copy reset       # chép vào clipboard
magpie run reset        # chạy luôn
magpie                  # xem chú chim và những mục lấp lánh nhất
```

Toàn bộ dữ liệu nằm trong một file JSON trên máy bạn, không gửi đi đâu cả.

## Design rules

1. One binary, standard library only, no cgo.
2. Local first: no network call in any command.
3. Find must feel instant, so search is in memory and scoring is a few dozen lines.
4. Nothing destructive without saying so first; `run` confirms unless told `-y`.
5. Errors are for humans: what, why, fix.
6. The bird may be charming, but it is never in the way.

## License

MIT
