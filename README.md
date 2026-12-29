<p align="center">
  <img src="docs/overview.png" alt="notab showing a pull request: title, branches, tabs, comments, checks and reviewers" width="900">
</p>

<h1 align="center">notab</h1>

<p align="center"><b>Your pull requests, no browser tab needed.</b></p>

---

You only wanted to check one pull request.
You opened the browser.
Forty minutes later you have nine tabs, one of them is about mechanical keyboards, and you forgot what you were coding.

`notab` is for that moment.
Type five letters, read the pull request, press `q`, and you are still in your terminal with your train of thought.

```sh
notab
```

## The 10-second tour

**1. Pick one.** Run `notab` inside a project. It lists the open pull requests of that repository that are assigned to you, newest first.

![List of pull requests assigned to you](docs/list.png)

**2. Press `1`.** You get the whole story, like the screenshot at the top.

**3. Press `4`.** Old code on the left, new code on the right.

![Side by side diff](docs/files.png)

**4. Press `m`.** Type the pull request number, press `enter`, touch the sensor. Squashed and merged.

![Squash and merge confirmation: branches, checks and the number to type](docs/merge.png)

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
| Detail | `m` | Squash and merge (needs Touch ID) |
| Detail | `o` | Fine, open the browser |
| Detail | `esc` | Back to the list |
| Anywhere | `r` | Fetch fresh data |
| Anywhere | `q` | Back to work |

## Squash and merge, with your finger on it

Press `m` on a pull request, type its number, then confirm with Touch ID.
A script or an AI agent can type the number, but it cannot touch the sensor.

`notab` reads the pull request from GitHub again before asking, and refuses when:

- it is a draft, closed, or has conflicts,
- a check is failing or still running, or no check has run,
- a review is missing or changes were requested,
- the branch has commits you have not seen.

GitHub receives the exact commit you reviewed (`--match-head-commit`), and repository rules still apply.
Merging needs macOS with Touch ID.

This protects the `m` key in `notab` only.
It does not stop anything else that already has your `gh` login, so keep branch rules on your repositories.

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

- No approve or comment. Merging is squash only.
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
