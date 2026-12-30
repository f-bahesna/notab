# Interface rules

These rules keep the screens stable.
Change a rule only when the owner asks for it, and change the rule, the code and the approved screens in the same pull request.

## Layout

The detail screen always has these parts, in this order:

1. Breadcrumb and data age.
2. Big title.
3. Full title, one bold line, only when the big letters do not say all of it.
4. State, `base ← branch`, author, commits, added and removed lines.
5. Tabs: `1 Overview`, `2 Commits`, `3 Checks`, `4 Files changed`.
6. Content, with the sidebar on the right.
7. Key help.

The sidebar is 28 columns, shows from 100 columns of width, and is hidden on Files changed.
Its sections are Reviewers, Assignees, Labels and Milestone.

## Title

- The title is always drawn in block letters, never replaced by plain text because it is long or has symbols.
- Leading `[tags]` and a `type:` marker are left out of the big letters. The full title line keeps them.
- A title the big letters show completely is not repeated below them.
- At most 2 rows of block letters. A longer title ends in `…`.
- Terminal height decides the rows: 34 lines or more gives 2, 24 to 33 gives 1, below 24 gives none.
- Characters without a block glyph, such as emoji, are left out of the big letters.

## Colors

| Color | Meaning |
|---|---|
| Green | passed, open, added line |
| Red | failed, closed, removed line |
| Yellow | pending, draft |
| Cyan | file and hunk headers |
| Dim | age and key help |
| Inverted | the selected row or tab |
| Black on yellow | search match |
| Black on cyan | current search match |

## Keys

A key keeps its meaning.
A new action gets a new key and appears in the key help.

## Filter

`/` filters the Files changed tab, and only that tab.
One query searches file paths and code at once, and case is ignored.
A file whose path matches is shown whole, otherwise only its matching hunks.
Matches are highlighted and long lines wrap, so no match is cut off.
`n` and `N` move between matches while searching, and between files otherwise.
The filter line sits under the tabs and shows how many files match.
It exists only while a filter is being typed or is set.
The first `esc` clears the filter, the next one returns to the list.

## Review bot

`a` asks the review bot of the repository, on every tab except Files changed.
It is shown only when `~/.config/notab/config.json` names a bot for that repository.
Nothing is posted before `enter` on the confirmation screen.

## Merge

`m` opens the merge confirmation.
It offers only the methods the repository allows, in this order: merge commit, squash and merge, rebase and merge.
The first one is selected, and `tab` moves to the next.
Nothing is merged before the number, `enter` and Touch ID.

## Approved screens

`testdata/*.golden` holds the approved screens, and `TestInterfaceDoesNotChange` fails on any difference, colors included.
After the owner approves a change, run:

```sh
go test -run TestInterface -update
```
