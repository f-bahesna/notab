<p align="center">
  <img src="docs/merge.png" alt="notab asking for the pull request number before a Touch ID confirmed merge" width="900">
</p>

<h1 align="center">notab</h1>

<p align="center"><b>Merge that needs your finger.</b><br>Read and merge pull requests from your terminal, no browser tab needed.</p>

---

Your AI agent has a shell.
That shell has your `gh` login.
So who exactly is allowed to press "merge"?

In `notab`, the answer is: whoever can touch the sensor.
A script can press `m` and type the pull request number. It cannot put your finger on your Mac.

```
m  →  142  →  enter  →  👆 Touch ID  →  ✓ Merged
```

Press `tab` before `enter` to squash or rebase instead. Only the methods the repository allows are offered.

## What has to be true before your finger matters

`notab` reads the pull request from GitHub again, then refuses if anything is off:

| Refused when | Why |
|---|---|
| It is a draft, closed, or has conflicts | Not ready |
| A check is failing or running, or none has run | Not proven |
| A review is missing or changes were requested | Not agreed |
| The branch has commits you have not seen | Not what you read |

GitHub receives the exact commit you reviewed (`--match-head-commit`), and `notab` never uses `--admin`, so repository rules still apply.
No fingerprint, no merge: there is no password fallback.
Merging needs macOS with Touch ID. Everything else works without it.

**Know the limit.**
This guards the `m` key in `notab`.
It does not stop other programs that already have your `gh` login, or someone who changes the code of `notab` and rebuilds it.
Protect your branches on GitHub too: require pull requests and passing checks.

## The 10-second tour

**1. Pick one.** Run `notab` inside a project. It lists the open pull requests of that repository that are assigned to you, newest first.

![List of pull requests assigned to you](docs/list.png)

**2. Press `1`.** You get the whole story: description, comments, checks and reviewers.

![A pull request in notab](docs/overview.png)

**3. Press `4`.** Old code on the left, new code on the right.

![Side by side diff](docs/files.png)

**4. Press `m`.** Type the number, press `enter`, touch the sensor. That is the screen at the top.

*All screenshots use made-up data.*

## Install

You need [Go](https://go.dev) 1.25 or newer and the [GitHub CLI](https://cli.github.com).

```sh
git clone https://github.com/f-bahesna/notab
cd notab
gh auth login   # once, if you have not already
go install .
notab
```

If your shell cannot find `notab`, add `$(go env GOPATH)/bin` to your `PATH`.

## One project at a time

`notab` reads the `origin` remote of the folder you are in, subfolders included.
It refuses to start outside a git repository, without an `origin` remote, or when `origin` is not on github.com.

```
~/dev/project-a $ notab   # pull requests of project A
~/dev/project-b $ notab   # pull requests of project B
~/Downloads     $ notab   # notab: this folder is not a git repository. Run notab inside a project
```

## Keys (all of them, promise)

| Where | Key | What happens |
|---|---|---|
| List | `1` - `9` | Jump straight into that pull request |
| List | `j` / `k`, `enter` | Move and open |
| Detail | `1` `2` `3` `4` | Overview, Commits, Checks, Files changed |
| Detail | `j` / `k`, `space`, `pgup` | Scroll |
| Files changed | `/` | Search file names and code at once, with matches highlighted |
| Files changed | `n` / `N` | Next or previous match, or file when not searching |
| Detail | `m` | Merge (needs Touch ID) |
| Detail | `o` | Fine, open the browser |
| Detail | `esc` | Back to the list |
| Anywhere | `r` | Fetch fresh data |
| Anywhere | `q` | Back to work |

## It remembers, so you do not wait

`notab` keeps what it fetched and shows it immediately the next time.

| Situation | What `notab` does |
|---|---|
| Copy is younger than 5 minutes | Shows it, no request to GitHub |
| Copy is older | Shows it, then refreshes in the background |
| The list says the pull request changed | Refreshes that pull request |
| You are offline | Keeps showing the copy and says the refresh failed |

The screen always says how old the data is.
CI status can be up to 5 minutes behind, so press `r` when it matters.

The copy lives in your user cache directory (`~/Library/Caches/notab` on macOS) and only your user can read it.
It contains pull request text and code, so delete the folder if that machine should not keep them.

## What it does not do (yet)

- No approve or comment.
- It lists pull requests **assigned** to you, not the ones that only request your review.
- Markdown is shown as plain text.
- Big block titles appear only for short titles made of letters, numbers, `-` and `:`. Other titles are shown in bold.
- There are no notifications yet.

## How it works

`notab` is a small Go program built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).
It asks GitHub through your existing `gh` login, so it never handles a token itself.
Text written by other people is stripped of control characters before it reaches your terminal.

```sh
go test ./...
```

## License

[MIT](LICENSE)
