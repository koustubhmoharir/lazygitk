# lazygitk design principles

lazygitk is a personal fork of lazygit that fixes usability problems with the
upstream interface. These principles govern its current behaviour; check every
new change against them. The keys and behaviour they produce are described in
the [user guide](Guide.md); the code seams are in the [merge guide](MergeGuide.md).

When a design question comes up, first look at how TortoiseGit handles it
(its behaviour, documentation or source). Choices that these principles do not
settle are put to the user before implementation, and the decision is then
recorded here or in the user guide.

## The user stays in control

- **Explicit actions, not automation.** Automatic fetch, periodic file
  refresh, branch forwarding and automatic staging of resolved conflicts are
  off by default. Opening or switching a repository never fetches or moves
  branches. Read-only polling of external ref changes stays on. These are
  defaults, not prohibitions: explicit configuration still turns them on.
- **A checkout includes its submodules, never at the cost of work.** This is
  an exception to the rule above: a checkout, fast-forward, hard reset, merge
  or rebase that the user asks for also updates the submodules that were in
  step with the parent. Nothing is forced, stashed or left on no branch, a
  submodule at a commit of its own stays there, and whatever was not updated
  is said. Discarding all changes stashes those of the submodules, and says so
  before it is confirmed. A hard reset asks whether to keep or stash the
  changes of submodules, whatever Git's settings say.
- **Meaningful choices are presented, not made silently.** Where an operation
  has real alternatives, a menu or confirmation offers them with a sensible
  default. The application never quietly picks one.
- **An answer holds only for the facts it was given.** A reset asks what it
  will do, with the facts read from Git, and runs only while those facts still
  hold: the commit, the branch, the changes it would lose and the state of a
  merge. When they changed, it asks again rather than running on the old
  answer. Git's own refusals are shown as such, and nothing is retried silently.
- **Showing a commit never changes the log silently.** When `w v` or `#` needs
  the log to change before it can show a commit (removing a filter, showing
  all branches, or creating a branch when nothing reaches the commit), it
  asks, with the change selected and Cancel beside it.
  Loading more of the same log is not a change and is not asked about.
- **Tools are never guessed.** With no difftool configured, lazygitk lists the
  tools Git reports and asks which to use. The choice applies to one launch
  unless the user saves it to Git's global config. Escape launches nothing.
- **Risks are shown; the user's choice is respected.** A risk the user has not
  yet seen is shown in a review before anything runs, and that review selects
  the action the user chose, with Cancel (and Escape) beside it. Cancel is
  never the default anywhere: an action the user started is meant to go
  ahead. A risk already shown where the user chose is not asked about again.
  Options known to fail are crossed out with the reason rather than left to
  fail.
- **No redundant reviews.** When a menu already shows the source, destination
  and options, choosing its action runs it; a second confirmation is shown
  only when something new is at stake (replacing tracking, force-with-lease).
  A rename changes only a name, so it asks nothing; the name prompt is the
  question.
- **Labels name what will change.** Labels and confirmations distinguish the
  selected object, the checked-out branch and the operation's destination,
  and explain the consequences (history rewrite, files touched, reset mode).
- **Destructive changes always confirm.** Discarding changes asks every time,
  even when an upstream setting would skip the warning. `x` in the built-in view
  of a working file is the exception: it makes an unsaved edit that `z u` undoes,
  because nothing is written until Ctrl+S, which is the step that asks.
  There is no reflog undo: not every operation can be undone, so an undo that
  covered several of them would promise more than it can keep. Reset, checkout
  and the Reflog pane reach earlier states instead.

- **An action leaves the user where they started it.** It never moves the focus
  to another pane, unless going there is its purpose (show in Commits, a log
  filter, View conflicts, an interactive rebase whose list is edited in Commits)
  or the pane it started in has nothing left to show.

- **Merge versions have stable identities.** Base, J, K and Final describe
  roles independent of their screen positions. Only Work can be edited.
  Changing focus or taking a version leaves the comparison reference alone.
  Taking a complete conflict is the decision. Keep the result in place for
  further edits, with no confirmation or automatic jump. Staging and
  continuing remain separate from the editor. Preview the selected file in
  pane 0 alongside its list. Opening it in Full keeps that layout and
  selection. Clicking a visible line keeps it under the pointer.
- **Match the preview to the question.** A merge filter comparing two
  versions opens that pair. An explicit layout choice persists across files
  within the category. Clearing the category restores the previous layout.
  Show counts before applying a category and let Escape undo the most recent
  category or glob before leaving the file list.

## Operations act on what was selected

- **Selection is captured when an action starts.** The commit, branch or file
  selected at that moment is the target through every prompt and worker; a
  later selection change cannot redirect it. If the repository or target
  changed before the operation runs, the flow asks again instead of guessing.
- **The selected object, not the checked-out one.** Push, fast-forward,
  rename, delete, placement and comparisons act on the selected ref or commit.
  In Commits, push and pull act on the branch at the selected commit, and ask
  which when several branches are there. Actions on the current branch say so
  in their label.
- **A collapsed row stands for all its commits.** It is never partly selected: a
  selected commit of a partly selected sequence has a row of its own. A command acts
  on every commit of the row, and says how many when it changes them, or is
  unavailable; it never acts on only the newest.
- **A multi-selection is never narrowed silently.** While a commit list (Commits,
  Sub-commits, Reflog) holds an explicit selection, a command either acts on the whole set or is disabled
  with the reason "Clear the selection first with t c."; it never falls back to
  the cursor commit. Clearing the selection has its own key, `t c`, which keeps
  a log filter, because Escape unwinds the filter first. Only inspection (Enter, `v` and the main view) follows the
  cursor, which the highlight marks.
  The same holds for the selection of Branches, Remote branches and Tags, which
  is a set of ref names rather than commits (see the Guide's "Selecting several
  branches or tags"): Delete, `b f`, `w a` and `w d` act on all of it, every
  other command on the selected ref is disabled with the same reason, and the
  branch sync commands are too. A selected ref that a refresh finds deleted
  leaves the set without a notice, since the ref no longer exists; that is the
  one narrowing the set makes by itself.
  The set is kept by commit identity: commits hidden by a filter, beyond the
  loaded list or rewritten elsewhere stay selected and counted, and a notice
  names rewritten ones. Only commits whose objects no longer exist leave it,
  with a notice.
- **Never switch the checkout to simulate an operation.** Operations that
  would need another worktree (merging or rebasing into a branch that is not
  checked out) are not offered; the user checks out explicitly.

## Git does the work, and its answer stands

- **The view is never a source of facts.** A list says which object the user
  picked, and nothing else. What a commit's parent is, where HEAD is, which
  commits belong to a branch and whether an operation is in progress are read
  from Git when the command runs: lists are filtered, limited, sorted, can show
  other branches and can be out of date.
- **A filter hides rows; it does not disable commands.** A command that acts on the
  selected objects runs with the filter on and keeps it. One that needs the whole
  list offers to remove the filter and then does what was asked. A review marks the
  selected objects that the view does not show.
- **File filters compose.** Keep the glob independent of text search,
  file status and commit log filters. Show its scope and match count.
  Directory actions use the matching files even when a directory is collapsed.
  Directly opening one file takes precedence over a saved list filter.
- **Native Git, normal concurrency.** Operations use one native Git command
  or ref transaction where possible, recheck state just before writing, and
  rely on Git's own locks. The fork adds no locks, retries or assumed
  rollback. lazygitk's own files (command usage counts and commit drafts) are
  the exception: each update takes an OS file lock, so several instances can
  share them.
- **Refuse rather than guess.** Ambiguous input, unsupported topology or an
  occupied worktree is refused with the reason. Git's own error is shown when
  it rejects an operation, and the panes refresh to the actual state.
- **A deletion names what it removes, and removes only what was reviewed.** A
  deletion counts the commits that it would leave unreachable from any branch
  (tags, stashes and a detached HEAD do not count), and says so before it runs
  when there are some. A local branch is deleted without a question when the
  count is zero. A remote branch is pushed with a lease on the commit its
  remote-tracking ref had at review, so a server branch that moved is kept; its
  count covers the commits of that remote-tracking ref, and a count that grew
  after review is refused. Remote branches are never typed in: a choice that
  cannot be made is crossed out with its reason.
- **Never publish a broken parent.** A push never publishes a parent commit
  that needs unpublished submodule commits. Publishing them first is offered;
  pushing only the parent is not.
- **Commit first; never stash implicitly.** No flow stashes on the user's
  behalf or offers autostash. Rebases require no tracked changes (harmless
  untracked files are fine, and Git rejects real collisions). Checkouts carry
  dirty files when Git can, and otherwise report the files in the way. A squash
  is crossed out while files are staged, because it would mix them with its result.
- **Ignored files are protected.** Where an operation could overwrite ignored
  files, a review lists them and the user approves that risk explicitly; the
  approval is selected, since the user already chose the operation.
- **The terminal is handed over only when Git may need it.** A fast-forward
  needs neither a terminal nor a prompt, so it runs in the app. A merge or
  rebase returns by itself on success or on the conflicts the app presents.
  It waits for Enter only after other failures, when Git's output is worth
  reading. The same holds for lazygitk's own commands, such as commits,
  editors, tags, combine and git-flow. Difftools, merge tools and custom
  commands keep `promptToReturnFromSubprocess`, since their output may be the result.

## Keys

- **Fixed keys.** Keybindings are not configurable. Upstream's key settings
  overlap once letters are case-insensitive, so they are ignored with a
  startup notice.
- **One meaning per key path.** A key or path means the same verb in every
  pane; only the selected object differs. Unrelated operations never share a
  path. Where a pane has nothing for that verb, the key does nothing: no
  fallback to another binding, no error toast. After such an empty group key,
  typed keys are ignored for half a second (see Prefix groups), so a mistyped
  path cannot run a global command.
- **Typed keys are text in an editor.** While the diff editor has the focus,
  every letter, digit, symbol and space is typed into the text. No prefix or
  command starts from them, so `q`, `x`, `v`, `?`, `+` and space are text, and
  Ctrl+C does not quit. Alt with a review key ([, ], b or x) performs the
  corresponding change operation while typing. Taking changes requires
  whole lines and is one unsaved, undoable edit. The editor's other keys are its own (see the user guide).
  A Ctrl or Alt key the editor does not use does nothing there, and so does a
  function key other than F5 (refresh) and F6 (switch side), so no global key
  runs from the text.
- **Letters are case-insensitive; punctuation is literal.** `p` and `P` are
  the same key. Shift+J and Shift+K extend the
  selection like Shift+Down and Shift+Up, since `j` and `k` move it.
  In the merge editor, Shift also selects both inputs in the take menu
  and hides Base in the horizontal or vertical layout choices.
  Shifted punctuation is its own key, so `<` and `>` move commits while `,`
  and `.` do nothing.
- **No Ctrl for core actions.** The only Ctrl keys are editor controls inside
  modal text fields, the tab keys Ctrl+PageUp and Ctrl+PageDown (`t [` and
  `t ]` do the same), and the controls of the diff editor: Ctrl+S saves the side
  it edits, and its typing keys (Ctrl+Z and Ctrl+Y for undo and redo, Ctrl+A,
  Ctrl+C, Ctrl+X, Ctrl+V and the word keys). Review uses these same controls
  for copying in Text, undo and redo in Row, and saving the editable side.
  F6 moves review focus independently of write access. In Edit it switches
  sides only when both are writable. Outside working comparisons Ctrl+S keeps
  its global filter menu.
- **Prefix groups.** The first key of a path opens a visible menu and never
  changes anything by itself; the next key picks an item or a nested menu.
  A menu never times out. The one timed state is the short window after a
  group key with nothing to offer: it ignores typed keys and never runs
  anything. Escape steps back one level.
  Menu entries appear in the keymap's declaration order. The groups are:
  `v` inspect, `e` external applications, `d` diff and merge, `s` switch and reset, `n` new, `c` cherry-pick and continue, `z`
  undo/redo, `y` copy, `b` branch management, `g` less common Git operations, `w` filters, and `t`
  view, navigation and app tools (nothing under `w` or `t` changes the
  repository). `/` stays the pane's own text filter or search.
- **Short keys for frequent or repeated actions.** Actions used often, or
  pressed several times in a row, get single keys; occasional ones get two-
  or three-key paths. Deliberate friction is kept where it prevents surprises:
  `u` may fetch, but must wait for a fresh, explicit integration choice.
  Discard keystrokes buffered while preparing that decision. Keep advanced
  pull under `g l`. Without fetching, `b f` advances the selected branches
  to their own upstreams and `m` integrates into the checkout. Selecting
  several branches never changes the destination of a merge. In diff and
  merge editing, bare `b` keeps its block selection role.
- **Discovery follows context.** Rank applicable hints by command, with
  built-in inspection ahead of external tools. While commits are selected,
  clearing the selection comes first. F10 and right-click show
  the same item actions and prefix groups as keyboard dispatch. Keep the
  complete palette available separately. Launching an external application
  always takes a deliberate path under `e`.
- **Hints are buttons.** Follow Termex’s key-first layout. Colour the key
  separately and give the entire action one background and one click target.
  Use regular text and a subtle button background that follows the terminal’s
  light or dark appearance. Keep the text contrast stronger than the button
  boundary. Separate distinct actions, even opposite directions. Fit whole actions
  before aliases. Keep mode text, messages and gaps outside the targets.
  Activate on release in the original context with the same guards as the
  keyboard. The bar never takes focus.
- **Unusual and destructive operations get no easy keys.** An operation that
  rewrites history, or that few users want often, has no single key and no
  short path; the `?` palette runs it, with its confirmation. Discarding a
  file's changes from a commit is the example: it rewrites the commit, so it
  has no key, and `x` does nothing in a commit's diff. The reason is that a key
  pressed by habit must never rewrite history, and a key that does nothing
  where the action would be dangerous is safer than one that prompts.
- **History is rearranged only inside a rebase the user started.** Moving
  commits and marking them for editing have easy keys (`<`, `>`, `g e p`, a mouse
  drag) because they only edit the list of a paused rebase. Outside one they
  change nothing and name the key that starts it, `g i`, whose menu says how many
  commits each choice replays. Single edits that ask first (drop, amend, hard
  reset) keep their keys.
- **Shared roles.**
  - Enter goes in: it opens a layer that Escape leaves (a list, a focused
    diff, conflict resolution, a submodule). Switching worktree is not going
    in: nothing returns from it.
  - Space toggles membership (staged, selected, picked) and
    never navigates. In a built-in comparison it toggles Row and Text.
  - `v` chooses how to go in, as a menu, only where there is more than one
    way; Enter is its first entry.
  - `c` in Files commits, or continues the operation in progress; it is never
    a commit shortcut elsewhere.
  - `/` opens the pane's text tool: search where the pane has search, filter
    where it has a filter.
  - Escape leaves the current layer or mode; it never discards files. Where
    there is nothing to leave, it stops a running Git command, and it asks first
    unless the command only reads, fetches or pushes. Where leaving loses
    something that takes more than a key to get back (a comparison, a merge
    review), it asks first, once.
- **Starting asks nothing.** lazygitk is a terminal UI, not a command that
  asks questions: it opens what it can, and offers the rest inside the UI.
- **Everything is discoverable.** Every action is in the `?` palette with its
  full key path, including actions without keys, whether or not it applies
  now. The palette is organized by pane and then by key group, so it teaches
  the key structure. A popup's commands are listed only while it is focused;
  from a pane they are noise. Unavailable actions are faded when they have nothing to
  act on here and crossed out when a precondition fails, in every menu.
- **Every menu action has a key.** A menu item shows its key and a `→`;
  items without a key of their own are numbered 1-9, except in menus where
  typing filters and in prefix menus. A toggle shows its state as a checkbox,
  not as text, and the prompt does not repeat it.

## Appearance

- Theme colours default to Catppuccin (Mocha on dark terminals, Latte on light
  ones); explicitly configured theme fields win. The focused pane has a heavy,
  green frame, which is easy to tell from the grey of the others.
- Text that the fork draws uses the palette's colours rather than the
  terminal's basic ones, so that its colours are known and contrast is
  predictable. Colour names in the user's config keep the terminal's colours,
  and Git's output is left alone.
- Colour in a path says what the path is, as in termex: only its last part is
  coloured, as a file or a directory, and an extension by its kind. State has
  marks of its own (status letters, directory arrows) and never
  colours a name, except that a missing worktree is red.
- Yellow in a title marks where the focus is: the active tab of the focused
  pane, or the title of a focused pane without tabs. It is distinct from the
  focused frame's colour. The titles and tabs of every other pane have the
  default colour. Popups and menus keep the frame's colour: they are not panes
  to find your way between.
- **A large file is shown and edited like any other.** The built-in views have no
  size limit. Rows are shown without waiting for syntax colours, which follow for
  the visible lines first and never move the view or the selection. Work that grows
  with the file is done on a worker, or only for the part that changed or is on the
  screen, and ends when the file is left.
- In the commit lists, the highlight means the current row and a block on the
  hash means selected. The block takes no space, so no column shifts when a
  selection starts or ends. It has the hash's colour behind black or white
  text, chosen by contrast, and does not depend on the highlight, so it reads
  the same on the current row as on any other.
- A single file's diff opens in the built-in view. Directories and whole commits
  are shown by their pages in it, and submodules by Git's own diff.
- Explicit comparisons use the built-in viewer by default. Keep Working on the
  right. Preview a typed revision against another commit with both subjects and
  an opportunity to swap.
  Reserve the file list's `x` for taking files into Working. A whole-file
  restore asks before changing disk and always preserves the index.
- A built-in comparison starts with a row cursor on the right. Show selections
  on actual line numbers. Distinguish read-only text inspection with a block
  cursor and typing with a bar. Show the mode and its shortcuts in the hints
  bar. Never silently move from a read-only side to an editable one on Enter.
- Blame keeps the source in view. It uses the read-only text cursor throughout,
  with attribution fixed beside the source. Reserve the line-number background
  for absolute age so colors stay comparable across revisions. Show the selected subject from the
  blame data and load full commit messages only on request.
- A commit's or stash entry's diff is read-only. `x` does nothing there.
- No diff or file is drawn by another program. External tools (`e d …`, `e m`) are
  opened only when asked for. A performance problem is fixed at its cause, not
  avoided with a limit or a fallback.
- A conflict is resolved case by case in the merge editor, so nothing resolves all
  conflicts of a file from one side or both. A whole file can be taken from one side.
- Focusing a diff never changes how it is shown. Acting on lines requires rows
  that can be placed in the file; where they can't, the line actions say so
  instead.
- Prompts highlight what the decision is about: each value in a confirmation
  or menu prompt is styled by its kind, as the panes style it, and each
  destructive or irreversible consequence is bold red. The sentence itself is
  plain. In `name: value` lines the name and its colon are a label colour
  and the value has no quotes; summaries are written as such lines. New
  prompts mark their values, labels and consequences (`promptmark`). Menu
  item labels mark their values too, without quotes.
- **Focus never rearranges the screen.** A screen mode enlarges the area
  (side panels or main views) where `+` was pressed. Moving focus, by key or
  click, keeps the layout; only focusing a pane that the layout hides shrinks
  the mode, just enough to show it (either full area becomes half,
  skipping main half when the command log is already hidden). `+` in the other area starts that
  area from normal. Filters never change the screen mode either; only `+` and
  `-` do, and `w v` and `#`, whose purpose is to show a commit in Commits,
  raise a normal side area to half. Entering diff Edit or opening the merge
  editor temporarily fills the workspace. Leaving restores the prior mode.
  Full gives one pane the entire workspace with a header in place of the
  frame, preserving the title, subtitle and clickable tabs.
- A view of one object shows its values in full: a commit's page gives the
  time and offset of its dates, not only the day. Only lists and columns that
  are short of width shorten their values.

## Wording of messages

Prompts, warnings, errors and the other text of an operation say what is
true, briefly and in natural words. Upstream's messages are included, above
all where the fork changed how or when they are shown. New texts are shown to
the user as before and after.

- A question comes first, then its consequences, then what the user can do.
- The tense tells whether something was done. Before the user agrees it is
  "will" or "may"; afterwards it is the past. "The branches are moved" can be
  read as either, so it is never used for what is only proposed.
- A message about an action that stopped or is unavailable names the action, the
  object and the actual reason: "Several branches are selected. Only one can be
  pushed at a time.", not "Select one local branch." Different reasons have
  different messages. Progress says what is being done to what.
- Losses are counted where Git can tell: "5 commits may become unreachable."
- Say what happens. Say what does not happen only where the user could
  reasonably expect it.
- Use Git's terms where they are well named. The others are decided one by one
  with the user and listed here.
  - A branch *tracks* another one, its *tracking branch*; not "upstream".
  - The *current branch*, not the checked-out one.
  - A *directory*, not a folder. An input for one asks for its path:
    "Repository directory path:".
  - "Lease" only in the label `Force push (with lease)`; the question explains
    the effect.
- An error says what is wrong and, where there is one, the way out. One that
  only a bug can cause says that it is a bug in lazygitk, and keeps the details
  that help to find it.
- The same situation has the same words everywhere.
- Changed upstream texts are set in `fork_english.go`, not in `english.go`.

## Coexistence with upstream

- lazygitk keeps its own configuration and state (`lazygitk/` directories,
  `lazygitk.yml` repository files) and never reads or writes upstream
  lazygit's.
- Fork code lives in additive modules with small, commented integration points
  so that upstream merges stay feasible. Where fork code replaces an upstream
  path, the integration point says what it replaces and why, and the merge
  guide records it.
