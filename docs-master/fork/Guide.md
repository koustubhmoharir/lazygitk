# lazygitk user guide

lazygitk is a fork of lazygit. This guide lists every key it uses and how its
behaviour differs from upstream lazygit. The reasons behind these choices are
in the [design principles](Design.md). The generated per-pane reference is
[Keybindings_en.md](../keybindings/Keybindings_en.md).

## How keys work

- **Letters are case-insensitive.** `p` and `P` are the same key. Shift+J and
  Shift+K extend the selection. The merge editor also labels uppercase
  alternatives in its layout and take menus. Punctuation
  is literal: `<` is not `,`.
- **Key paths.** A path such as `d w` means: press `d`, which opens a small
  menu, then press `w` in it. The first key never changes anything. Escape
  steps back one menu level; Escape at the top closes it.
- **One meaning everywhere.** A key does the same thing in every pane, on
  whatever is selected there. Where it has nothing to act on, it does nothing:
  a menu leaves out entries that do not apply to the focused pane, and a first
  key with nothing applicable opens no menu. For half a second after such a
  key, typed keys are ignored, so the rest of a mistyped path cannot run another
  command; Escape, arrows, Ctrl and Alt keys and the mouse still work, and a
  change of focus ends the wait.
- **Terminal returns.** Commands lazygitk starts for its own work, such as
  commits, editors, tags, combine, git-flow, and merges or rebases, return by
  themselves on success. A failure waits for Enter, so its output can be read.
  The `promptToReturnFromSubprocess` setting governs only external diff and
  merge tools and custom commands.
- **Every menu item can be typed.** An item shows its key in cyan with a `→`
  before the label. An item that has no key of its own gets the next free
  digit 1-9, so a review menu's actions can be run by number. Cancel
  (Escape) gets none. Menus where typing filters (the `?` palette, the
  repository switcher, file pickers) and prefix menus have no digits.
- **F10 or right-click** opens a menu of actions for a list item. Choose
  a top-level key to see its group. A single click opens a group or runs
  its command, including in submenus. Right-click inside a selection keeps
  it, while right-clicking another item selects it alone.
  - Escape or Cancel goes back one menu level. Clicking outside closes
    the entire menu without activating the item underneath.
  - The top level also offers the focused pane’s Escape action when available.
    Its label tells you what will happen, such as **Exit subview**, **Clear
    selection** or **Clear file glob**.

  The bottom bar uses muted gold keys and pale labels on dark slate
  buttons. On light terminals it uses amber keys and dark labels on pale
  buttons. Click either part to run the whole command. For example,
  clicking **v f All files** opens the selected commit’s files in one step.
  The bar keeps focus and selection in the pane you’re using. The command
  itself can open another view or ask for confirmation as usual.

  Release on the same button to activate it. Drag away to cancel. Gaps,
  mode indicators and messages do nothing. In a popup the buttons belong
  to that popup. Previous and Next have separate buttons in review views.
  The bar fits frequent actions first and adds alternate shortcuts when
  space permits. A button marked **…** opens the same item menu as F10.
  A plain **…** indicates more commands in a view without an item menu.
- **`?` lists every command** in the app with its full key path, including
  commands that have no key. The focused pane's and the global commands come
  first, then each other pane's in its own section, then the focused pane's
  navigation. Popups (menus, prompts, confirmations, search, suggestions and
  the commit message editor) list their commands only while they are focused. Within a section, single keys come first, then the `v`, `d`, `s`,
  `n`, `c`, `z`, `y`, `g`, `t`, `w` and `e` groups, then commands without a key.
  Commands that have nothing to act on here (such as another pane's, "Available
  in Commits") are faded; commands that apply but cannot run now are crossed
  out; selecting either says why. Typing filters by name. Usage counts are
  still recorded but do not order the palette; "Reset command usage counts"
  clears them. Several lazygitk instances share the counts, and a count saved
  by one is kept when another saves at the same time.
- **Keys are fixed.** The `keybinding` section, `commandBindings` and
  custom-command `key` settings are ignored, with a startup notice naming the
  file. Custom commands run from `?`.
- **Ctrl** is used only inside the commit message editor, popups and the diff
  editor: Ctrl+S or Ctrl+Enter (Cmd+Enter on macOS) submits the description,
  Ctrl+O opens the commit editor menu or copies a confirmation's text, and
  Ctrl+Left/Right move by word in text fields. In the diff editor the Ctrl keys
  are the editing keys listed under Typing in the diff editor below.

## Keys

### Everywhere

| Keys | Action |
| --- | --- |
| `?` | Command palette |
| `/` | Search the pane (Commits, Sub-commits, diffs) or filter it (other lists and menus); a list pane never scrolls sideways to a match |
| F3, Shift+F3 | Next, previous search result. With a `w t` filter, and no search in the pane: next, previous occurrence of the text |
| `p` | Push the selected branch; in Commits, the branch whose tip is the selected commit (a menu asks when there are several); otherwise the checked-out branch. Push the selected tag in Tags |
| `f` | Fetch `origin`, or the only remote; with several remotes and no `origin`, choose one or all from a menu. In Remotes, fetch the selected remote |
| `u` | Update the branch chosen as for push. Fetch, then choose what to do |
| `g l` | Advanced pull with target and integration reviews |
| `g n` | [Name and email](#name-and-email) for commits: a menu shows the values in effect and where they come from |
| F5 | Reload all repository state and redraw every pane, drawing the commit graph again; never fetches |
| `c p` | Cherry-pick the selected commits, after reviewing the list; a successful pick clears the selection, and one that stops on conflicts keeps it |
| `c n` | Cherry-pick the selected commits without committing, after reviewing the list: the changes are staged, and Files gets the focus |
| `c c` | Continue the cherry-pick, rebase, merge or revert in progress, from any pane but Files (where `c` does it); refuses while files are unmerged |
| `:` | Run a shell command |
| `=` or `+`, `-` | Next, previous screen mode (normal, half, full) of the focused area: the side panels, or the main views |
| `q` | Quit |
| Escape | Leave the current layer, mode or menu. It [asks first](#escape-asks-before-it-closes-a-comparison) where that would close a comparison. With nothing to leave, it [stops a running Git command](#stopping-a-long-operation) |
| Enter | Run the selected menu item (Space does not) |

Full gives the focused pane the entire workspace. The title and tabs stay
on a single header row. The outer border and command log disappear.

In pane 0, half hides the command log and keeps the file list. Full also hides
the side panes. With the log already hidden, the keys skip half. Edit fills
the workspace temporarily. Escape restores the layout you came from.

#### Escape asks before it closes a comparison

One Escape too many doesn't close work that takes effort to set up again. A
question names it, and a second Escape cancels the question. It is asked before
Escape

- leaves a [comparison of revisions](#comparing-versions), [two files or
  texts](#comparing-two-files) or [directories](#comparing-directories);
- leaves a [merge review](#reviewing-a-merge).

Escape doesn't ask while it clears a selection, search or filter, or goes from a
file back to its list. Where unsaved edits are asked about, that is the only
question. Other ways out, such as quitting or going to another pane, don't ask to
confirm.

#### Stopping a long operation

After three seconds, the status line at the bottom left shows how long the
operation has run and the Git command it is running, as in
`Rebasing 12s · git fetch origin (esc to stop)`. From a minute on the time reads
`1m 05s`. The command is cut short when the line would take more than half the
screen. Escape stops the command, where it would otherwise do nothing: it leaves
a layer, mode or menu first, and at the top level it stops the command instead
of quitting. Escape also stops the command while the operation blocks the keys,
and the keys pressed before it are still applied afterwards.

- A fetch, a push, a clone, and a command that only reads (such as `git log`) stop
  at once when no other operation runs. A message then names the command that was stopped,
  and says of a push that it may already have reached the remote.
- Other commands ask first, since they may stop halfway and leave a rebase or
  merge to abort or continue: "Stop `git rebase`? It may stop halfway, and
  you may have to abort or continue the rebase." Confirm stops it; Escape or
  Cancel leaves it running. The question also comes when several operations run,
  since the command may be another one's; then it says so, and a fetch or push
  is still stopped on confirmation. The question closes by itself if the command
  ends first.
- While the command is being stopped, the status line says
  `Rebasing 14s · stopping git fetch origin`.
- A stopped command that wrote can leave `index.lock` behind, which blocks other
  Git commands. When no other Git process runs, lazygitk asks whether to delete
  it. It deletes the file only if it is still the one that was found.

### Moving around

| Keys | Action |
| --- | --- |
| `j` `k`, Down Up | Next, previous item or line |
| `h`, `l` | Previous, next tab of a side pane |
| `1`–`5` | Status, Files, Branches, Commits, Stash pane |
| `0` | Focus the main view (from Status, Files, Branches, Remote branches, Tags, Commits, Reflog, Sub-commits, Commit files, Stash) |
| Tab, Shift+Tab | Next, previous side pane |
| Ctrl+PageDown, Ctrl+PageUp, `t ]`, `t [` | Next, previous tab of a side pane, or comparison of a working file in the main view. Use `t ]` and `t [` where the terminal keeps Ctrl+PageUp and Ctrl+PageDown |
| Home, End | First, last item |
| PageUp, PageDown | Previous, next page |
| Alt+Up, Alt+Down | Scroll the main view without moving the selection |
| Alt+Left, Alt+Right | Scroll left, right |
| Shift+Up, Shift+Down; Shift+K, Shift+J | Extend the selection |
| Enter | Go in: inspect or drill down |

In a prompt with suggestions below it (branch names, `#`, refs, remotes,
authors, paths), Down moves from the input to the first suggestion, and Up on
the first suggestion returns to the input with its text unchanged. Tab also
switches between them; in `s n` it first completes the path.

Typing filters the suggestions fuzzily: `ftlg` finds `feature/login`. Every
word you type must match, in any order. Case doesn't matter, unless a word has an
uppercase letter; then its case counts. Entries that contain the words as typed
come first, in the list's own order, and looser matches follow, best first. The
`gui.filterMode` setting is only for filtering a list with `/`.

A prompt that completes paths on disk matches the part after the last separator
in the same way, but as one word, spaces included, and lists the names that start
with it first. Hidden names need a leading dot, except when choosing the working
file to compare a historical file with. Tab completes the common
prefix of the names that start with what you typed, or a single looser match. If
several match only loosely, Tab moves to the suggestions.

Inspection opens a branch's or tag's commits, a commit's changed files (`v`
opens a menu: `d` changed files, `f` all files), a stash entry's files, a file's diff, a remote's branches, a worktree's commits (without
switching to it) or a submodule (Escape returns to the parent repository).

### Files

| Keys | Action |
| --- | --- |
| Space | Stage or unstage the selected files or directory; select the root to stage everything |
| Enter | Inspect: focus the diff (also of a directory), open conflict resolution, or enter a submodule |
| `c` | Commit; while an operation is in progress, continue it (see below) |
| `v` | A menu: `d` show the diff (on every file), `i` say why the file is ignored, `b` blame the file (crossed out, with its reason, where there is no history: untracked, no commits yet, conflicted, submodule); on a conflicted file also `r` resolve here; on a submodule entry also `s` enter it |
| `a` | Amend the last commit |
| Left, Right | Collapse the directory or select its parent; expand it or select its first child |
| `x` | Discard changes, always with confirmation; on conflicted files only, the resolve menu (see below); on a submodule, a menu |
| `g u s` | Update the selected submodule (not a conflicted one) |
| `i` | Ignore, exclude, or stop tracking |
| `e e`, `e o` | Edit, open |
| `d w`, `d s`, `d c` | Built-in comparison with HEAD, the staged version, or a typed commit, branch or tag |
| `e m` | Merge tool for the selected conflicted files |
| `e c`, `g e n` | Commit with the Git editor; commit without hooks |
| `g s s`, `g s o` | Stash the changes to tracked files; the stash menu, which chooses what is stashed |
| `g z u`, `g z w` | Upstream reset options; working-tree reset options |
| `w s` | Filter by status |
| `w g` | Include or exclude files by pattern |
| `v f` | Show all files of the working tree in place of this list, ignored ones included (see [All files](#all-files)) |
| `t t t`, `t t c`, `t t e` | Tree or flat view; collapse all; expand all |
| `e d d` | External diff tool |
| `t n d` | Next comparison of the file, in the built-in view |
| `y n`, `y p`, `y f`, `y d`, `y w` | Copy name, path, absolute path, file diff, all files' diff |

`x` on a submodule takes it back to the commit that the parent's HEAD records.
Its menu, which is the confirmation, offers what applies: check out the recorded
commit; stash its changes (untracked files included) and check it out; or only
stash its changes. A staged new commit is unstaged too, and
is offered alone when nothing else differs. On a conflicted submodule, checking
out or resolving with the recorded commit settles the conflict. Commits of
submodules below it that are staged there are unstaged, and the menu names
them. The menu says when commits, in the submodule or below it, are on no
branch and may become unreachable. When the submodule itself has nothing to
discard, as when only its own submodules have changes, a notice says so. `x` is
crossed out for a submodule that HEAD does not record at this path (new or
moved), and, as before, when more than one changed item is selected.

For files, the menu of `x` says how many go back to the last commit and how
many are new and will be deleted. It also says why "Discard unstaged changes"
is unavailable: with nothing staged it would be the same as discarding all
changes, and with no unstaged changes there is nothing to discard.

#### Amending the last commit

`a` amends HEAD with the staged changes. It is crossed out, with the reason,
when Git would refuse: during a merge, during a cherry-pick that is stopped at
a conflict, while files still have conflicts, and when there is no commit yet.
The question names the commit. When nothing is staged, the one question asks to
stage all changes, including untracked files, and amend with them. When the
current branch tracks a remote branch that already has the commit, the question
adds that you will have to force push. If HEAD moves while the question is
open, nothing is amended and a message says so.

Amending an older commit with staged changes asks one question. It names the
commit and says how many of the commits after it will be rebased, and how many
of those are already on the remote branch.

When a rebase or revert has stopped at a conflict and you have resolved and
staged it, `a` asks how to go on, with
Continue (the same as `c c`) selected, then Amend the previous commit, then
Cancel. Amending squashes the resolution into the previous commit, as the
question says. Files' `a` and Commits' `a` on HEAD show this same menu. For a pick of a rebase, the message and author of the
conflicting commit are lost; the rebase can still be continued. When that
commit is the first of the rebase, its previous commit is the onto commit,
which is not one of the commits being rebased, so the branch gets a changed copy
of it. A squash or fixup keeps only the previous commit's message. A revert
gets no commit of its own.

#### Ignoring and excluding

`i` adds a file or directory to `.gitignore`, or to `.git/info/exclude`. A tracked
file or directory is first taken out of the repository's index, and the question
says whether its deletion from the repository will be staged: it is when HEAD
has the file. A file that is only staged as new is just unstaged. The files
stay on disk either way. `.gitignore` itself can't be ignored or excluded.

`s` in the same menu, Stop tracking, removes the files from the index and keeps
them on disk, without ignoring them. It is offered for a file, for a directory
with tracked files, and for the matching files of a directory under a glob filter.
It is not offered for a directory with no tracked file, a submodule, or a file
with conflicts. The question says whether anyone who pulls the commit loses their
copy, which is so when HEAD has the file. If a file's staged version differs from
both HEAD and the file on disk, the question says that it is lost, because
nothing else has it.

### All files

`v f` in Files shows every file of the working tree in pane 2, in place of
Files. Escape goes back to Files, with the same file selected. Nothing in
Files changes, and the list does not read anything until it is open.

Tracked files without changes have no code. Changed files show their codes from
Files. Untracked files show `??`. Ignored files show `!!`,
and an ignored directory is one row with an arrow, such as `!! ▶ build`; it is
read one level at a time when it is opened. Directories that contain tracked files
are never shown as ignored, and `.git` and nested repositories are not entered.
Links are not followed.

When the list opens, directories are closed, except those above the file that was
selected in Files. The list is read again when Files is refreshed while the
list is on screen. Opened directories stay open then. Each repository has a list
of its own.

| Keys | Action |
| --- | --- |
| Enter | Open a closed ignored directory; otherwise focus the content in pane 0 |
| Left, Right | Close or open a directory (an ignored directory is read when it opens) |
| `w s` | Filter: `t` tracked, `T` untracked, `i` ignored, `r` all. Files never offers ignored files |
| `w g` | Include or exclude files by pattern |
| `/` | Filter by text |
| `t t t`, `t t c`, `t t e` | Tree or flat view; collapse all; expand all (expand all does not read ignored directories) |
| Space | Stage or unstage the file or directory, as in Files; an ignored one asks first (see [Staging ignored files](#staging-ignored-files)) |
| `x` | Delete an ignored file or directory from disk, after a question with its size (see [Deleting ignored files](#deleting-ignored-files)) |
| `i` | Ignore, exclude, or stop tracking, as in Files; ignore and exclude are crossed out for a file that is ignored already |
| `v i` | Why the file is ignored, and the rule that does it (see [Why a file is ignored](#why-a-file-is-ignored)) |
| `e e`, `e o` | Edit, open |
| `v b` | Blame, for tracked files only |
| `y n`, `y p`, `y f`, `y c` | Copy name, path, absolute path, content of the file on disk |

Pane 0 shows the content of a file from disk, highlighted, with the title
`Content`. A binary file shows a note instead of its bytes. A link shows the
text of its target. A file that has been deleted says `It is deleted on disk.`
A directory lists its entries. A submodule and a nested repository show what Files
shows for them. An ignored file's subtitle names the rule that ignores it, for
example `Ignored by build/ in .gitignore, line 1`.

Of the commands of Files, only those in the table are offered here, and `c` does not commit.

#### Deleting ignored files

`x` deletes ignored files from disk. Git has no copy of them, and the question says
so. It works on the selected file, or on a directory and the ignored files in it.
The question gives their number and size. It is crossed out for a file that is not
ignored, for a directory with no ignored file in it, and for an open directory
while a filter hides some of the files. Only one item can be selected.

Tracked files stay, and so does the directory that holds them. A nested repository
or linked worktree in a directory stays too, and the question names it.
Directories that the deletion leaves empty are removed, and when the chosen
directory is itself ignored, so are it and the empty directories in it. Escape
stops the deletion before its next file. The files already deleted stay deleted, and a message says how many were deleted and how many were left.

#### Staging ignored files

Space on an ignored file or directory asks first. The question names the rule that
ignores it, and its line. If you stage it, Git tracks the files from then on, as
with `git add -f`. For a directory the question gives the number of its ignored
files. Space is crossed out when none of the selected items has changes, and when
an ignored item is selected with others.

#### Why a file is ignored

`v i` says which rule ignores the file, with the file that holds the rule and its
line, and it offers to open that rule in the editor. It also says when a directory
above the file is ignored, which ignores the file too. It says when the file is
tracked, so that the rule has no effect, and when no rule ignores the file.

### Diff views

In the main view of a working file (staging), of a commit (the files of a commit
and [the commit view](#the-commit-view)) or of a stash entry:

| Keys | Action |
| --- | --- |
| Space | Toggle Row and Text in a built-in comparison. In Git's diff of a working file and in a commit's diff it does nothing: those diffs are read-only |
| `x` | In the built-in view of a working file, take the other side's lines (see below). In a commit's or a stash entry's diff, and in Git's diff of the working tree, it does nothing |
| `]`, `[` | Next, previous hunk |
| `}`, `{` | Next, previous file |
| `e e` | Edit the file |
| Enter | In the built-in view of a working file, open the diff editor on the selected line (see below). In [the commit view](#the-commit-view), go to the file's diff or open the file. In another diff of a commit it does nothing |
| `e c`, `g e n` | Commit with the Git editor; without hooks |
| `e p v` | Open the pull request at this line |
| `t n d` | Switch between the staged and unstaged diff; in the built-in view of a working file, the next comparison |
| Ctrl+PageDown, Ctrl+PageUp, `t ]`, `t [` | Next, previous comparison, in the built-in view of a working file |
| `z u`, `z r` | In the built-in view of a working file, undo, redo the unsaved edits of the side being edited |
| Ctrl+S | In the built-in view of a working file, save the side being edited |
| F6 | Switch review focus between left and right, including read-only sides |
| `b` | Select the change block or return to a line |
| Shift+Up/Down, `K`/`J`, drag | Extend a range |
| `\`, `~` | Cycle layout, toggle whole file (in [the commit view](#the-commit-view), open the file under the cursor whole) |
| `t d l` | Choose the language the file's text is coloured as, for its extension in the repository (see above) |
| Ctrl+Z, Ctrl+Y | Undo and redo working edits in Row |
| `t n j` | Jump to a file in the diff |
| `y d` | Copy the selected lines |
| Escape | Clear a selection first, then return to the side pane. In [the commit view](#the-commit-view), first go back from a jump made in the file list |

#### Reviewing a built-in diff

This applies to the built-in view of one file and to
[the commit view](#the-commit-view), where each file of the page is reviewed as
it is on its own.

Keyboard entry starts on the right. Press F6 or click either side to inspect it.
The hints bar shows the focused side and whether it is read-only. F6 stays
on the same row in split view. In inline view it follows the matching line
within a change when there is one. Switching sides clears a text selection
and keeps a selected range of rows. In Stgd vs Work it also switches which
side receives edits.

- **Row** starts on a single line. The arrow and bright background mark the
  current line number. Added and removed lines use the side with a number.
  Click a changed line number to select its block, or click text to pick a
  single row. With wrapping off, `h` and `l` or Left and Right scroll sideways.
- **Text** shows a block cursor. Space switches between Row and Text and the
  choice carries across files. Use `h` and `l` or arrows to move, Shift to
  select, Ctrl+A to select all and Ctrl+C to copy the original text. Double-click
  a word to select it. Here `b` selects the active side of a block. The text is
  read-only and `x` cannot take changes. Pane numbers still work. Ctrl+PageUp
  and Ctrl+PageDown do not page here; they move between comparisons where there are some.
- **Edit** shows a thin bar. Enter starts editing at the text cursor or on the
  selected row. A read-only side refuses Enter. Use F6 to return to the
  editable side. Escape returns to the previous review mode.

Line actions (`y d`, `e p v`, and the hunk and line selection) work on the rows
of the built-in view and of Git's own diff, where that is shown, since both say
which line each row is. Git's diff of a working file is read-only: no lines are
staged, unstaged or discarded from it. Such a file is staged and discarded as a
whole in Files.

To take lines out of a commit, start a rebase that stops at it (`g i` on the commit),
change the files there, amend the commit and continue. `x` doesn't remove a
commit's lines: a commit's diff is read-only.

In the built-in view, a working file is shown as one comparison at a time, named
by the tabs in the title: Committed ↔ Working (every change since the last
commit), Committed ↔ Staged (what a commit would contain) and Staged ↔ Working
(what is not staged). Ctrl+PageDown, Ctrl+PageUp, `t ]`, `t [`, `t n d` or a click switch them, and the
choice stays from file to file. The title shows the file path (`old → new` for a
renamed file, in a commit's diff too) and abbreviates each comparison, for
example `a3f21c89 vs Work`. The eight digits identify the commit (`Empty` before the first commit). `Stgd` means staged and `Work`
means working. A star marks a version with unsaved edits. A narrow pane shows
the active comparison and its tab number when there is room.

- A comparison without changes says so; it never switches by itself.
- A change that you staged and then undid in the file is not visible in
  Committed ↔ Working. The subtitle says so, and names Committed ↔ Staged.
- In the built-in view of a working file, `x` in Row takes the other side's lines
  into the side being edited, and Ctrl+S saves that side. That is how lines are
  staged, unstaged and discarded: which it is depends on the comparison and the
  side. Space in Files stages the whole file as always.
- Git's own diff of the same comparison is shown for a binary file, a symlink, a
  file with a Git filter such as Git LFS, and a file of which only the name or
  mode changed. It can't be edited.
- Submodules and conflicted files without the merge view are shown by Git's own
  diff.

#### Typing in the diff editor

Enter in the built-in view of a working file opens the diff editor on the side
being edited: the working file in Committed ↔ Working, the staged version in
Committed ↔ Staged, and in Staged ↔ Working the working file (F6 switches). The
caret follows the selected row or text position. The editor shows the whole
file with the edits and the diff around the text.
A commit's diff has no editor, and Enter does nothing there.

Typed letters, digits, symbols and spaces are text, whatever they mean elsewhere.

| Keys | Action |
| --- | --- |
| Enter | New line |
| Tab, Shift+Tab | Indent, unindent the selected lines or the cursor's line |
| Backspace, Delete | Delete the character before, after the cursor |
| Ctrl+Backspace, Alt+Backspace, Ctrl+W | Delete the word before the cursor |
| Ctrl+Delete, Alt+D | Delete the word after the cursor |
| Arrows, Home, End, Page Up, Page Down | Move the cursor |
| Ctrl+Left, Ctrl+Right, Alt+Left, Alt+Right | Move by word |
| Ctrl+Home, Ctrl+End | To the start, to the end of the file |
| Shift with any of the above | Extend the selection |
| Ctrl+A | Select all |
| Ctrl+C, Ctrl+X, Ctrl+V | Copy, cut, paste the selection through the clipboard; with no selection, Ctrl+C and Ctrl+X do nothing |
| Ctrl+Z | Undo the last change of the side being edited |
| Ctrl+Y, Ctrl+Shift+Z | Redo |
| Ctrl+S | Save the side being edited, and stay in the editor |
| Alt+[, Alt+] | Previous, next change without leaving the editor |
| Alt+B | Select the whole change, including gaps, or clear the block |
| Alt+X | Take the other side's version of the current row, selected whole lines or selected block |
| F5 | Refresh: read the sides from disk again; the edits, the caret and the scroll stay |
| F6 | Switch editing sides at the matching line in Stgd vs Work. To inspect a read-only side, press Escape then F6 |
| Escape | Back to the diff, with the edits kept and unsaved |

- In side-by-side Edit, taking one row replaces its counterpart in place,
  keeping the surrounding rows in order.
- Alt+X makes a single unsaved edit that Ctrl+Z undoes. A partial text
  selection is refused. On a deletion, Alt+B followed by Alt+X restores
  the missing lines. Ctrl+X still cuts text. The Alt shortcuts need a
  terminal that reports the modified keys distinctly.
- Clicking a line number selects the line including its line break.
- The other Ctrl and Alt keys, and the function keys other than F5 and F6, do
  nothing while the editor has the focus, so no global command runs from it.
- The mouse places the cursor with a click, selects a word with a double click,
  extends the selection with Shift+click or a drag, and the wheel scrolls the
  view without moving the cursor. The next key brings the cursor back into view.
  In Staged ↔ Working a click on a column switches to that side.
- A paste of several lines, or the text of a terminal paste, is one change: one
  undo takes it back, and it is not indented.
- Escape keeps the edits. The diff then selects the row of the line the cursor
  is on, at the same place on the screen where possible. Enter in the diff goes
  back into the editor with the same text, and keeps the cursor and its column
  when that line is still selected.
- Leaving the editor for the Files panel, another tab of the main view, or the
  repository's other views asks the question about unsaved edits, the same as the
  view does, and Keep editing returns to the editor where it was. Going back to the diff with
  Escape never asks. A popup over the editor is not leaving it.
- Each side has its own undo history. Undoing a saved change makes the side
  unsaved again.
- `z u` and `z r` in the diff work on the same edits, also after Escape.
- The editor has the title, the tabs and the subtitle of the diff it was opened
  from. Its subtitle lists the sides with unsaved edits, as the view's does.

#### Editing a working file in the built-in view

- `x` takes the other side's content for the selected rows (a line, a range or
  a hunk) as an unsaved edit to the side being edited. That side is the working
  file in Committed ↔ Working, the staged version in Committed ↔ Staged, and in
  Staged ↔ Working the working file until F6 switches to the staged version.
  In a side-by-side comparison, a take replaces the selected row in place.
  Nothing reaches the file or the index until Ctrl+S saves the side.
- `z u` undoes the last edit of that side, and `z r` redoes it. Outside a working
  file's view they do nothing.
- Ctrl+S saves the side being edited. It is crossed out when that side has no
  unsaved changes. Saving keeps the undo history.
- A working file is saved in place, so it keeps its owner, group, mode and
  links. A file or directory that a save creates gets Git's permissions less the
  umask, and as root the owner that a
  [copy](#copying-and-deleting-files) would give it.
- If the side changed on disk or in the index since the view read it, Ctrl+S
  asks: overwrite it with your edits, reload it and lose your edits, or keep
  editing.
- The subtitle names the side being edited, lists the sides with unsaved edits,
  and warns when saving a side would delete the file from the disk or the index.
  That happens when `x` empties a file that the other side does not have, such as
  an untracked file; otherwise an emptied file stays as an empty file.
- Leaving the view with unsaved edits asks one question per side with edits.
  The options are save, discard, or keep editing, and Save is selected
  first. Nothing is done until every side is answered. Keep editing brings back
  the same file, comparison, focus and line.

### Resolving conflicted files

On conflicted files in Files, `x` opens a menu that takes a whole side of the
file. Enter, Space and `v r` open the same menu on a conflict that has no
markers. The menu title names the file, or says how many files are selected.

- `j` **Use the version of** the branch or commit of the current side, and `k`
  **Use the version of** the incoming side. Each names the branch where it has
  one, and otherwise its commit as an eight-character ID and subject. Where a
  side has no version of the file, its item reads **Delete the file, as X did**
  or **Delete the file, which X does not have**, and it deletes the file.
- `m` **Resolve in the merge editor** opens the merge editor, for one selected text
  conflict.
- Several selected files take the same side for each. Where a side deletes a
  file, the menu shows `N files will be deleted.` on the item.
- A file that was edited since the conflict asks first: `The file has been
  edited since the conflict. Those edits will be lost.` Cancel keeps the edits.
- A selection that mixes conflicted and other files does not open this menu.
  It offers Discard, which says that each conflicted file goes back to the
  version of the current side, and that files with no version there are deleted.
- Once the last conflict is resolved, lazygitk asks whether to continue the
  operation.

### Four-version merge editor

Select a text conflict in Files to preview it in pane 0. Enter or `v r`
opens that preview in Full with the first unresolved region selected and
focus in Final. Use `0`, `v d` or a click to focus it at its current size.
In Row, `-` brings the list back and `+` enlarges the editor. Leaving the
editor restores your previous screen mode and file selection. You can also
open an unmerged file after removing its markers. Submodules keep their own
resolution menu. For an external tool use `e m` in Files or in Row during live
resolution.

**Base**, **J** and **K** are read-only. Their identities stay fixed even
when their positions change. During a live operation they are Git's index
stages 1, 2 and 3. The headers show eight-character commit IDs and branch
names where known. An unknown live input shows a blob ID when its commit
cannot be verified. **Final** is editable only when it is **Work**.

#### Resolving a file

For a starting version, press `x j` or `x k`. The whole-conflict take resolves
that region immediately. Stay there to edit or compare it, or press `]` for
the next unresolved region. Use `c` to select the original region again,
including after changing its contents. A check mark in the gutter identifies
a resolved region. Ctrl+Z can bring back the unresolved placeholder.

For example, take J with `x j`, press Enter and edit Work. Alt+K can bring
over a line from K while you type. To insert lines elsewhere, leave Edit,
position the cursor on the destination in Final, press F6 to focus an input,
select its lines and press `x i` or `x a`.

| Keys | Action |
| --- | --- |
| `[`, `]` | Previous or next unresolved conflict, or change when there are no conflict regions |
| `{`, `}` | Previous or next original conflict, including resolved ones |
| `(`, `)` | Previous or next change, including automatic changes |
| `j`, `k`, arrows | Move by line. Shift+Up/Down or `K`/`J` extends the range in Row |
| `c`, `b` | Select the containing conflict, or toggle a change block |
| F6, Shift+F6 | Move focus through the visible versions |
| Shift+Enter | Inspect the focused version's commit information |
| Space | Toggle Row and read-only Text. In Text select and copy with Shift and Ctrl+C |
| Enter | Edit Work. On an unresolved placeholder choose a starting version first |
| `x j`, `x k`, `x b` | Replace the selected region in Work with J, K or Base |
| `x J`, `x K` | Take both versions, starting with the uppercase choice |
| `x d` | Delete the selected region |
| `x i`, `x a` | Insert selected input lines before or after the retained Final cursor |
| Alt+J, Alt+K | Take J or K in Row or Edit |
| Alt+X, Alt+B, Alt+[, Alt+] | Take menu, block selection, previous or next region while editing |
| Ctrl+Z, Ctrl+Y | Undo or redo a take or text edit |
| Ctrl+S | Save Work, retaining untouched marker regions exactly |
| Escape | Clear a selection, leave Edit, leave a pair, or go back. Unsaved changes offer Keep editing, Save or Discard |

Each take is one unsaved edit. Resolve a placeholder before replacing just
part of it. If marker boundaries cannot be matched safely, the editor
reports the problem at the line where they break. If the working file changed
on disk since the editor read it, Ctrl+S asks **File changed**: Overwrite it
with your edits, Reload it and lose your edits, or Keep editing, as Escape
does. Leaving with unsaved edits and Save asks the same
question, and Overwrite then leaves the editor. Reload keeps the editor open
on the file from disk. A save is refused, with the reason in an error toast,
when the file's entries in the index changed outside the editor. Saving with no unsaved changes
says so. Saving the last resolution leaves the editor open.
Stage in Files and continue the operation separately. The existing automatic
staging setting still applies if explicitly enabled.

Some files cannot be opened in the editor, and the reason is shown instead:
a conflict that is a symlink or a submodule, a binary file, or a file whose
conflict markers are damaged. Symlink and submodule conflicts are resolved in
Files, where `x` takes one side.

#### Layout and comparison

The preview starts with J and K above Final (`H`). Maximizing keeps the
layout. Press `\` for the picker, which opens on the current layout.
Move with the arrows to preview each arrangement in a diagram beside the
list. Narrow terminals keep the text descriptions and hide the diagram.
The picker and take menu distinguish the uppercase choices shown here.
Your last multi-pane choice carries over to the next file.

| Key | Arrangement |
| --- | --- |
| `h` | Base above J and K, Final below |
| `H` | J and K above Final |
| `v` | Base beside a stack of J and K, Final on the right |
| `V` | J and K stacked beside Final |
| `j`, `k` | Quadrants, Base top left and Final bottom right. The chosen input is top right |
| `t` | J, Base and K above Final |

Thin rules divide the panes. The highlighted heading identifies the focused
version. Click to select a visible line in place. The wheel scrolls without
changing your selection. Jumping to another conflict centers it where possible.
Code uses the built-in diff colours and syntax highlighting.
With Base hidden, J and K include removed Base lines inline. Drag separators
or choose `\ r`, Tab between dividers and use the arrows to resize. Enter
finishes resizing. `\ 0` restores the current layout's proportions. Each
layout remembers its proportions for the session.

The picker also offers `1` Base vs J, `2` Base vs K, `3` Base vs Final,
`4` J vs K, `5` J vs Final and `6` K vs Final. Escape restores the most
recent multi-pane layout. A pair without Work is read-only.

Use `r b`, `r j` or `r k` to choose Final's highlighting reference. Tab,
Shift+Tab, focusing an input and taking its changes leave it alone. A pair
compares its two visible versions.

#### Reviewing a merge

Press `d m` on a two-parent merge in Commits, or on one of its files in
Commit files. The picker shows each hash, branch and subject on one line,
shortening long subjects with an ellipsis. Choose
`m` for the recorded result, `c` for another commit or `w` for Work.
J and K are the first and second parents. Historical review requires a
single merge base. It treats marker-looking text literally. A commit that is
not a merge, or has more than two parents, and a merge with no common history
or several merge bases, cannot be reviewed, and the reason is shown.

`c` suggests the commits made after the merge, oldest first, each with its
short hash and subject. Typing keeps the commits whose hash or subject
contains the text, ignoring case, and the list shows up to 300 of them.
Pick one, or confirm a commit hash, branch or tag that you typed.

From Commits, the merge file tree replaces the commit list. Selecting a
file previews it in pane 0. Enter opens it in Full. Escape returns to the
tree, then to the commit. Starting on one file skips the tree.
The first two status characters
show additions, modifications, deletions or no change relative to Base.
The third shows whether Final equals J, K, both (`=`), Base (`B`) or none
(`*`).

Above the files, J and K show the parents, and F shows Final when it is not
the merge commit: its short hash and subject, or `Working tree`. The rows
scroll with the list, can't be selected, and stay when a filter hides every
file.

Use `w s` to filter the merge file list. Each parent row shows the short
hash, branch if available and as much of the commit subject as fits on
one line. The counts reflect the current `w g` glob.
Empty categories are disabled. The active category appears in the list title.

| Category | Initial view |
| --- | --- |
| Final differs from J | J vs Final |
| Final differs from K | K vs Final |
| J and K both differ from the base | Last multi-pane layout |
| Final differs from both J and K | Last multi-pane layout |
| The merge commit differs from Git's automatic merge | Last multi-pane layout |
| Final differs from the merge commit (when using another Final) | Merge vs Final |

The auto-merge comparison uses Git's reconstruction of the recorded merge.
It cannot prove which conflicts the author encountered. A layout you pick
with `\` stays in use across files in that category. Returning to All files
restores the layout from before filtering.

In the list, Escape clears text search first, then the category and glob
in reverse order of application. Another Escape returns to the commit, after a
confirmation.
When a filter hides the selected file, the first visible file is previewed.

With another Final, `r m` compares against the recorded merge and `\ 7`
shows that pair. In the pair, `x m` can take the recorded merge into Work.

### Commits, Reflog and Sub-commits

There is no undo for a reset, a checkout or a drop. The Reflog pane lists where
HEAD was, and from there `s h`, `s m` and `s s` reset the checked-out branch to
the selected entry, `s d` detaches HEAD at it, `s c` checks it out as a branch
with a name you give, and `n b` creates or moves a branch to it.

Before a reset runs, its question says what it does: which commit the branch
goes to, what the index and the working tree keep or lose, and how many
commits would become unreachable from any branch. When the commit, the branch,
the files or the state of a merge change while the question is open, the reset
does not run on the old answer; it asks again with the new facts. In a merge, a
soft reset is refused, since Git refuses it too. When there is nothing to
reset, a message says so and nothing is asked.

| Keys | Action |
| --- | --- |
| Enter, `v d` | Show the files the commit changed |
| `v f` | Show all files at the commit |
| `d m` | [Review the merge](#reviewing-a-merge) |
| `d w`, `d b`, `d c`, `d d`, `d p` | Built-in comparison with the working files; the changes since this commit split from the current branch; another commit, branch or tag, typed; the two commits selected with Space or a Shift range; the previous commit |
| `s c` | Check out the commit on a branch: a name prompt that lists the branches already at the commit first; a new name is created there, and a name that points elsewhere is moved here after a warning that says how many of its commits become unreachable |
| `s d` | Check out the commit as a detached HEAD |
| `n b` | Create or move a branch here without checking out |
| `s h`, `s m`, `s s` | Hard, mixed or soft reset of the checked-out branch to this commit, asked about first as described above. A hard reset's review lists the untracked or ignored files that it would overwrite or remove, and approval is needed before it runs. Submodules with changes are [asked about](#submodules) first |
| `r` | Rebase the checked-out branch onto this commit |
| `g c` | Combine the selected commits |
| `n t`, `n w` | New tag here; new worktree |
| `e b` | Open the commit in the browser |
| `t l s` | Select the commits of the checked-out branch that no main branch has, down to its last merge; in Sub-commits, those of the branch shown. Not in Reflog, nor in the list of a collapsed row's commits |
| `w v` | Show the commit in Commits (Reflog, Sub-commits) |
| `t c` | Clear the selection, including commits that a filter hides; the cursor and any log filter stay |
| `y h`, `y i`, `y s`, `y m`, `y b`, `y u`, `y a`, `y t`, `y d` | Copy full hash, short hash, subject, message, body, URL, author, tags, diff |

Commits only:

| Keys | Action |
| --- | --- |
| Space | Add the commit to the selection, or remove it; on a Shift run, toggle the whole run |
| Escape | Cancel a lone Shift run; otherwise remove the log filter, then clear the selection |
| F2, `e r` | Reword; reword in the editor |
| `g e p` | While a rebase is paused: pause again after this commit |
| Delete | Drop: the question names the commit or the number of commits, and says how many commits after them will be rebased and which of those are pushed; a merge also says which of the commits it merged leave with it |
| `a` | Amend this commit with the staged changes |
| `<`, `>` | While a rebase is paused: move the commit up, down (`,` and `.` do nothing) |
| `g i` | Start an interactive rebase: a menu offers all commits of the branch, or from the selected commit |
| `g r p`, `g r b` | Mark as pick; mark as rebase base |
| `g e a` | Commit attribute options (author, co-author) |
| `g v c` | Revert |
| `g v n` | Revert without committing: the changes are staged, and Files gets the focus |
| `b f` | Fast-forward the local branch at this tip to its tracking branch. Choose one if several share the tip. On a commit without a local branch, the `b` menu shows why it is unavailable |
| `g m n` | Move unpushed commits to a new branch |
| `g b` | Bisect options |
| `e p v` | Open the pull request |
| `t l o` | Log options |
| `w s` | Switch the [simplified graph](#the-simplified-graph) on or off |
| Right, Left | Expand a row of the simplified graph, or collapse it again |
| Enter on a row | List the commits of a row of the simplified graph |
| `w a`, `w d` | Show only the selected commits and their ancestors, or their descendants |
| `w b` | Show branch / tag: only a branch or tag at this commit and its history (a menu asks which when several are here) |
| `#` | Go to a branch, tag or commit: a prompt lists local branches, remote branches and tags, filtered as you type, and accepts any revision |

### Commit files

| Keys | Action |
| --- | --- |
| Enter | Show the file's diff |
| Space | Does nothing |
| `d m` | [Review this file in a merge](#reviewing-a-merge) |
| `d w`, `d p`, `d c` | Built-in comparison with the working file, the previous commit, or a typed commit, branch or tag |
| `e d f` | Difftool against any working file you choose |
| `w g` | Include or exclude files by pattern, including in comparison lists |
| `g v f` | Restore whole files in the working tree, preserving the index |
| `?`, then Discard | Remove this file's changes from the commit, with confirmation. It has no key, since it rewrites the commit; the `?` palette runs it, and says why when it can't |
| `e e`, `e o` | Edit, open |
| Left, Right; `t t t`, `t t c`, `t t e` | Tree navigation and view, as in Files |
| `y n`, `y p`, `y f`, `y c`, `y d` | Copy name, path, absolute path, content at the commit, diff |

### Branches, Remote branches and Tags

| Keys | Action |
| --- | --- |
| Enter | Show the commits |
| Space | Add the row to the selection, or remove it; with Shift, a run joins it. See Selecting several branches or tags |
| `t c` | Clear the selection |
| `w a`, `w d` | Show the selected refs, or the selection, with their ancestors, or their descendants, in Commits |
| `s c` | Switch to the branch; for a remote branch, to its local branch, creating it to track the remote one if needed. On a tag, the name prompt as for a commit |
| `s d` | Check out its commit as a detached HEAD |
| `n b` | Create or move a branch at its commit without checking out; on a tag, at the commit it points to (an annotated tag is peeled) |
| `r`, `m` | Rebase the checked-out branch onto it; merge it into the checked-out branch |
| `s h`, `s m`, `s s` | Reset the checked-out branch to it (Branches) |
| `n w` | New worktree |
| Delete | Delete, with local, remote or both choices where they apply; with a selection, all of it |
| `d w`, `d b`, `d c`, `d d` | Built-in comparison with the working files; the changes since the branch split from the current branch; another commit, branch or tag, typed; the two branches (or remote branches or tags) selected with Space or a Shift range. See Comparing versions and Selecting several branches or tags |
| `e d d` | External diff tool |
| `y n` and the commit copy keys | Copy the name, or details of the commit it points at |
| `w b` | Show only this branch or tag and its history, in Commits; a local branch with its tracking branch |
| `w v` | Show its commit in Commits |

Branches also: F2 rename; `b f` fast-forward the selected branches to their tracking branches; `b t` tracking branch menu; `n t` new tag; `e p c`, `e p o`,
`e p v` create pull request, its options, open it; `y r` copy its URL; `g m n`
move commits to a new branch; `g y` git-flow; `t s o` sort order. Remote
branches: `b t` track with the current branch, `t s o` sort order. Tags: `p` push the tag,
`n t` new tag.

A pull request is made from the remote branch of a branch. A branch that does
not track a remote branch has its pull request commands disabled, and the
reason names it: "`feature` doesn't track a remote branch. Push it first." The
copy of a pull request's URL needs the branch on origin, as the last fetch
knows it; otherwise it says "`feature` is not on origin. Push it first."

Deleting tags offers local, remote or both, as for a range. The menu's title
names the tag, or says how many are selected, and with several a prompt lists
their names. Before the menu opens, lazygitk counts the commits that deleting the
tags here would leave unreachable from any branch or tag; the status line shows
`Checking v1.0` meanwhile. When there are some, the menu says how many. Escape
stops the count, and then no menu opens. The count includes the selected tags
that a `/` filter hides. Choosing a remote starts the deletion at once, without a
confirmation, and then `Deleted v1.0 on origin` is shown. For both, the local tags
are deleted after the remote ones.

### Other panes

| Pane | Keys |
| --- | --- |
| Remotes | Enter branches; `f` fetch it (after the review below, if any); `n r` new remote; `n f` add a fork remote; F2 menu of URLs and name ([Remotes](#remotes)); Delete remove |
| Stash | Enter files; `v d`, `v f` changed or all files; `g s a` apply; `g s p` pop; Delete drop; F2 rename; `n w` new worktree |
| Worktrees | Enter its commits; `s w` switch to it; `n w` new; `e w` open in editor; F2 menu to move, lock or unlock, and repair ([Worktrees](#worktrees)); Delete remove |
| Submodules | Enter enters it; `n s` new; F2 edit URL ([Submodules](#submodules)); Delete remove; `g u s`, `g u i`, `g u b` update, initialize, bulk options |
| Status | `s r` recent repositories; `s n` open a repository by path; `n c` [clone](#repositories), `n r` create a repository; `n d` [compare directories](#comparing-directories), `n f` [compare two files](#comparing-two-files), `n s` [compare typed text](#comparing-typed-text); Enter focuses the main view; `e a` edit config; `t l n`, `t l p` all-branch logs |

`g u s`, here and in Files, checks out the commit that the parent's index
records, in the submodule and those below it, initializing it if needed. It
never forces: when Git refuses, its error is shown. It then puts them on a
branch by the rules under [Submodules](#submodules). When the move would leave
commits on no branch, in the submodule or in one below it, it names them and
asks first.

### Prefix menus

| Group | Entries |
| --- | --- |
| `v` inspect | `d` changed files or diff, `f` all files, `b` blame, `r` resolve, `s` enter submodule |
| `e` external applications | `e` edit, `o` open, `b` browser, `w` worktree, `a` edit config, `m` merge tool, `d` difftool (`d` current diff, `f` chosen file, `w`/`p`/`s`/`c` like built-in comparisons), `c` commit, `r` reword, `p c`/`p o`/`p v` create, manage or open pull request |
| `d` diff and merge | `w` working files (HEAD in Files), `b` changes since split from the current branch, `c` another commit, branch or tag, `d` the two selected commits, `p` previous commit, `s` staged version (Files), `r` reverse two commits, `m` review a merge |
| `s` switch and reset | `c` check out, `d` detached HEAD, `h` `m` `s` hard, mixed, soft reset, `w` switch worktree (Worktrees); in Status only `r` recent repositories and `n` open a repository by path |
| `n` new | `b` branch here, `t` tag, `w` worktree, `r` remote, `f` fork remote, `s` submodule; in Status only `c` clone a repository, `r` create one, `d` compare directories, `f` compare two files and `s` compare typed text |
| `c` cherry-pick and continue | `p` cherry-pick the selection, `n` cherry-pick without committing, `c` continue |
| `z` undo | `z u` undo, `z r` redo, for the edits in a working file's built-in view; `z u` also takes back a pick in a merge conflict |
| `y` copy | `n` name, `p` path, `f` absolute path, `c` file content, `h` hash, `i` short hash, `s` subject, `m` message, `b` body, `u` URL, `a` author, `t` tags, `d` diff, `w` all files' diff, `r` pull request URL, `y` confirmation text |
| `b` branch | `f` fast-forward to the tracking branch, `t` tracking branch menu (Remote branches: track with the current branch) |
| `g` Git | `c` combine, `l` advanced pull, `i` interactive rebase, `b` bisect, `o` merge/rebase options, `y` git-flow; `v f`/`v c`/`v n` restore file, revert commit, revert without committing; `r p`/`r b` pick, rebase base; `m n` move commits to new branch; `e n`/`e a`/`e p` commit without hooks, commit attributes, mark for editing during a paused rebase; `s s`/`s o`/`s a`/`s p` stash, stash options, apply, pop; `h s`/`h u` stage, unstage; `h c`/`h p`/`h b` conflict options, pick hunk, pick both; `u s`/`u i`/`u b` submodule update, init, bulk; `z u`/`z w` upstream reset, working-tree reset |
| `t` view and tools | `d` diff display: `w` whitespace, `+`/`-` context, `a` whole file in the built-in view, `s` layout (automatic, side by side, inline), `>`/`<` rename threshold, `m` detect moved and copied lines (in the blame); `t` tree: `t` toggle, `c` collapse all, `e` expand all; `l` log: `n`/`p` all-branch logs, `o` log options, `c` command log options, `s` select branch commits; `s o` sort order; `a` app: `u` check update, `s` suspend, `q` quit without changing directory, `g` game; `n`/`p` next/previous: `h` hunk, `f` file, `c` conflict, `d` diff pane, `j` jump to file; `h r` range selection in lists; `[` and `]` previous, next tab or comparison |
| `w` filters | `a` ancestors, `d` descendants of the selected commits (Commits); `b` branch / tag (Commits, Branches, Remote branches, Tags); `v` show in Commits (Branches, Remote branches, Tags, Reflog, Sub-commits); `s` file status (Files), `g` file globs (Files and Commit files); from any pane `p` filter the log by path (prefilled with the selected file), `u` by author (prefilled with the selected commit's author), `m` by message, `t` by added or removed text, `c` clear the log filter (while one is active) |

## How behaviour differs from upstream

### Nothing happens on its own

- Automatic fetch, periodic file refresh, branch forwarding and automatic
  staging of resolved conflicts are off. Opening or switching a repository
  never fetches. When automatic fetch is turned on, it skips any remote whose
  fetch refspecs write into local branches, since it cannot ask first; a
  notice names that remote once per session, and `f` reviews its refspecs.
  Turning off automatic staging also turns off the automatic continue-merge
  prompt that follows it. Configuration can turn any of these back on.
- The commit log shows every branch's history (`git.log.showWholeGraph:
  true`); set it to `false` to show only the current branch. A commit of another
  branch has the colour of its own state: in a main branch, pushed (a
  remote-tracking branch has it), or not pushed.

### Actions stay in their pane

- A checkout, a new branch, a fork remote's checkout, a stash
  apply or pop all leave the focus
  in the pane where they started. Upstream jumps to Branches, Files or Commits.
  `gui.switchToFilesAfterStashPop` and `gui.switchToFilesAfterStashApply` are off
  by default and can be turned on.
- After a checkout, the cursor in Commits is on the checked-out commit, also
  when the log lists other branches above it.

### Browsing a commit's files

- While you move through this or any other list, the main view keeps what it
  shows. It loads the selected item once the cursor has rested for 0.2 seconds.
- Enter on a commit in Commits or Sub-commits, or on a stash entry, lists the
  files it changed. Enter in Reflog lists the commits up to the entry, and Enter
  on one of those its files. `v` opens a menu: `d` lists the changed files,
  `f` every file at the commit (for a stash entry, the working tree as
  stashed). Untracked files saved with `git stash -u` are not in either
  listing; the stash's page lists them (see [the stash page](#the-stash-page)).
- The full listing (`f`) needs one commit; with a range selected it is
  crossed out. Files the commit changed keep their status letter, and files it
  deleted are listed as D; unchanged files have a blank status. Directories start
  collapsed on every entry, and collapsing them does not change the
  changed-files listing's directories.
- In the full listing, a selected file shows its contents at the commit in
  the main view instead of a diff. A file the commit deleted shows its
  contents before the commit, and the title says so. A binary file shows a
  one-line note.
- A selected directory (or the root) shows its entries at the commit, as a
  directory listing: subdirectories first with a trailing `/`, then files with
  their sizes, and the status letter of each entry the commit changed or deleted.
  A selected submodule shows the commit it records, with its subject when the
  submodule is checked out, and the previous commit when this commit changed
  it. In the changed-files listing (`v d`), directories and submodules show diffs.
- File contents are syntax highlighted, with line numbers, by a built-in
  highlighter in the theme's Catppuccin colours (Mocha on a dark terminal,
  Latte on a light one). The language comes from the file name, and for a script
  with no name of its own, from its first line (`#!/usr/bin/env python3`). Names
  are matched without regard to case, and `go.mod`, `go.work`, and the XML and
  JSON formats that chroma misses (`.props`, `.slnx`, `.ipynb` and others) are
  known. An unknown type is shown as plain text with line numbers. In an editor
  the language is found when it opens, so typing does not change it. AsciiDoc
  files (`.adoc`, `.asciidoc`, `.asc`) are highlighted too, the code of their
  `[source,go]` blocks in its own language. A large file is shown at once,
  and some of its colours may follow a few seconds later. `t d l` chooses another
  language for a file (see [the diff views](#diff-views)).
- A changed file's diff is drawn by the built-in view. It shows one file: both sides' line numbers, the changed words, and a row for
  each run of unchanged lines that is folded away. Both versions of the file are
  read, so a binary file is shown as Git's diff instead, and so is a symlink, a
  file with a Git filter such as Git LFS, and a file of which only the name or
  mode changed. `t d +` and `t d -` set the context around
  each change, `t d a` shows the whole file, and `t d w` ignores whitespace
  (line endings included, as in Git's `--ignore-all-space`), all for the
  session. `t d a` is crossed out unless the built-in view shows the file, and
  does something else in [the commit view](#the-commit-view). `]`,
  `[`, `y d` and `e e` act on its rows as they do on Git's diff.
- `t d s` chooses the built-in view's layout for the session, and cycles it:
  automatic, side by side, inline, and back to automatic. The `t d` menu names
  the current one, and a toast names the new one. It is crossed out unless the
  built-in view shows the file.
- `t d l` chooses the language that a file's text is coloured as. The menu opens
  on the language that is chosen now, or on "Detect automatically", which is first
  and shows the language that would be detected beside it. Then comes "Plain
  text", then the languages in alphabetical order. Typing filters the list, Enter
  chooses, and Escape closes it. The choice applies to every file with the same
  extension in the repository, or to every file with the same name when it has
  none (`Jenkinsfile`), and all of them are coloured again at once. The
  choices are remembered for the repository in `LAZYGITK_SYNTAX_LANGUAGES` in its
  Git directory, so every worktree of it has them. "Detect automatically" removes a
  choice. The key works wherever a file's text is coloured: a file's diff, the file
  under the cursor of a commit's page (the page must be focused, as Enter needs),
  the contents of a file, a blame, and a comparison of two files outside a
  repository, where the choice is kept for the session only. The full-screen diff
  editor and the merge editor have no `t d l` of their own; they colour with the
  choices in force.
- Automatic uses side by side from 100 columns with wrapping (140 without), and
  inline when it is narrower, so `+` and `-` can change it. Side by side, the old
  side is on the left and the new side on the right, each with its own line
  numbers. With the default tab width, indentation consisting entirely of tabs
  across both sides uses two-column stops. Mixed indentation keeps four.
  Typing keeps the width chosen on entry. A removed line and the added line that replaces it share a row, a
  context line is on both sides, and a side with no line there is hatched.
  A line too long for its column wraps inside that column, and the other side
  is padded to the same height, so both stay aligned. With
  `gui.wrapLinesInDiffView` off, a long line is cut with an ellipsis instead.
  `j` and `k` move one screen line at a time, so a wrapped row takes a step for
  each of its lines. Every line of a row acts on the row: `y d` copies the
  row's removed and added lines once. In Staged ↔ Working, a click in a column
  makes that side the one the editing keys act on, as F6 does. A
  commit's diff is read-only, so `x` does nothing on its rows. Submodules are shown by Git's own
  diff, and directories by their page (below). Whole commits are shown by the
  commit view. `v f` keeps showing each file's contents, changed or not.
- In the full listing, `d w`, `d c`, `g v f`, `y c`, `e e`, `e o` and `w p` work
  on any file. `d p` and `e d d` need a file the commit changed: on an unchanged
  file they are crossed out with the reason.
- `w p` filters Commits to the commits that changed the selected file.

### The commit view

Commits, Sub-commits, Reflog and a range of commits show a page of their own
instead of a patch, titled `Commit`. A stash entry shows its own page of the same
kind (see [the stash page](#the-stash-page)); branches and tags
show the graph of their commits.

- At the top, laid out as by `git show`: `commit` with the full hash and the
  refs; for a merge, `Merge:` with its parents; `Author:` with the e-mail
  address; `Committer:` with their e-mail address and date, when they or their
  time differ from the author's, as after an amend or a rebase; and `Date:`,
  the author's. Then the subject in bold, the rest of the message and the notes,
  indented. With wrapping off their wrapped lines keep the indent. The names
  have the colours that Commits gives the authors, the dates a colour of their
  own, and the labels and the e-mail addresses are subdued. A range has a line
  naming its two ends instead. A date is `gui.timeFormat`, then the time with
  seconds and the offset that the commit records, then the age. A format that
  already shows the time or the offset does not get them again.
- Then the totals and one line per changed file: its status letter, its path
  (both paths for a rename), the lines added and removed, and a bar of `+` and
  `-` scaled as in Git's diffstat. A long path is cut on the left. Click a line
  to go to the file's diff.
- Then every file under a heading, drawn as the built-in view draws one file,
  with the same context, layout and whitespace settings (`t d +`, `t d -`,
  `t d s`, `t d w`). The page always shows the context, also while the whole
  file is chosen (`t d a`). A file is read only when you
  scroll near it, so the scrollbar is approximate until all is read. The header
  and the list appear first, then each file as it is ready. Search and jumps read
  what they need. Going far down a large commit takes a few seconds, mostly to
  highlight its long files.
- Focusing the page from the keyboard puts the cursor on the top line that is
  visible: the `commit` line, unless the page was scrolled. A click selects the
  clicked line.
- `}` and `{` move between files, `]` and `[` between changes, and `e e`, `y d`,
  `v b` and `t n j` act on the file under the cursor.
- A merge is compared with its first parent. A path filter limits the files.
- Instead of a diff, one line says why: a file with more than 1000 changed lines,
  a lock file, a file marked `linguist-generated` (these three with their
  counts), a binary file, a symlink, a file with a Git filter,
  a file of which only the name or mode changed. A submodule shows its old and
  new commit. A path with control characters is listed, without a link or diff.
- The focused page is reviewed as [a built-in diff](#reviewing-a-built-in-diff)
  is: Space switches between Row and Text, and the caret, Shift, the mouse, F6,
  `b`, `h` and `l`, Ctrl+A, Ctrl+C and `y d` work in each file as in its own
  view. With wrapping off, `h` and `l` scroll the columns of all files at once.
- The header, message, list, headings and notes are text too: the cursor moves
  over them by line in Row, and they can be selected and copied in Text.
- A Text selection stays within one file's diff, or within one such block (the
  lines above the first file; one file's heading with its notes). A range of
  rows may reach across files: `y d` and Ctrl+C copy all of it in page order,
  the text as shown and each file's lines as from its own diff, keeping the
  `+` and `-` when anything besides one file's diff is selected. While such a
  range is selected, Ctrl+C copies it in Row instead of quitting.
- Enter on a line of the file list goes to the file's diff. Enter in a file's
  diff, on its heading or on a note opens the commit's files (of both ends'
  commits, for a range) with that file selected and its diff focused, on the
  same line and side, in the same mode; a folded file opens at its first change.
  A filter that hides the file is lifted while it is open. A submodule has no
  file diff to open, and a notice says so. The hints bar shows what Enter does.
- `t d a` (and `~`) on a file's heading, note or diff, or on its line of the
  list, opens the file as Enter does (a line of the list opens it at its first
  change), showing the whole file. This turns the choice on for the session, as
  elsewhere; it is not turned off from the page. It is crossed out on the other
  lines and while the page isn't focused.
- After going to a file from the list, by Enter or a click, Escape goes back to
  the list at the line, scroll position and mode you left; the next Escape
  leaves as usual. A selection is cleared first. A click on a list line also
  focuses the page. Only the last such jump is remembered, also while you open
  a file from the page and return. It is forgotten when the page loses the focus
  or the pane shows something else. `}` and `t n j` remember nothing.
- Escape in a file opened this way returns to the page at the row, scroll
  position and mode you left. Leaving the file's diff otherwise (a pane number,
  a tab) forgets the way back.
- The page is read-only: nothing stages, discards or edits from it. To work with
  a commit's lines, open the file with Enter.

### The directory page

Selecting a directory in Files, the root included, shows a page of the directory's
files instead of Git's diff, as [the commit view](#the-commit-view) does for a commit.

- A bold heading with the directory's path; the root's is the name of the
  worktree's directory. Then the totals and one line per changed file, in Files'
  order, with its status letter, path, the lines added and removed, and the bar.
  Then each file's diff, with the built-in view's context, layout and whitespace settings.
- The tabs Committed and Working, Committed and Staged, and Staged and Working
  (Ctrl+PageDown, Ctrl+PageUp, `t ]`, `t [`, or a click) change the comparison,
  which Files shares. Where nothing changed, one line says `No changes between`
  the two sides.
- An untracked file is listed with `?` and all its lines as added. A conflicted file says `Conflict: not
  shown here`; Enter on it does what Enter does in Files. A submodule with
  uncommitted changes says so, and Enter enters it. Another repository or a
  worktree says so, and Enter selects it in Files.
- The page is read-only. `x` and Ctrl+S are crossed out with `Open the
  file with Enter to change it`. Space switches Row and Text. `e e` and `y d` act on the file or lines under the cursor, and `t d a`
  opens the file whole.
- Enter on a file's row opens that file in its own built-in working-file view, at
  the same line, side and mode. Escape there goes back to the directory's page at
  the place it was left. If there are unsaved edits, Escape asks first. If the
  directory no longer exists, Escape goes to Files.
- A refresh keeps the place, the selection and the scroll.

### The stash page

Selecting a stash entry shows a page of the entry's changes, titled `Stash`, as [the commit view](#the-commit-view)
does for a commit. Its heading is the entry's name, and its list has the files
the stash changed against the commit it was made on. Untracked files saved with
`git stash -u` follow them as new files, with `?` and all their lines as added.

- Enter on a file's line in the list, or in its diff, opens the stash's file
  in the Commit files panel, with its diff focused; Escape goes back to the
  page. An untracked file has no file of the stash to open, so Enter says
  `The untracked files of a stash are not listed on their own.`
- The page is read-only, as the commit view is. Its hints say
  `Open the file with Enter to work with its lines` where a stash's lines cannot be
  changed from the page.

### Stashing

`g s s` stashes the changes to tracked files. The stash menu (`g s o`) has five
choices: the changes to tracked files; the same, keeping the staged ones in the
files too; the changes to tracked files and the untracked files; only the staged
changes; and only the unstaged changes of tracked files. A choice that has
nothing to stash is disabled, and says why: `There are no changes to tracked files.`,
`There is nothing to stash.`, `There are no staged changes.` or `There are no unstaged
changes to tracked files.` Changes in submodules can't be stashed, so they don't count.

- The message of a stash is optional. Its input is titled `Message for the stash (optional):`.
- Apply and pop ask first. Git applies a stash without its index: a staged change
  comes back unstaged, but a new file comes back staged. The question says so
  only when that is the case. Pop drops the stash, unless there are conflicts;
  then the question says the stash will be kept.
- Drop asks for one stash, or for several, which are listed by their name and
  message, one per line.

### Directories of a commit's files

Selecting a directory in Commit files shows a page of the directory's files,
titled `Patch`, the root included. It is the same page as the directory page in
Files, for three things: a commit, a range of commits or a stash (the files
between the commit's parent and the commit), and a comparison of two commits or of
a commit with the working tree (as in [comparing versions](#comparing-versions)). A comparison keeps its own title.

- Its heading, totals, file lines and diffs are those of the directory page. The
  page is read-only, and Enter on a file's row selects that file in Commit files
  with its diff focused. Escape goes back to the directory's page at the place it
  was left.
- Where nothing in the directory changed, one line says `No changes between` the
  two sides. A comparison with unsaved edits in the working tree asks before
  Escape leaves it, as the directory page does.

### Blame

`v b` on a file in Files, on a file of a commit (Commits, Commit files), or on a
row of a focused diff opens the blame of the file: each line shows the short
hash of the commit that last changed it, its author, its date and its text. The
title says which version is blamed, such as `Blame: notes.txt (working file)` or
`Blame: notes.txt (4f608138 second)`. A line not committed yet shows as
`Not committed yet`.

Blame uses the entire main area in Normal, Half and Full. The subtitle
shows the selected line’s commit and subject. The hints bar follows the
cursor and omits commit actions on uncommitted lines. Use Shift+Enter for
the message or `w v` to inspect the commit in Commits.

The block cursor marks your position. Line numbers show when each line was
last changed. Deep yellow fades towards the background over five years on a
logarithmic scale. The scale uses the author date relative to today, even for
historical files. Green marks uncommitted lines. Attribution and line numbers
stay in place as the text scrolls sideways.

| Keys | Action |
| --- | --- |
| Arrows or `h j k l` | Move through the source, keeping the column across short lines |
| Home, End | First nonblank character (Home again goes to the start), end of line |
| Ctrl+Left, Ctrl+Right | Move by word |
| Page Up, Page Down, Ctrl+Home, Ctrl+End | Move by page or to the start or end of the file. Ctrl+Page Up and Ctrl+Page Down do nothing |
| Shift with movement keys, `J`, `K` | Extend the selection |
| Click, double-click, Shift+click, drag | Place the cursor, select a word, or extend the selection. Clicking attribution selects the line |
| Ctrl+A, Ctrl+C | Select all source text, copy selected text without attribution or line numbers |
| Shift+Enter | Show the hash, author, date and full message. Scroll with Page Up and Page Down, close with Escape. The same action is in `?` |
| `/` | Search the blame |
| Enter, `v d` | Show the changed files of the selected line's commit, with the file selected; Escape returns to the blame at the same line |
| `v b` | Blame the version before the selected line's commit, at the line the change came from |
| Escape | Clear a text selection, then step back through previous versions at the saved line and column. From the first version, return to the original pane |
| `w v` | Show the line's commit in Commits |
| `y h` | Copy the line's commit hash |
| `y d` | Copy the entire current line without its line ending |
| `e e` | Edit the working file at this line (working-file blames only) |
| `t d m` | Detect moved and copied lines, checked or not; kept for the session |
| `t d w` | Ignore whitespace, as in the diff views |
| `t d l` | Choose the language the blame's text is coloured as, as in the diff views |
| F5 | Draw the blame again from the repository; a working-file blame reads the file on disk again and keeps the line |

- `v b` is crossed out, with the reason, on a line of the commit that added the
  file, and where a shallow clone has no earlier history.
- A binary file shows a note instead of its lines.
- The blame of a file in Files is of the working file; when the file has unsaved
  edits in the built-in view, Lazygit asks before the blame takes the focus.
- Leaving the blame by a panel number or a mouse click on another panel clears
  it. The next blame starts from its own file.
- A file that a commit renamed is blamed under the path it had in that commit:
  Enter shows the rename, and `v b` on a line that the rename
  left at its old path goes to the old path's version before the commit. `e e`
  opens the blamed working file, whatever path the line's commit had it under.
- `v b` on a row of a focused diff blames the file the row is in, on the side the
  row shows: the new side for added and context rows, the old side for a removed
  row. It works with Git's own diff as well as the built-in view, for the unstaged
  and staged diffs of a file and for a commit's diff.
- A line that is not committed yet has, as its previous version, HEAD's version of
  the file under the path it had there.

### Comparing versions

- In Commits and Commit files, `d w` compares the selected commit with
  Working. `d p` puts the first parent on the left and the selected commit
  on the right. `d c` takes a commit hash, full or abbreviated, or a branch,
  remote branch, tag or other revision such as `HEAD~2`; the branches and tags
  are suggested as you type.
- `d b` compares the changes since the selected commit, branch, remote branch
  or tag split from the current branch: from their common base to the selected
  one. Nothing is asked. The title reads "feature since it split from master",
  with HEAD in place of the branch when HEAD is detached. It is refused, with
  the reason, when the selected branch is the current one, when the current
  branch already contains it, and when the two have no common history.
- `d d` compares the two selected items, picked with Space or given as the two
  ends of a Shift range. Two picked items are needed: a selection of another
  size is refused with its count. Related items (one contains the other) open
  at once, the older on the left. Diverged items are previewed first. In
  branches, remote branches and tags the checked-out branch is on the left when
  it is one of them, and otherwise the item higher in the list is. In commits it
  is the item lower in the list, which is the older.
- The row of a detached HEAD in Branches is compared as its commit.
- In `d c` and `d d` the descendant is on the right. When `d c` compares
  diverged commits, the selected one is on the left.
- In Files, `d w`, `d s` and `d c` put HEAD, the staged version or a typed
  commit on the left. Working is always on the right. Untracked files have
  no base. If the built-in tabs are visible, `d w` and `d s` select the
  matching tab and focus the diff.
- `d c` and `e d c` preview the pair every time, with the same sides, and `d d`
  previews a diverged pair. Check each side's name or short hash, author, date
  and subject. Press `s` to swap, Enter to compare or Escape to revise the
  input. Comparisons with Working open directly.
- Branches, remote branches and tags have `d w`, `d b` and `d c` for the
  selected ref. While a selection exists they are disabled with "Clear the
  selection first with t c.", and `d d` takes the selection instead.
- A commit or directory opens a list of changed files. Enter focuses a file's
  built-in diff. A single file goes straight to the diff. Escape returns to
  the list or, for a direct file comparison, to where you started.
  Use `d r` in the list or diff to reverse two commits.
- From a comparison list against Working, `x` takes whole files from the
  left into the working tree. In a two-commit list `x` is unavailable. Use `g v f`
  and choose left (`l`) or right (`r`). In ordinary Commit files, `g v f`
  uses the listed revision. For a directory, review the files underneath it.
  A rename can offer both destination paths.
- Review the source and destination before confirming. A missing source
  means deletion. Restoring replaces local edits on disk and leaves the
  index alone. The question lists what happens to each file, then says
  whether unstaged changes in a replaced or deleted file will be lost (an
  unstaged change of the executable bit counts) and whether staged changes
  stay staged. It names only what applies. Only regular files are supported. Conflicts and untracked
  destinations are refused. A failed batch stops at the first error and
  reports how many files were processed.
- A restored file keeps its permissions, with execute following the restored
  version. It keeps its group, and as root its owner. Another user's file is
  restored only if you can write it, and you become its owner (unless you are
  root). As root, new files and directories go to the user who ran sudo, or
  without sudo to the owner of the directory above.
- The file is written beside the destination and renamed over it, so a restore
  that fails leaves the old file whole. Where that is not possible (the group
  can't be given, or the directory doesn't allow making or renaming a file), the
  destination is written in place, and a failure part way leaves it partly
  written. There the mode of another user's file can't change, so a restore that
  needs that is refused.
- Set-user-ID and set-group-ID bits go when a restore changes a file, as with
  Git. A file that already has the content and mode isn't written.

### Comparing two files

With Status focused, `n f` compares two files on disk, editable on both sides.
It needs no repository and also works in the empty workspace.

- It asks for the left and then the right file. Both prompts list matching files
  and directories, and Tab completes their common prefix. Relative paths start at
  the worktree, or at the launch directory without a repository. The second
  prompt starts in the first file's directory. Escape there goes back to the
  first; Escape in the first cancels.
- A path that is not a readable regular file keeps the prompt open and says
  why. The same file twice, also through a link, is refused. So is a path with
  control characters.
- Unsaved edits of a working file are asked about before the comparison opens.
- The comparison has the screen to itself, and opens in the
  [diff editor](#typing-in-the-diff-editor) with the right file active. The
  title names both files and marks an unsaved one with `*`.
- Both files are read and written as they are, with no filters or line-ending
  conversion. A save keeps the file's mode and writes through a link to its
  target. It writes only if the file is as it was loaded or last saved;
  otherwise it asks whether to overwrite, reload or cancel. F5 reads both files
  again.
- Escape in the editor shows the reviewed diff, with `x`, undo, redo, copying
  and Enter back into the editor as for a
  [working file](#editing-a-working-file-in-the-built-in-view). Equal files say
  that they have the same content.
- Escape in the diff asks about unsaved sides, or else to confirm, and returns to
  Status. Quitting asks about unsaved sides too.
- Binary files show Git's `diff --no-index` and cannot be edited.
- Commands that act on the repository or go to a side pane are unavailable until
  you leave, and so are custom commands, difftool, blame and opening in an
  external editor. The command palette, quit, suspend, screen modes, the command
  log, copying, search, the diff view's options and F5 keep working. Background
  refreshes do not disturb the comparison.
- If an operation started before the comparison takes you to a side pane, as
  "View conflicts" after a merge does, the comparison is left first, asking
  about unsaved sides. Keep editing keeps it and stays where you are.

### Comparing typed text

With Status focused, `n s` compares two texts that you type or paste. It asks
for nothing, needs no repository and also works in the empty workspace. It
opens the editor on two empty sides, and everything about
[comparing two files](#comparing-two-files) applies, with these differences.

- A side without a file is named Untitled left or Untitled right. It is unsaved
  while it holds text. Each `n s` starts empty again.
- Ctrl+S on an unsaved side without a file asks "Save as", with the completion
  of the file prompts. Relative paths start where those of `n f` do.
- The prompt stays open and says why when the directory doesn't exist, the path
  is a directory or another thing that is not a regular file, or it is the
  other side's file, also through a link.
- An existing file is overwritten only after you confirm. Declining goes back
  to the prompt. A new file is not executable.
- After the save the side belongs to that file, as in `n f`. Its undo history
  stays. F5 reads it again and leaves a side without a file alone.
- Saving on the way out asks for the name too. Escape there keeps editing with
  the text of both sides, also of a side that you chose to discard.
- While a side has no file, Git has nothing to show for it. So the built-in
  view shows the comparison whatever its size. A file beside it that turns
  binary shows Git's diff, and the typed text is kept but not shown.

### Comparing directories

With Status focused, `n d` compares two directories. It needs no repository and
also works in the empty workspace.

- It asks for the left and then the right directory, as `n f` asks for files.
  Completion lists directories only. A path that is not a readable directory
  keeps the prompt open and says why, and the same directory twice, also through
  a link, is refused.
- The list of the paths that differ takes the place of the side panels, beside
  pane 0. Its title names both directories.
  `A` is only on the right, `D` only on the left, `M` differs. It says
  "Comparing…" while the directories are read, and "No differences" when there
  are none.
- Files differ by their bytes. Modes are not compared and renames are not
  detected. `.git` is never listed.
- Ignored files are left out, by the rules of the repository that the directory
  is in, and otherwise by its own `.gitignore` files. Tracked files are compared
  even when a rule matches them. A path is left out only when every side that
  has it ignores it. The directory that you chose is compared even when its
  repository ignores it. Nested repositories and submodules are compared file by
  file.
- A file that can't be read is listed as modified, and a message says how many
  there were. Sockets, pipes and devices are skipped. Nothing is written to the
  directories except what you save, copy or delete.
- The list moves, filters, searches, folds and switches between tree and flat
  view as other file lists do. Enter opens or closes a directory, and on a file
  focuses its diff. A directory shows how many files in it were added, deleted and
  modified. F5 in the list compares again and keeps the selected path.
- A file is shown, edited and saved as in
  [comparing two files](#comparing-two-files). On the side where it is missing,
  saving creates it and its directories. A saved entry gets its new letter at
  once. One whose sides became equal loses its letter and stays until F5.
- A symlink is compared by its target text and never followed. It, a file
  against a directory and a path with control characters show Git's diff and
  can't be edited. Showing a link that leads to a directory needs a recent Git.
  Git 2.51 works.
- Escape goes from the editor to the diff, to the list and to Status. In the
  list it first clears a range, search, glob or filter, and leaving the
  comparison is then confirmed. Leaving a file's diff with unsaved
  edits asks about them; Keep editing stays on the file. Where unsaved edits are asked
  about, that is the only question. Quitting doesn't ask to confirm.

#### Copying and deleting files

`x` in the list copies or deletes the selected files and directories, or a range
of them: Copy left to right (`r`), Copy right to left (`l`), Delete from left
(`L`) or Delete from right (`R`). An item with nothing to do is crossed out with
the reason. These actions are outside Git. **Nothing can be undone.**

- A directory stands for the files listed in it that the filters show. Ignored
  files, equal files and files that a filter hides are never touched.
- Every action is confirmed. The confirmation names the files (the first five,
  and how many more), the directory that changes, how many existing files are
  overwritten and how many selected files are left alone.
- A copy takes the files that exist on the source side. It never deletes. It
  creates missing directories. A link is copied as a link. Bytes are copied as
  they are.
- An overwritten file keeps its mode and group, and as root its owner. A new
  file gets the source's permissions. A new directory gets those plus your own
  access, less the umask. As root, new files, links and directories go to the user
  who ran sudo, or without sudo to the owner of the directory above; a setgid
  directory's group wins.
- A file of another user is overwritten only if you can write it, and you
  become its owner (unless you are root). Your own read-only file is replaced.
- A copy is written beside the destination and renamed over it, so a copy that
  fails leaves the old file whole. Other hard links keep the old content, and
  ACLs and extended attributes are lost.
- Where that is not possible, the destination is written in place instead: its
  directory is not writable or is sticky, the new file can't be given the group,
  or it is a setuid file of another user. The file keeps its owner, group, mode,
  ACLs and links, but the system clears the set-id bits of a file that you
  don't own. A copy in place that fails part way leaves the file partly
  written, and the message says so.
- A deletion also removes the directories that it leaves empty, but never either
  compared directory.
- Nothing is written or deleted below a link or a file, and a directory is never
  replaced by a file. A file that changed after the confirmation was asked is
  left alone. A failure does not stop the other files, and a message says how
  many failed or changed, with the first reason.
- The directories are then compared again, and the diff's undo history of the
  shown file is gone.

### External comparisons

- Press `e` before `d` to use Git's difftool for the same comparison
  (`e d w`, `e d p`, `e d s` or `e d c`, depending on the pane).
- The tool is the one Git would use. In GUI mode (`difftool.guiDefault`:
  `true`, or `auto` with a `DISPLAY` set; `--gui` and `--no-gui` override it)
  that is `diff.guitool`, then `merge.guitool`, then `diff.tool`, then
  `merge.tool`. Otherwise it is `diff.tool`, then `merge.tool`, as Git's
  difftool falls back to it. A configured tool launches at once, with no menu.
- With no tool configured, these comparisons and `e d d` first list the tools
  Git reports as available, instead of Git's "not configured" message and a
  guess. The menu is titled `Which diff tool should be used?` and says `None
  is configured in Git.`. Choose one, then `Only this time` (the default) or
  `Always, and save it as diff.tool in your global Git configuration`. Escape at
  either step launches nothing.
- Every launch names its tool to Git, so Git runs exactly that tool and never
  guesses another. A configured name that Git does not know fails with Git's
  own error in the terminal, and nothing else runs; set the tool with `git
  config` to one of the names `git difftool --tool-help` lists.
- `e d f` compares a historical file with any file in the worktree that you
  choose, including untracked, ignored or renamed ones. The historical version
  is a temporary read-only copy, removed when the tool exits. The difftool
  should return 0 on success; detached GUI tools must wait for their window.

### Merge tool

- `e m`, in Files and in the merge editor, opens the merge tool (`git mergetool`) on the selected
  conflicted files. Delete/modify and add/add conflicts count. Selected files
  without a conflict are ignored, and with no conflicted file selected `e m`
  does nothing. In the merge editor it acts on the file being resolved.
- Git runs the tool without its per-file prompt. Git stages a file it considers
  resolved, as `git mergetool` does; a file the tool leaves unresolved stays
  conflicted. Git's `.orig` backups are not kept unless `mergetool.keepBackup`
  is set in Git's config; an explicit setting of either value is respected.
- The merge tool is `merge.guitool` (in GUI mode, `mergetool.guiDefault`), then
  `merge.tool`. With none configured, the tools Git reports are listed first, as
  for the difftool above, and `Only this time` (the default) or `Always, and
  save it as merge.tool in your global Git configuration` follows. Escape at
  either step launches nothing. A configured tool is named to Git on every launch, and an
  unknown one fails with Git's own error, as for the difftool.
- Files refreshes when the tool exits, whether it succeeds or fails, so a file
  the tool resolved before it failed shows its new state.

### Branches and checkout

- `n b` creates a branch at the selection, or moves an existing one there
  after a warning showing the old and new commits, and how many of the branch's
  commits would become unreachable from any branch, without touching HEAD, the
  index or files. Branches checked out in any worktree cannot be moved this
  way; use reset for the current branch. On a remote branch the name prompt
  starts with the remote branch's name without its remote (`origin/feature`
  gives `feature`); it can be edited.
- F2 renames a local branch. The name prompt starts with its name, and Enter
  renames it at once, with no confirmation. Commits, the index and files stay;
  a branch checked out in a worktree stays checked out. Git keeps the branch's
  tracking settings, so a branch that tracks origin/x still does, and a toast
  says so. A name that another branch, or Git's configuration for it, already
  has is refused, and so is a branch that a rebase or other operation uses in
  any worktree.
- `s c` checks out without a second menu. A branch is switched to directly. A
  commit or tag is always checked out on a branch you name in a prompt (new,
  existing, or the current one), since several branches may point at it; `s d`
  gives a detached HEAD instead. Every checkout carries
  uncommitted changes when Git can. Files that would be overwritten, including
  ignored ones, block the checkout instead. Nothing is stashed or forced.
- `s c` on a remote branch with no local branch of that name creates a local
  branch that tracks it and checks it out, in one step: if the checkout is
  refused (a local change would be overwritten, a merge is in progress, or the
  remote branch moved since you selected it), no branch is created.
- `s d` refuses while a merge, rebase,
  cherry-pick, revert, sequencer operation or bisect is in progress, as named
  checkout does. Finish or abort the operation first, so its state is kept.
- Other new branches show the source and a tracking choice (Git's configured
  policy, none, or track the source) before they are created.
- `?` then "Checkout by name" (no key) asks for a name and reads it literally;
  it is never treated as a path, and nothing is stashed or forced. A local
  branch is checked out as `s c` does it, and wins over a tag or remote branch
  of the same name. `origin/topic` checks out that remote branch as `s c` does
  on it. A tag, or a commit ID or other revision that names a commit, is
  checked out detached as `s d` does. `-` is the previous checkout: the branch
  or commit HEAD was on before, read from its reflog.
  A name that matches more than one ref (for example a remote branch and a tag
  both called `origin/topic`) is refused; enter the full ref, such as
  `refs/tags/origin/topic`. A full ref that does not exist is refused. Any
  other name offers to create a branch with that name from the selected branch.
- Deleting a branch offers local, remote or both, and refuses a branch that is
  checked out or used by a rebase in any worktree. Its menu title names the
  branch, or says how many are selected. A deletion counts the commits that it
  would leave unreachable from any branch (tags, stashes and a detached HEAD do
  not count); when there are some, the confirmation says how many, after the
  question and before the lease. A local branch is deleted without a question
  when that count is zero. A remote deletion counts the commits of its
  remote-tracking branch, and a combined deletion counts the local and remote
  commits together. A remote branch is the one its local branch tracks, shown
  as `origin/topic`; a branch that tracks none, or tracks a branch that is not
  fetched here, has its remote choices crossed out with the reason. A remote deletion is refused, and the
  server branch kept, when it is no longer at the commit that was reviewed; a
  branch already gone on the server is removed from the remote-tracking refs
  without an error. For both, the remote branch is deleted first; a remote
  failure keeps the local branch. In the Remotes pane, `Delete` deletes that
  remote branch; if the fetch settings do not say which branch on the remote it
  stands for, it is refused with the reason. Remote names are never typed.

### Remotes

F2 on a remote opens "Edit origin", a menu:

- `u` Change the URL: a prompt with the fetch URL.
- `s` Use SSH, or Use HTTPS: applies the other form of the fetch URL at once.
  An HTTP(S) address becomes `git@host:path`, with the user and password
  dropped. An SSH address, `user@host:path` or `ssh://`, becomes
  `https://host/path`. The path stays as it is, with or without `.git`; a
  trailing slash is dropped. When the URL can't be converted reliably, the item
  is unavailable with the reason: a port other than the default one, Azure
  DevOps or AWS CodeCommit, an SSH host without a dot (an alias in the SSH
  configuration), an SSH address without a user, a path that is absolute or
  starts with `~`, or a local path, a Windows path, `file://`, `git://`, a
  relative URL or a bundle.
- `p` Set a separate push URL, or Change the push URL: a prompt with the push
  URL, or with the fetch URL when there is none.
- `d` Remove the push URL: shown only when there is one. It removes every push
  URL, so pushes go to the fetch URL. It asks nothing.
- `r` Rename: a prompt with the current name. The renamed remote stays selected.

A remote with several URLs can't be changed here, and Git can't set one of them
either: `u` and `s` are unavailable, and so is `p` when it has several push
URLs. The menu says so, and the remote is edited in the Git configuration.
A value that is unchanged does nothing. Surrounding spaces are removed, and a
value that starts with `-` is never read as an option.

#### Pruning remote-tracking branches

`g p` in Remotes prunes the selected remote, and in Remote branches it prunes
the remote whose branches are listed. Only one remote is pruned at a time.
lazygitk first asks the server which branches are gone, with "Checking origin"
in the status line. Then "Prune origin" lists their names, up to 20 with
"and N more", and asks to confirm. Only the listed remote-tracking branches are
deleted. Local branches stay. If a branch has moved since the question, nothing
is removed. When every branch still exists, a toast says so, and nothing is
asked. A fetch doesn't say that branches are gone.

A pruned branch may have held the only reference to some commits. When so,
the question says how many commits would become unreachable from any branch.

### Submodules

A parent records a commit for each submodule, and the submodules follow the
checkout without being asked. They are updated after:

- a checkout: `s c`, `s d`, a new branch that is checked out, "Checkout by
  name", force checkout and `g m n` (move commits to a new
  branch);
- a fast-forward of the checked-out branch;
- a merge or rebase that finishes in one go, including those of `u`;
- a hard reset, including the reset menu of Files; it asks first when
  submodules have changes (see below). Soft and mixed
  resets keep the working tree, so the submodules stay.

F2 on a submodule opens "Edit <name>", with `u` Change the URL and `s` Use SSH
or Use HTTPS, which convert the URL as for remotes. The URL is the one this clone
uses, or the one in `.gitmodules` when the submodule is not initialized. The
menu then asks "Change the URL of <name> for whom?", with the new URL:

- `c` Only this clone changes the URL that this clone uses, in the parent's
  Git configuration, and the URL of the submodule's remote when it is checked
  out. The remote is the one of the current branch, else the only remote, else
  `origin`, as `git submodule sync` chooses. `.gitmodules` stays as it is, and a
  later `git submodule sync` undoes the change. It is unavailable for a submodule
  that is not initialized ("Initialize the submodule first.") and for a relative
  URL such as `../foo`, which works only in `.gitmodules`.
- `e` Everyone, in .gitmodules changes `.gitmodules`, which is then to be
  committed, and this clone.

When both parts of `c` are needed and the second fails, the first stays done,
and the message says so. The page of a submodule shows "This clone uses" with
the URL when it isn't the one written in `.gitmodules`, so also when that one is
relative.

A submodule is updated when it was at its recorded commit before the
operation, together with its own submodules, and the operation changed that
commit. The update is Git's own, without force, and fetches only a commit that
the submodule lacks. Nothing is stashed. When that fetch asks for a password
or passphrase, the prompt takes input, also while other keys are held back. The
prompt names the URL or the key file that Git asks about; a password in a URL is
not shown.

Otherwise it is left as it is:

- One that was not at its recorded commit before the operation is named in a
  notice: "was not updated, because it was not at the recorded commit before".
  The notice says where it is now, with how many commits it is ahead and behind
  the recorded commit when both are known, and which commit the parent records.
  A submodule whose own submodule was not at its recorded commit says so and names
  that submodule. A single such notice is a toast; with several, or with a failure,
  the alert lists them all.
- One that is not initialized is left without a notice.
- When Git refuses, for instance because a changed file is in the way, or the
  submodule has a merge, rebase, cherry-pick, revert or bisect in progress, or
  moving it would leave commits on no branch, an alert lists each such
  submodule with the reason. The parent's operation stays done.
- A merge or rebase that stops, on conflicts or at a step to edit, updates
  nothing, also after it is continued or aborted.

Cherry-pick, revert, continuing a stopped operation, bisect, stashes, custom
commands, edits of single commits and combining commits do not update
submodules either, nor does a `g m n` that stopped. `g u s`
updates one at any time, and `x` in Files takes one back to the commit that
HEAD records (see [Files](#files)).

After moving a submodule, lazygitk puts it on the first of these branches that
fits: the one it was on, the one named in `.gitmodules`, the default branch of
its remote. A branch fits when it is at the recorded commit, or can
fast-forward to it and its upstream already contains it. Otherwise HEAD is
detached. No branch is created, rewound or merged.

"Nuke working tree", in the reset menu of Files (`g z w`), takes every
checked-out submodule that HEAD records back to that commit. It looks first,
and the confirmation says what applies:

- which submodules, nested ones included, have uncommitted changes, which are
  stashed there, untracked files included;
- which staged commits of nested submodules are unstaged;
- which commits will be on no branch;
- which new submodules stay in their directories, untracked and as they are.

Then it stashes, resets and cleans the parent, and updates the submodules as
above, without force; `submodule.recurse` does not make the reset force them. A
submodule that was not checked out stays so. Nothing is changed when a
submodule to be stashed or moved, or one below it, has a merge, rebase,
cherry-pick, revert or bisect in progress, when the directory of a new submodule
would be overwritten because HEAD has a file or a directory there, when a
nested submodule's directory is in the way (see below), or when what the
confirmation said no longer holds. A failed stash leaves the parent
as it was. An alert lists the submodules that could not be updated.

A hard reset (`s h`, the reset menus) asks first when a
submodule has changes: uncommitted ones, untracked files included, a staged
submodule commit, or a commit other than the one HEAD records, in it or in one
below it. This does not depend on `submodule.recurse`, which never makes the
reset force a submodule. A menu takes the place of the confirmation, with its
title and text, and lists those submodules:

- **Keep the changes in submodules** (the default) resets the parent only. Each listed
  submodule keeps its files, commits and checkout, so it may then differ from
  the commit that the parent records; the alert or toast names it as kept, with
  the commit it is at and the commit that the parent now records. The others
  follow as above.
- **Stash the changes in submodules** stashes their uncommitted changes there, unstages
  the staged commits of nested submodules, resets, and checks out in the
  submodules the commits that the parent records then, without force. Its
  description names what is stashed or unstaged and the commits that will be on
  no branch. It is crossed out, with the reason, while a submodule that it
  would stash or move, or one below it, has a merge, rebase, cherry-pick,
  revert or bisect in progress, or when a nested submodule's directory is in the
  way (see below). Keeping stays possible: the parent's reset
  does not touch the submodules.

Escape changes nothing. Neither item discards changes; `x` in Files and the
stash do that. A submodule that is new, or that the reset's commit does not
have, stays in its directory as it is under either item, and the menu says so.
When untracked or ignored files would be overwritten, their review follows the
menu. Nothing is changed when what the menu said no longer holds, or when the
commit has a file or a directory where a submodule is checked out, because the
reset would then delete or overwrite the submodule's directory. The refusal
names the file or the directory in the way and the submodule, for instance "a
file at lib, so the submodule lib would be overwritten": Git can't restore the
untracked and ignored files of a submodule that is deleted, so back them up and
remove the submodule first.

No submodule is moved to a commit that has a file or a directory, or a file at
a parent directory, where one of its own submodules is checked out: Git would
delete or overwrite that directory, ignored files and even a `.git` directory of
its own included. This holds for every update that lazygitk runs after an
operation, for `g u s` and `x`, for "Nuke working tree" and for "Stash
submodule changes". `x` and the nuke are refused before anything is changed. To
look at a commit that is not there yet, it is fetched first; when only that
shows the directory in the way, the parent's operation and any stash stay done,
and the submodule is listed as not updated. The bulk update of Submodules and
resolving a submodule conflict run Git as it is, without this check.

`g u b` in Submodules opens the menu "All submodules": initialize all, update all,
initialize and update all with their own submodules, and deinitialize all. The
last asks first. Its directories are emptied, and uncommitted changes in them are
lost; their local repositories stay. Delete in Submodules asks first, too: it
deletes the submodule's directory and its local repository, with any uncommitted
changes and unpushed commits.

A push checks that the submodule commits it needs are published; see
[Sync](#sync).

### Filtering file lists by glob

Press `w g` in Files, Commit files or a comparison list. The list updates
as you type. The title shows the number of matches, the total file count
and the active patterns. Invalid input leaves the last valid preview in
place and shows the error in the prompt.

| Input | Files shown |
| --- | --- |
| `*.go !*_test.go` | Go files anywhere except tests |
| `*.go *.mod` | Either extension |
| `!vendor/** !**/generated/**` | Everything except the root vendor tree and any generated directory |
| `pkg/gui/*.go` | Go files directly in pkg/gui |
| `pkg/gui/**/*.go` | Go files in pkg/gui and its subdirectories |
| `"My Files/**"` | Files under a directory whose name contains a space |

Separate patterns with spaces. A pattern without a slash matches the file
name at any depth. A slash makes the pattern relative to the repository
root. Use `/` on every platform. Matching is case-sensitive. `*` and `?`
match within a path component, `[a-z]` matches a character range and a
whole `**` component matches any depth. Exclusions start with `!` and win
in any order. With only exclusions, all files start included.

- Enter accepts the filter. Escape in the prompt restores the previous
  filter. Reopen with `w g` to edit it, or submit an empty field to clear it.
- Use `/` to narrow the result with text and `w s` in Files to filter by
  status. After dismissing any selection range, Escape in the list clears
  the text filter first, then the glob on the next press.
- Files has its own glob. Commit files shares one across commits, full
  listings and comparison lists. Switching repositories resets both.
  Opening a specific file directly still shows it. The log is unaffected.
- Directory staging, unstaging, discard and restore act on matching files,
  including matches in collapsed directories. Ignoring or excluding a filtered
  directory writes individual rules for the matching files.

### Filtering the commit log

- `w a` shows only the selected commits and their ancestors; `w d` shows only
  the selected commits and their descendants, from every branch. The graph is
  still drawn, the status bar names the filter, and the cursor stays on its
  commit. A filter replaces any other log filter, survives refreshes, and is
  removed by Escape (the cursor stays on its commit), or by choosing another.
  The filtered rows keep the order of the unfiltered log, with the other rows
  removed, so commits that were close together stay close together.
- While the list is limited, `w d` shows the newest 300 descendants; scrolling
  past the commit threshold lifts the limit and loads them all, as in the normal
  log. `w a` follows the same limit.
- `w b` (show branch / tag) shows only a ref and every ancestor of it. A
  local branch is shown with its tracking branch, so their shared history and
  both sides of a divergence are visible; a branch without one is shown alone,
  and the status bar says so. A remote branch or a tag is shown alone. It is
  offered on the selected ref in Branches, Remote branches and Tags (Commits
  opens on its tip), and on a commit in Commits that a branch, remote branch
  or tag points at: one ref applies directly, several are chosen from a menu
  (local branches, remote branches, then tags). The refs are looked up again
  on every refresh, so fetched commits appear.
- `w a` and `w d` on a selection of branches, remote branches or tags show
  the commits of those refs with their ancestors, or with their descendants
  (see Selecting several branches or tags). The status bar names the refs, and
  the log follows them: a commit added to one of them appears after a refresh.
- `w p` and `w u` filter the log by path or author from any pane, with the
  prompt prefilled from the selected file or the selected commit's author;
  `w c` clears whichever log filter is active. Upstream's filtering menu has
  no key; it is still in the palette.
- `w m` asks "Text to find in commit messages:". It ignores case. `w t` asks
  "Added or removed text to find:" and shows the commits that changed how often
  the text occurs in a file. It is case-sensitive, and it ignores merges. Both
  take the text literally (no regular expressions), and search the whole
  history of the log, also commits that are not loaded yet.
- `w t` can take long in a big repository, so it runs in the background unless a
  path is set too, which makes it fast. The status bar says "Searching the
  history", and commits are added to the list as they are found. In Commits,
  Escape stops the search and keeps what was found: "Search stopped, so older
  commits may be missing". The filter's label then ends with "stopped", and a
  second Escape removes the filter. After a commit or a fetch, only the new
  commits are searched, or none if the search was stopped.
- With a `w t` text, a commit is shown in pane 0 at the first line that it adds
  or removes with the text, and the text is highlighted in all such lines. F3
  and Shift+F3 go to the next and previous one, also in the commit's other files,
  from pane 0 and from Commits. Unchanged lines are passed over, and so are files
  where the text occurs as often as before, which `w t` doesn't look for either.
  In a file whose diff the page doesn't show, such as a very long one, they stop
  at its heading. Enter selects the first file with an occurrence (with a path
  filter, the filtered file) and shows its diff there. A search with `/` in pane
  0 replaces the occurrences until another commit or file is shown. Scrolling or
  focusing the page keeps it where you put it.
- The filters combine. Path, author, message and text each replace only a filter
  of their own kind, so `w m` keeps a path or author that is set. Emptying a
  prompt removes that one filter. `w c` removes all of them, and `w a`, `w d`
  and `w b` replace them all. The status bar names them, for example "Message:
  retry · Path: src/a.go · Author: Ann", or "Filtering by 'Ann'" for a path or an
  author alone. While any of them is set the graph
  is not drawn, the rebase rows are hidden, and the simplified graph is not
  available. Sub-commits and the reflog keep only path and author.
- `w v` shows the selected branch's, tag's or entry's commit in Commits, from
  Branches (including the detached HEAD entry, whose commit is HEAD's), Remote
  branches, Tags, Reflog and Sub-commits. The cursor moves to
  the commit, and an explicit selection is kept (`t c` clears it). A commit
  beyond the loaded list is loaded without asking. Anything else that would
  change the log is asked first, with the change selected and Cancel beside
  it; Cancel changes nothing:
  - When Commits shows only the current branch (`t l o`) and only the
    all-branch log reaches the commit, "Show all branches and go to <hash>" turns
    the whole graph on, as `t l o` does.
  - When a log filter hides the commit, "Remove the filter and show <hash>" names
    the filter and removes it. A filter that shows the commit stays. Both
    questions can follow each other.
  - When no branch, tag, or the ref the log walks reaches the commit (as with
    some reflog entries, or a dangling hash typed into `#`), "Create a branch
    at <hash> and show it" opens `n b`'s name prompt for the commit: a new name
    creates the branch without checking out, and an existing one is moved
    there after `n b`'s warning. Once the branch exists the commit is shown,
    and the all-branches question follows if Commits shows only the current
    branch. Escape at the prompt or the warning changes nothing.

  If the side panels are in normal mode, or the main views are enlarged, the
  side panels become half screen. The log walks HEAD, or during a bisect the bisect's
  start ref, or its new ref when the start is not reachable from it.
- `#` in Commits goes to a branch's or tag's tip, or to any commit you type
  (a hash, `HEAD~3`). The prompt suggests local branches, then remote
  branches, then tags; a ref whose short name another ref shares is listed by
  its full name. A name is read as checkout by name reads it: a local branch
  wins, and a remote branch and a tag with the same name are refused until you
  enter the full ref. The commit is then shown as `w v` shows it.
- A filter does not get in the way of commands, and they leave it on: `c p`, drop,
  amend, reword, author edits, `g c`, `g r b`, and `r` and `m` in the branch panes
  act on the commits or branches you selected, as Git has them. `g i` and `g b` need
  the whole log, and so does moving a commit in a paused rebase: they offer "Remove
  the filter and continue", which keeps the cursor on its commit and then runs the
  command. With a Shift range only the filter is removed, since the whole log can
  have other commits between its ends; select the range again. Cancel keeps the
  filter.
- Applying or clearing any log filter, including a path or author filter, never
  changes the screen mode.

### The simplified graph

`w s` in Commits shows each sequence of uninteresting commits as one row, such as
"42 commits". `git.log.simplifiedGraph` in the configuration sets whether it starts
that way.

- A commit keeps its own row when it is HEAD, the tip of a local or remote-tracking
  branch, tagged, a merge, a root or a branch point, a bisect mark, the marked rebase
  base, or a commit being compared. So does a rebase's pending entry, and a single
  uninteresting commit between two others.
- The cursor on a row, or a Shift range across it, covers all its commits, and the
  main view shows their combined diff. Space selects them all. A row is always
  selected as a whole.
- Commands for several commits act on all commits of a row, and drop, revert, amend
  attributes and `g i` say how many. Commands for one commit, such as reword or reset,
  are unavailable on a row, as on a range.
- Right expands the row under the cursor, and Left collapses the whole sequence of the
  commit under it again. Selected commits of a partly selected sequence keep their own
  rows. Selecting or clearing a selection never expands or collapses anything. Expanded commits stay expanded across refreshes and when history above or at
  them is rewritten.
- Enter or a double click on a row lists only its commits, in a view like Sub-commits;
  Escape returns to the row. `v d` lists the files that they change together. With a
  Shift range Enter lists the changed files, as it does on a commit.
- `w v`, `#` and search go to the commit itself and expand the row that hides it. The
  "n of m" of a search in Commits counts commits, including hidden ones, whether the
  graph is simplified or not.
- Commits that are selected when you switch it on keep their own rows, and the
  stretches between them collapse separately. A sequence that is selected as a whole
  becomes one selected row.
- The whole log is loaded, in topological order whatever the sort order is. It works
  with `w a`, `w d` and `w b`, but not with a path or author filter, which draws no
  graph.

### Selecting commits

- In Commits, Space toggles the commit under the cursor in the selection, so
  commits that are not next to each other can be selected together. While a
  selection exists, the hash of each selected commit is drawn as a block of the
  hash's color with black or white text, whichever reads better on that color,
  also on the highlighted row. The cursor moves without changing the selection;
  the highlight shows only the current commit. If `gui.commitHashLength` is 0,
  the block is on the `*`, or on the icon when icons are shown.
- Shift with a movement key always selects: the commits the cursor passes
  while Shift is held join the selection when the cursor next moves without
  Shift.
- While a selection exists, `c p`, `g c`, `w a` and `w d` act on all the
  selected commits, including those that the log does not show. Commands that
  need one commit or a range (for example reword, drop, move, reset, copy,
  `w b`) are disabled until the selection is cleared; mouse drags do not move
  commits then.
- A Shift range joins the selection when a log filter is set or removed, and when a
  refresh or `w s` would put other commits between its ends.
- Custom commands: with a selection made with Space, `SelectedCommit` has no value, and
  `SelectedCommitRange` has one only if the selected commits are one uninterrupted
  stretch of the log. A command that uses a missing value doesn't run and says why.
- `t c` clears the whole selection, including hidden commits, and cancels a
  Shift run without adding it. The cursor and any log filter stay. Escape also
  clears the selection, but removes a log filter first. The hints bar shows
  `t c` first while there is a selection. With nothing selected, it does nothing.
- The selection is kept by commit, so it survives refreshes and filters. A
  selected commit that a filter or the commit limit hides stays selected. The
  Commits subtitle counts the whole selection, as `N selected`, and adds
  `M not shown` for the members the log does not show. Clearing the filter
  shows them selected again. The main view shows the cursor commit's diff, or
  the whole range while a Shift run is the only selection.
- After a refresh, a selected commit whose object no longer exists is removed
  from the selection, and a notice names it. A selected commit that no branch,
  tag or HEAD reaches any more (rewritten or dropped outside the selection)
  stays selected, and a notice names it the first time it is found. Copy and
  cherry-pick still use it. `g c` refuses it if it is not in the checked-out
  branch's history, and names it.
- A Shift run that a drop starts on does not join the
  selection, since the operation takes its commits.
- Sub-commits and Reflog select the same way: Space, Shift runs, the hash
  blocks and the `N selected` subtitle. `c p` and `g c` act on the
  selection there; `w a`, `w d` and `w b` stay in Commits. A commit that the
  reflog lists on several rows is selected once, and all its rows are
  marked. Escape clears a lone Shift run, then the selection, then leaves
  Sub-commits. A Sub-commits selection survives switching panes; leaving
  Sub-commits or opening another branch's or tag's commits starts empty.

### Selecting several branches or tags

- In Branches, Remote branches and Tags, Space adds the row under the cursor to
  an explicit selection, or removes it, so rows that are not next to each other
  can be selected together. Shift with a movement key joins a run, as in
  Commits: the rows the cursor passes while Shift is held join the selection
  when the cursor next moves without Shift. A plain move never changes the
  selection, and the highlight marks only the cursor row.
- The selection is kept by ref name, so it survives refreshes. A ref that a
  refresh finds deleted leaves it, and no other ref takes its place. The
  subtitle counts it as `N selected`, and adds `M not shown` for the members a
  `/` filter hides; clearing the filter shows them selected again. The names of
  the selected rows are drawn as coloured blocks.
- While a selection exists, Delete (with the local, remote or both choices, as
  for a range), `b f`, `w a`, `w d` and `d d` act on all the selected refs,
  including the hidden ones. `d d` needs exactly two. Every other command that
  acts on the selected ref is disabled with "Clear the selection first with t c.",
  and so are the branch sync commands; `d w`, `d b` and `d c` are among them.
- `t c` clears the selection and keeps a `/` filter. Escape first cancels a Shift
  run that is in progress, then removes a `/` filter, then clears the selection.
  A detached HEAD row cannot be selected.
- Remote branches hold the branches of one remote: choosing another remote
  clears the selection.

### Rebase, merge, reset

- Press `m` on the checked-out branch or its tip in Commits to integrate a
  **previously fetched** tracking branch. The configured upstream comes first
  when several remotes have candidates. Compare the names, hashes, subjects
  and ahead/behind counts. If behind, `f` fast-forwards. When histories
  diverge, `m` makes a merge commit and `f` is disabled. Neither fetches.
  Use `r s` at the same tip to rebase onto the tracking branch instead.
- On a different branch or its tip, `m` takes that branch **into the current
  branch**. If several local branches share a commit, choose one first.
  For example, with `main` checked out and `feature` selected, `m f` advances
  `main` to `feature`. To advance `feature` to `origin/feature`, use `b f`.
  With several branches selected, `m` is unavailable.

- `r` rebases the checked-out branch onto the selected commit or branch;
  `m` merges the selected branch into it. Its rebase keys are `s` onto the
  tracking branch, `b` simple, `i` interactive and `m` onto the base branch.
  `s` rebases the checked-out branch onto its remote tracking branch. It is
  available on the checked-out branch or its tip in Commits; with several
  candidates it opens a chooser, the configured upstream first and then
  same-named branches on other remotes.
- The rebase menu is titled "Rebase". Its question names both branches, as
  "Rebase x onto main?", and says how many commits the rebase replays. If the
  branch already contains main, it says so. When the tracking branch already
  has some of those commits, it adds that a force push will be needed. Choosing
  an entry runs it straight from the menu, since the question already names the
  branches. Rebasing a branch onto itself asks only "Rebase x onto which
  branch?". Rebasing onto a commit that the branch already contains says only
  "x already contains main.", since nothing changes: the count and the pushed
  line are left out. Rebasing onto the selected commit (`r` in Commits) opens a
  menu titled with the branch and the commit, offering "Rebase into a single
  line, without merge commits" and "Rebase and redo the merges". Its
  confirmation, titled "Rebase", asks "Rebase x onto <commit>?" and then says how
  many commits will be rebased and how many merge commits will be left out or
  done again. When the commit is already contained, redoing the merges says
  "x already contains <commit>, so nothing will change." and so does a rebase
  with no merge commits to leave out.
- The merge menu is titled "Merge". Its keys are `m` configured options
  (labelled Merge), `f` fast-forward only, `n` merge always with a merge commit,
  `u` squash and leave staged, and `s` squash and commit. The menu asks "Merge x
  into main?" and says how many commits x has that main lacks, or that main can
  fast-forward by that many. Choosing an entry runs it straight from the menu,
  since the question already names the branches. Two things still ask. Ignored
  files that the merge would overwrite are listed for review, under "Ignored
  files may be overwritten", and the approval is "Merge and allow overwriting". A squash-and-commit merge asks for
  its message, and then confirms "Squash x into main and commit?" with the
  message as typed. A tracking merge keeps its own prompt, with the ahead and
  behind counts. Fast-forward only is crossed out, with the count, when the
  branches have diverged: "Can't fast-forward: main has 2 commits that x
  doesn't." Choosing the current branch is crossed out, as its reason says. When
  main already contains x, nothing is asked: a toast says "main already
  contains x."
  A fast-forward runs inside the app. Other merges and rebases return by
  themselves on success or when they stop on conflicts, which the app then
  shows. Any other failure waits for Enter, so Git's output can be read.
- Both squash choices are unavailable while any file is staged, and say so:
  a squash would mix them with its result. Commit or unstage them first. A
  squash whose source is already merged is not affected. A squash that stops at
  conflicts is aborted as described under `g o`, below.
- Rebases need no staged or unstaged tracked changes. Untracked files are fine
  and Git refuses real collisions. Nothing offers or performs autostash, even
  if Git's configuration enables it, and other branches' refs are not updated.
- `g i` in Commits is the only way to start editing the commit list as a whole.
  Its menu says how many commits each choice replays:
  - `b`: all commits of the branch. The rebase pauses below them, at the first
    merge or main branch commit, with all of them still to be replayed.
  - `s`: from the selected commit. The rebase pauses right after that commit,
    so `a` amends it and F2 rewords it. With a Shift range it pauses after each
    commit of the range.
- While the rebase is paused, the commits still to be replayed are a list to
  edit: `<` and `>` or a mouse drag move them, Delete leaves them out, `g e p`
  pauses after them, and `g r p` sets them back to a plain replay. Nothing is replayed until `c c`. `g o` aborts and
  puts the branch back.
- `g c` in a paused rebase combines commits that are still to be replayed,
  selected with Space or Shift. It asks and opens the message box as outside a
  rebase, but changes only the plan: the combined commit, with your message, takes
  the place of the oldest selected one, and the others follow it as `fixup` rows.
  Git combines them when the rebase gets there, and conflicts are resolved then.
  - The rows of a combined commit stay together: a move of one moves all, and
    nothing lands between them. Delete on its own row leaves out the whole
    combined commit, and Delete on a `fixup` row only that commit's changes.
    `g r p` on a `fixup` row makes it a separate commit again.
  - It refuses, with the reason: a commit that is already replayed, a merge, a
    commit set to edit or drop (`g r p` sets it back), a line of another kind such
    as `exec` in between, and any combination when commits are signed.
  - A stacked branch that ends at the oldest selected commit will contain the
    combined changes; the question names it.
- Space selects commits that are still to be replayed, too. A Shift range over
  them ends without joining the selection, unless something is selected already.
- Outside a paused rebase, `g e p`, `<` and `>` change nothing and say to press `g i`
  first, and a mouse drag selects a range.
- If a rebase could overwrite ignored files, a separate menu lists them before
  anything runs. This covers starting an interactive rebase, reword (in the message
  box or the editor), drop, amend-to, author
  edits, and discarding changes from a commit. For amend-to,
  the review comes before anything is written, so Cancel changes nothing. The approval is selected; choose Cancel or press Escape to
  stop. Cancel keeps a reword's message as a draft. The rebase review also lists ignored files where Git's rename detection may place replayed files.
- `g m n` moves the unpushed commits of the current branch to a new branch, and
  resets the current branch to its tracking branch. It asks where the new branch
  starts: from the main branch, with the commits cherry-picked onto it, or from
  the current branch, which keeps the commits as they are. On a main branch only
  the second is possible, and it asks to confirm it.
  The name input suggests a name. A name that starts with `-`, is not valid or
  names an existing branch is refused, and the input stays open. Nothing starts
  while tracked files have changes, staged or not, or when the branch, its
  tracking branch or the main branch changed in the meantime. Untracked files are
  fine. Nothing is stashed.
  The current branch is reset only after the new branch holds the commits. A
  conflict stops the cherry-picks, and the reset then waits until the operation
  is continued and the new branch holds a copy of each commit; after a skipped
  commit or an abort the current branch stays as it is. If the cherry-picks end
  outside lazygitk, the current branch is not reset and a message says so.
- `s h`, `s m`, `s s` reset the checked-out branch to the selection, with a
  question explaining what the mode does to the index and files and how many
  commits would become unreachable. The question is asked again if the facts
  change before it is answered, and a soft reset is refused during a merge.
- Conflicts and paused rebases are continued, skipped or aborted explicitly
  from `g o`. `c c` continues the operation in progress from any pane but
  Files, where `c` does (and commits when nothing is in progress). Continuing
  commits a resolved pick first if it is not committed yet. While any file is
  still unmerged, it refuses and names the files, including a file whose
  conflict markers are gone but which is not staged; stage it first. At a
  rebase stop that is not a conflict (an edit stop) with staged changes, `c`
  in Files commits them as a new commit instead of continuing: Git would
  refuse to continue after a reset, and would otherwise amend them silently
  (`a` amends explicitly). While an operation is in progress, the status line
  shows `c c` (`c` in Files, when it continues) as "Continue cherry-pick",
  "Continue merge", "Continue rebase" or "Continue revert", before `g o`'s
  hint. Without an operation, `c c` is faded and does nothing. Escape never
  aborts. Committing the resolution of a pick in a cherry-pick or revert
  sequence leaves that operation in progress, with skip unavailable.
- A squash that stopped at conflicts has no operation to continue or skip, so
  `g o` offers only its abort, for as long as files have conflicts. The conflict
  menu offers it too. It restores the files as they were before the squash and
  keeps unstaged changes in files the squash did not touch. If a file was staged
  and then edited again, Git refuses, nothing changes, and the message says the
  file must be staged again first.

### Bisect

- `g b` opens the bisect options. The menu's items name the commit they act
  on with its short hash and subject.
- Other terms than good and bad are asked for in two questions. Git refuses
  some terms: the names of its own commands (`help`, `log`, `reset`, `skip`,
  `start` and others), two equal terms, a term that is not a valid ref name,
  and `bad` or `new` as the term of the old commits (`good` or `old` as the term
  of the new ones). A refused term asks again, with the typed text and Git's
  reason, and no bisect is started.
- Ending the bisect asks "End the bisect?". The question says where HEAD is
  checked out again: the branch, or the commit the bisect started at, named by
  its hash and subject. It says that the good and bad marks are removed, or
  that the marks are removed when other terms are used. If the start cannot be
  read, it says "The commit or branch where the bisect started".
- When the bisect has found the first bad commit, the same question names it.
  If commits were skipped, it lists the commits that may be the first bad one.

### History editing

- Drop, amend, reword, author edits, `g i`, and
  discarding a file from a commit act on the selected commits as Git has them,
  whatever the list shows: other branches' commits around them and a filter make
  no difference. A commit that is not in the checked-out branch's history is
  refused with the reason, before anything is asked. If the branch changes while
  a question or a message box is open, nothing is written and you start again.
- `g c` combines the selected commits into one commit at the position of the
  oldest selected one (by ancestry). It refuses commits that are not in the
  checked-out branch's history, and names them. Commits in between that are
  not selected stay. The subject comes from that oldest commit and the editable
  description contains every selected commit's full message, oldest first.
  Merges cannot be crossed. In a shallow clone that lacks the parent of the
  oldest selected commit, it refuses and names that commit. This replaces
  squash and fixup, which lazygitk does not have.
- `c p` cherry-picks the selection of the pane it is pressed in: the commits
  selected in Commits, the Shift range in Sub-commits, or in Reflog. It shows
  the exact commits and destination before cherry-picking, and marks those that the
  current view does not show, with a count above the list. A successful
  cherry-pick clears the selection. One that stops on conflicts keeps it while
  the operation is in progress, so an abort leaves it for a retry; continuing
  the operation to its end (`c c`, or the continue menu) clears it. If the
  operation ends outside lazygitk, the selection is kept and a notice says so.
  Finishing the last pick with Enter does not clear it: `t c` or Escape does.
  There is no separate copy step.
- `c n` cherry-picks in the same way, with the same review and selection, but
  without committing: the review says that the changes will be staged, and the
  picked commits are not committed. A successful pick stages the changes and
  clears the selection. A pick that conflicts or is refused leaves nothing to
  continue: the conflicts are resolved and committed as usual, and the message
  names the commit that stopped and the commits that were not applied. Nothing
  is stashed. `g v n` reverts the selection without committing, in the same way,
  and its question lists the commits in the order they are reverted. Neither
  starts while a merge, rebase, cherry-pick or revert is in progress.
- `a` in Commits puts the staged changes into the selected commit, also an older
  one; the commits above it are then rewritten. It refuses an older commit while
  tracked files have other, unstaged changes. This replaces `fixup!` commits.
- `?` then "Find the commit these changes belong to", in Files and in a working
  file's diff, looks up the commit of your branch that last changed the lines you
  changed (the staged ones, if any are staged), and shows it in Commits, ready for
  `a`. It stages nothing. When several commits match, or the commit is already on
  a main branch, it says so.

### Commit message box

The box for a commit, reword, combine or tag message does not step through
earlier commits' messages. Up and Down in its summary line step through the
worktree's cancelled drafts, and nothing you type is lost by doing so:

- Escape in the summary or the description saves the text as the newest draft
  if it is not blank and differs from what the box opened with. Quitting
  lazygitk with the box open saves it too. Drafts are kept per worktree, in its
  git directory, so they survive a restart. The newest 25 are kept.
- Up shows the next older draft, and Down the next newer one, then the text you
  were typing. Neither does anything at the end of the list. The box's subtitle
  says which draft is shown, as in "Draft 2 of 3". A draft equal to the text you
  were typing is skipped.
- Edits to a shown draft are kept when you step away from it or press Escape.
  Clearing all its text deletes it.
- Escape while a draft is shown keeps the draft and the text you were typing.
- Several lazygitk instances on one worktree share the drafts. Each change
  reads the file under a lock first, so a draft another instance saved is kept.
  A drafts file that is malformed is moved aside, to a file named
  `LAZYGITK_COMMIT_DRAFTS.corrupt-` followed by a timestamp, and the drafts
  start empty. A message says where the file went.
- A draft that cannot be saved keeps the box open with its text, and the error
  is shown. This applies to Escape, to switching to the editor (which does not
  happen), and to Enter on a submission whose result is reported later, such as
  a commit, reword or amend (which is not started). Up and Down do
  not move either: the shown text stays as it is.
- Quitting is not possible while the box has focus; close the box first. If
  lazygitk is closed from outside (for example, its terminal is closed) with
  the box open, it tries to save the text as a draft, and a failure is only
  logged.
- The lock files `LAZYGITK_COMMIT_DRAFTS.lock` and `command_usage.json.lock`
  stay on disk, empty, beside the files they guard. They are safe to leave.
- The description box still moves its own cursor with Up and Down.

#### Name and email

`g n` opens "Name and email", with the name and email that commits use now and
the file that each comes from:

- `r` Only this repository: prompts for the name, then the email, and writes
  them to the repository's own Git configuration.
- `a` All repositories: the same, written to the global configuration.
- `d` Remove this repository's own name and email. It is shown only when the
  repository has its own. It asks nothing, and the toast says what applies now.

Both prompts start with the value in effect. Surrounding spaces are removed, and
an empty value is refused. Nothing is written until the second prompt is
confirmed. Where this repository's own value hides a new global one, the toast
says so.

When Git refuses a commit, amend or reword because no name or email is set,
the same menu opens, with "Git can't commit, because no name or email is set."
above it. Once the values are set, the commit is started again by hand.

### Sync

- **Choose remote** lists configured remotes and highlights the current choice.
  Selecting one returns to the push or advanced pull menu for review. Escape
  keeps the previous choice. Advanced pull also offers the local repository
  (`.`). Tag push, remote tag deletion and pull request target selection use
  the same list, starting on `origin` when available.

- When an HTTPS server rejects a saved credential, lazygitk can retry once
  so Git Credential Manager (GCM) can open the browser for a fresh login.
  This applies to a single remote fetched with `f` or from Remotes, the
  fetch step of Update and advanced Pull, and a reviewed branch push.
  The command log shows the first failure and the retry. A second failure
  is shown normally. A force push keeps the exact lease you reviewed.
- Git must see GCM as the credential helper, and the URL needs an OAuth
  client ID, an authorization endpoint and a token endpoint. `provider` may
  be unset, `auto` or `generic`; another provider skips the retry. Every
  active helper must be GCM, though the chain may name it more than once. A
  user name in the URL is fine; a password in the URL skips the retry. When
  using Windows GCM from WSL, copy the matching credential section into WSL
  Git's configuration too. Keep `useHttpPath = true` for a provider scoped
  to a path.
- When the server's message is recognised but the retry is skipped, the
  command log says why, for example `Not retried with fresh credentials:
  credential.oauthClientId is not set for https://host/path`. Settings and
  variables that forbid prompts (`GCM_INTERACTIVE`, `GIT_TERMINAL_PROMPT`,
  `credential.interactive`) skip the retry too.
- A fetch that can write local branches, because the remote's configured
  refspecs do, is not retried, and the log says so. Automatic and batch
  fetches, multiple push destinations, tag operations and deletions never
  retry, and they log nothing about it. Network errors and failures during
  transfer also stop immediately.
- **Push** pushes the selected local branch (or the checked-out one outside
  Branches) directly from the push menu, which shows the commit, remote,
  destination, and its options as checkboxes. A separate review appears only for replacing
  different tracking and for force-with-lease. A new branch with no push
  remote uses the repository's only remote without prompting. **Track this
  remote branch** (set upstream) starts on for a branch with no tracking, so
  the push records the destination as its upstream. It starts off for a branch
  that already tracks something, and for one with a configured push remote (`branch.<name>.pushRemote` or
  `remote.pushDefault`): that is a triangular setup, where the branch pulls
  from one place and pushes to another, so the push destination should not
  become its upstream.
- **Submodule commits are pushed first.** Every branch push checks that the
  submodule commits it needs are on a remote of the submodule. No option turns
  this off. The check covers the commits that the chosen remote does not have,
  as last fetched. It reads local repositories only, and skips submodules that
  are not checked out and commits that a submodule does not have. When commits
  are missing, a menu lists each submodule with their count, the branch and the
  destination:
  - **Push submodules, then** the branch (the default) pushes each submodule's
    branch, without force, and then goes on with the push you chose. If a
    submodule push fails, the parent is not pushed.
  - **Enter** a submodule.
  - **Fetch submodules and check again**.

  There is no way to push only the parent. A submodule's branch is its
  checked-out branch if that has the commits, else the only other local branch
  that does. **Push submodules** is crossed out, with the reason, when there is
  no such branch, when the branch has no push destination with a tracking
  branch, or when it has diverged from that destination. Tag pushes are not
  checked.
- In Commits, with one commit selected, push, update and pull act on the local branch
  whose tip is that commit, as if it were selected in Branches. When several
  branches point at it, a menu asks which: the checked-out branch is listed
  first when it is one of them, then the Branches pane's order. With no branch
  at the commit, or a range selected, they act on the checked-out branch.
- When the destination's remote-tracking branch, as last fetched, has commits
  the branch lacks, **Push** is crossed out and says why; **Force push (with
  lease)…** remains. The check applies only when pushes and fetches
  use the same URLs. When a `pushurl` or a `pushInsteadOf` rewrite makes them
  differ, the fetched branch may not describe the push destination, so **Push**
  stays enabled and Git's own fast-forward check decides. The
  check reads local refs only and never fetches. The force-with-lease review
  selects the push by default. Its question says how many commits on the remote
  branch may become unreachable, and that Git still refuses the push if the
  remote branch is no longer at the reviewed commit. With differing URLs it
  also says that the remote pushes to a different URL than it fetches from, so
  the commits counted may not be all the remote branch has. A push that Git
  rejects shows a line above Git's output that says why. When the remote branch
  has commits that you have not fetched, or that the branch lacks, the line says
  how to get them: Update (`u`) when the branch tracks the remote branch, and a
  merge otherwise. A force push that Git refuses without
  either reason usually means that the remote branch is no longer at the lease.
- **Fetch** (`f`) fetches `origin`, or the repository's only remote, from any
  pane. With several remotes and no `origin`, it opens a menu of the remotes
  and **Fetch all remotes**. In Remotes, `f` fetches the selected remote. The
  palette's **Fetch all remotes** fetches every remote. `git.fetchAll` no
  longer affects `f`.
- **Fetch refspecs that write local branches.** For the standalone fetch command, the
  remotes' fetch refspecs are checked. A refspec whose destination is under
  `refs/heads/` makes Git move those local branches, even when they are not
  checked out. The confirmation, titled "Fetch will change local branches",
  names each remote and refspec. It says that Git will fast-forward those
  branches. A refspec with a leading `+` makes Git set them to the commit of
  the remote branch, so **local commits that are not on the remote are removed
  from the branch** (they stay in the reflog). Fetch is the default; Cancel and
  Escape fetch nothing. Remotes without such a refspec fetch at once.
- **Update** (`u`) fetches the tracked branch immediately with one remote.
  With several, a chooser asks which remote to fetch from; the tracked remote
  is selected and marked "(tracked by …)". Choosing a different remote opens
  target setup. A local tracking branch needs no fetch. When the branch cannot be
  updated, the menu says why: it doesn't track any branch; it tracks a URL
  rather than a named remote; there is no remote with the configured name; the
  remote's fetch refspecs don't include the branch; the local branch it tracks
  doesn't exist; or the branch is gone from the remote. The menu then offers
  **Set tracking branch…** and **Pull with options…**. Update fetches the
  specific tracking ref and refuses a destination that would write a local
  branch.
- After the fetch, compare the two tips. Escape leaves the fetched refs in
  place and the local branch unchanged. When behind, choose `f` to
  fast-forward or `m` for **Merge options…**. After divergence choose `r` for
  rebase, or `m` for merge; `o` opens **More options…**, which offers merge
  with a merge commit, rebase keeping merge commits, interactive rebase and
  **As configured in Git**. If the branch is current or ahead, Update stops
  there. A branch that is not checked out can only fast-forward here; when it
  has diverged, Update says to check it out to merge or rebase it. A
  fast-forward runs inside the app, with no prompt to
  return. Other merges and rebases return by themselves on success or when they
  stop on conflicts, which the app then shows. Any other failure waits for
  Enter, so Git's output can be read.
- **Fast-forward to the tracking branch** (`b f`) moves each selected local
  branch to its tracking branch as it exists locally, without fetching or
  switching branches. In Commits, select a local branch tip and choose the
  branch if several share it. On a commit without a local branch, the `b` menu
  shows why it is unavailable. Branches that are ahead or up to date stay put.
  The current branch moves last, as a fast-forward-only merge, and the app asks
  before overwriting ignored files. When nothing moves, a toast says
  "Nothing to fast-forward." Branches that are skipped are listed in one alert,
  with the reason for each: for example, the branch has no tracking branch or has
  diverged from it, or another worktree uses it.
- **Tracking branch menu** (`b t`) is titled "Tracking branch of" the selected
  branch. Its items name the tracking branch they act on: show how the branch
  differs from it, stop tracking it, change it, or reset or rebase the current
  branch onto it. For a branch with no tracking branch, the items that need one
  are unavailable. Stopping tracking and setting a tracking branch run
  straight away, with a toast saying what changed. The input for
  a new one suggests remote and local branches, and takes a name such as
  `origin/main`. When the selected
  branch is not checked out, the reset and rebase items say in their tooltip
  that they act on the current branch, not on the selected one.
- **Track with the current branch** (Remote branches, `b t`) makes the current
  branch track the selected remote branch. It asks once and names the tracking
  branch it replaces, if any. A branch that already tracks it gets a toast and
  no question.
- **Advanced pull** (`g l`) opens "Pull ‹branch› from where?" for the current branch
  or the selected one. Its text says what will be fetched from which remote and
  branch, and which local branch will then be updated. The choices there are
  fetch and continue, another remote, another branch to fetch, another
  remote-tracking branch to fetch into, and, for a branch with others stacked below
  it, pulling it together with those. Nothing is fetched until you choose.
- After the fetch, "How should ‹branch› be updated?" says the commit of the branch
  and the fetched commit, each with its subject, and offers the methods: as Git
  is configured, fast-forward only, merge, merge with a merge commit, rebase,
  rebase keeping merge commits, and interactive rebase. Each shows what it will
  do before it runs. When the configured default cannot be used, such as an
  unsupported `pull.rebase` or `branch.<name>.rebase` value or an invalid
  `pull.ff`, **As Git is configured** is crossed out and gives the reason. The
  explicit methods stay available.
- A branch that cannot be fast-forwarded is said to have diverged from its
  tracking branch, with "Check it out to merge or rebase it". A branch that already
  contains its tracking branch gets a toast and no question.
- For a branch with others stacked below it, the review lists the branches in
  the order they will be updated, and nothing changes until you agree to all of
  them at the end. If one fails, the branches after it are not updated and the
  ones before it stay updated; the message says which were updated.

### Copying

- `y` opens one flat copy menu; each second key copies the same thing in every
  pane. Commit keys also work on branches, remote branches and tags, for the
  commit they point at.
- Copying writes the text with the OSC 52 terminal sequence, so it reaches the
  clipboard of the terminal you are looking at, also over SSH and in
  containers. Terminals without OSC 52 support (VTE-based ones) drop it
  silently; in tmux set `set-clipboard on`. An explicit
  `os.copyToClipboardCmd` still takes precedence.

### Worktrees

F2 on a worktree opens "Edit <name>", a menu:

- `m` Move: a prompt "New directory path of <name>:", starting with the worktree's
  path. `~` and relative paths work, and directories are suggested as in the other
  directory prompts. A directory that exists is refused, and the prompt stays open
  with the text. Missing parent directories are created, and removed again when
  the move fails. Uncommitted changes go with the worktree. Moving the worktree
  lazygitk is in switches to its new path, and the recent repositories list
  the new path in place of the old one. Moving another worktree keeps you where
  you are, and the list selects it at its new place.
- `l` Lock: a prompt "Why is it locked? (optional)". A locked worktree can't be
  moved or removed, and Git keeps its data when its directory is missing, such as
  on a USB disk. The item then reads "Unlock (<reason>)", or "Unlock" without a
  reason, and unlocks at once. A reason with line breaks is shown on one line,
  and a long one is shortened.
- `r` Repair: for a worktree whose directory was moved by hand. It is enabled only
  when the directory is missing. The prompt "Where is <name> now?" takes the
  directory, which is accepted only when its `.git` file names this worktree.
  Otherwise the prompt stays open with "<directory> isn't the directory of <name>."

The main worktree can't be moved or locked, and the menu says so. A worktree
with submodules can't be moved, because Git refuses it. As for a repository
switch, moving the current worktree is refused while a Git operation runs.

### Repositories

- Starting lazygitk never asks anything. Outside a repository, or in a bare one,
  it opens the most recent repository that can be opened. Switch from there with
  `s r` or `s n`.
- When no recent repository can be opened, Status has focus and says
  **No repository open**. The
  main pane and hints bar list the available actions. Repository commands
  and background refreshes become available after you open a working tree.
- [Comparing two files](#comparing-two-files) with `n f` and
  [directories](#comparing-directories) with `n d` work here too.
- In the recent repositories list (`s r`), Delete removes the highlighted
  repository from the list, without asking. The repository itself is not
  touched. The menu stays open with its filter, and the next row is
  highlighted. While the cursor is inside the filter text, and not at its end,
  Delete edits that text instead.
- Press `s n` to open the usual repository path prompt. It starts in the
  launch directory when the workspace is empty, and at the current
  repository's parent otherwise. It lists matching subdirectories as you
  type. Tab completes their common prefix and Down focuses the suggestions.
  `~` and relative paths work. An invalid path stays editable. Escape
  returns to Status. In a repository, `s r` lists recent repositories.
- `n c` clones a repository, with or without one open. It asks for the URL, where
  `~` and relative paths work, and then for the directory to clone into. That is
  prefilled with a directory named after the repository, beside the current
  repository (or in the launch directory). A directory that exists and isn't
  empty, and a file, are refused: the prompt stays open with the text. The clone
  runs in the background, and the status line shows it. Escape stops it, and a
  stopped clone removes what it wrote; if some of it is left, the message says
  where. The submodules are checked out afterwards. When one fails, the repository
  still opens, and an error names the submodules that are not checked out. A
  switch of repository is refused while the clone runs.
- `n r` creates a repository. It asks "Create a repository in:", prefilled with
  the launch directory or the current repository's parent, and creates a missing
  directory. Then it asks for the initial branch, prefilled with Git's configured
  default; blank means Git's default, and an invalid name is refused. A directory
  that is the top directory of a repository is offered to be opened. A directory
  inside another repository is asked about, naming it. A bare repository, or a
  `.git` directory, is refused. The new repository then opens.
- `notARepository` is `skip` by default, which is the above, and `prompt` means
  the same. `create` initializes the launch directory without asking (in a bare
  repository it does what `skip` does), and `quit` exits, saying which directory
  is not in a repository.
- The terminal title shows the top-level directory of the repository or worktree
  you are looking at (a submodule's own directory inside it), with your home
  directory as `~`. It changes with every repository switch, and your terminal's
  previous title comes back when lazygitk exits, where the terminal supports
  saving titles. In tmux it becomes the pane title; `set-titles on` passes it
  to the outer terminal.
- On a repository switch (recent repositories, open by path, worktrees,
  submodules), every pane shows "Loading…" at once, so the old repository's
  content never shows under the new one. The panes fill together, and a toast
  "Opened <repo>" says the switch is complete. Keys pressed meanwhile run
  after it. If the switch fails, the current repository's panes come back
  with the error, and Git commands keep acting on that repository. A failed
  switch does not change the directory the shell is returned to on exit.

### Appearance

- The theme defaults to Catppuccin: Mocha on a dark terminal, Latte on a
  light one, switching when the terminal reports a change. Any theme field you
  set explicitly wins. Text that upstream colours with the terminal's red,
  yellow, green, blue, magenta or cyan (hashes, commit dates, file statuses,
  branch names and so on) uses the palette's Red, Yellow, Green, Blue, Mauve
  and Teal. Colour names in your config still mean the terminal's colours, and
  Git's output keeps its own. The focused pane has a heavy, green
  frame, and its active tab is yellow, or its title when it has no tabs. The
  titles and tabs of the other panes have the default colour, the active tab
  included; popups and menus keep the frame's colour for theirs. No theme field
  changes the title yellow.
- The last part of a path is pale yellow for a file and pale green for a
  directory or submodule; the directories before it are in the normal colour. A
  file's extension has the colour of its kind: scripts green, code and markup
  blue, project and build files magenta, text white, documents pink, data and
  configuration teal, images, audio, video and fonts violet, archives tan, and
  build output, logs and temporary files grey. Other extensions have the file's
  colour. A light terminal gets darker variants. Pane titles, toasts, the
  command log and the output of Git don't use these colours.
- So a name in Files doesn't show what is staged, as it does in upstream: the
  status letters do, and the arrow of a directory, which is green when all of it
  is staged and yellow when part of it is.
- A single file's diff and a whole commit open in the built-in view (for a
  commit, the commit view). Branches and tags show the graph of their commits.
  Notices appear one at a time, each for two seconds, in this order: unreadable usage counts, then ignored key settings.
  On a dark terminal with true colour, changed lines get dark green and red
  backgrounds, a little brighter for the changed words, so that syntax colours
  such as comments stay readable.
- Confirmation and menu prompts are regular weight, with their values in the
  colours the panes use: local branches cyan bold, remotes, remote branches
  and hashes yellow, tags magenta bold, counts bold, paths bold with their last
  part in the colours above, and keys in the
  options bar's colour. In summaries made of `name: value` lines, such as the
  push and pull menus, the names (Branch:, Remote:, ...) are blue and the
  values have no quotes. Values inside menu items are coloured the same way
  ("Mark 5d59a479 as bad", "Filter by path/file.go"), except in a crossed-out
  or faded item. Consequences that destroy work or cannot be undone
  ("is not fully merged", "cannot be undone", "force push") are bold red.
- lazygitk uses true colour when `COLORTERM` says the terminal has it, or
  when the terminal says so itself at startup, as Windows Terminal does
  inside WSL, where `COLORTERM` is usually unset.
- In the commit graph, the selected commit's lines are highlighted without
  cutting other commits' lines; only where a highlighted line runs across
  another lane is it drawn over that lane. Where a line comes in from above
  and another leaves below, both bending to the same side, the cell is drawn
  `┤` or `├` rather than `│`, so it does not look like a lane passing through.
- There is no popup on first run and there are no release notes;
  `disableStartupPopups` is accepted and does nothing. With Status focused, the
  main view says that lazygitk is a fork of lazygit and shows its version, the
  keys to start with and a link to this guide.

### Configuration and installation

- lazygitk keeps its own configuration and state: `lazygitk/` under the
  config and state directories. Per-repository settings come from
  `lazygitk.yml` in the repository's Git directory (`.git/lazygitk.yml` in a
  normal clone) and from `.lazygitk.yml` in each parent directory of the
  repository. A `.lazygitk.yml` at the repository root is not read. Upstream
  lazygit's files are never read or written, and nothing is migrated.
  `CONFIG_DIR` and `LG_CONFIG_FILE` work as upstream.
- `scripts/build_dist.sh` (or `just dist`) and `scripts/build_dist.ps1` build
  portable `lazygitk` binaries into `dist/`.
- lazygitk never checks for or installs updates; upstream's updater would
  replace it with lazygit. Rebuild from source to update.

## Coming from upstream lazygit

| Upstream | lazygitk |
| --- | --- |
| `P` push, `p` pull | `p` push, `u` update, `g l` advanced pull |
| `R` refresh, `r` rebase | F5 refresh, `r` rebase |
| Left/Right or Tab between panes | Tab, Shift+Tab between panes; `h`/`l` between tabs |
| `n`/`N` search results | F3 / Shift+F3 |
| `d` delete, `R` rename, `r` reword | Delete, F2, F2 |
| `d` discards a file's changes from a commit, or the lines of a commit's diff | `?`, then Discard for a file (it has no key); for lines, `g i` to edit the commit at a stop, and change it there. `x` does nothing in a commit's diff |
| `g h s`, `g h u` stage and unstage lines; `e h` edits a hunk in the external editor; `x` on a staged or unstaged line discards or unstages it | In the built-in view of a working file, `x` takes the other side's lines and Ctrl+S saves the side. There is no external editing of a hunk |
| Space to check out a branch | `s c` |
| `-` previous branch | `?`, then "Checkout by name" and `-` |
| `c` checkout by name | "Checkout by name" in `?`; normally select the branch and `s c` |
| Squash and fixup keys, `fixup!` commits | `g c` combine; `a` on the older commit |
| Up and Down in the commit message box step through earlier commits' messages | Up and Down step through the cancelled drafts; see the commit message box above |
| Copy (`C`) and paste (`V`) commits for cherry-pick | `c p` picks the selection; the selection is the copy |
| `z` undo, Ctrl+Z redo | `z u`, `z r` for the edits in a working file's built-in view; Ctrl+Z undoes the side being edited in the merge editor; there is no reflog undo |
| Ctrl+J / Ctrl+K or a mouse drag moves a commit at once | `g i`, then `>` / `<` or a drag, then `c c` |
| `e` in Commits starts a rebase; `i` starts one for the branch | `g i`, then `s` or `b` |
| `y` copy menus with submenus | Flat `y` menu |
| Space or Enter to switch worktree | `s w` |
| Space to enter a submodule | Enter (in Files, also `v s`) |
| Space / `b` / `z` in the merge view | `x` takes a side in the merge editor (`x j`, `x k`, `x J`); Ctrl+Z undoes the side being edited |
| `{` / `}` diff context | `t d -` / `t d +` |
