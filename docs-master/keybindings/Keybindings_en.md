_This file is auto-generated. To update, make the changes in the pkg/i18n directory and then run `go generate ./...` from the project root._

# Lazygit Keybindings

## Global keybindings

| Key | Action | Info |
|-----|--------|-------------|
| `` <alt+up>, <pgup> (fn+up/shift+k) `` | Scroll up main window |  |
| `` <alt+down>, <pgdown> (fn+down/shift+j) `` | Scroll down main window |  |
| `` t l c `` | View command log options | View options for the command log e.g. show/hide the command log and focus the command log. |
| `` u `` | Update branch | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` p `` | Push | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` g l `` | Pull | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` t d > `` | Increase rename similarity threshold | Increase the similarity threshold for a deletion and addition pair to be treated as a rename.<br><br>The default can be changed in the config file with the key 'git.renameSimilarityThreshold'. |
| `` t d < `` | Decrease rename similarity threshold | Decrease the similarity threshold for a deletion and addition pair to be treated as a rename.<br><br>The default can be changed in the config file with the key 'git.renameSimilarityThreshold'. |
| `` t d + `` | Increase diff context size | Increase the amount of the context shown around changes in the diff view.<br><br>The default can be changed in the config file with the key 'git.diffContextSize'. |
| `` t d - `` | Decrease diff context size | Decrease the amount of the context shown around changes in the diff view.<br><br>The default can be changed in the config file with the key 'git.diffContextSize'. |
| `` ~, t d a `` | Show the whole file | Show the whole file rather than the context around each change, in the built-in diff view. The choice stays for this session. |
| `` \, t d s `` | Cycle the diff layout | Cycle the built-in diff view between automatic, side by side and inline. Automatic is side by side when the pane is wide enough. The choice stays for this session. |
| `` t d l `` | Syntax language | Choose the language that this file is coloured as. The choice applies to every file with the same extension in this repository, or to every file with the same name if it has no extension. |
| `` t d m `` | Detect moved and copied lines |  |
| `` c p `` | Cherry-pick |  |
| `` c n `` | Cherry-pick without committing |  |
| `` c c `` | Continue the operation in progress |  |
| `` g n `` | Name and email | Set the name and email that commits are made with, here or in all repositories. |
| `` f `` | Fetch | Fetch changes from remote. |
| `` : `` | Execute shell command | Bring up a prompt where you can enter a shell command to execute. |
| `` g h o `` | View custom patch options |  |
| `` g o `` | View merge/rebase options | View options to abort/continue/skip the current merge/rebase. |
| `` <f5> `` | Refresh | Refresh the git state (i.e. run `git status`, `git branch`, etc in background to update the contents of panels). This does not run `git fetch`. |
| `` =, + `` | Next screen mode (normal/half/fullscreen) |  |
| `` - `` | Prev screen mode |  |
| `` t n j `` | Jump to file in diff | Pick one of the files of the diff shown in the main view, and scroll the main view to it. The focus stays in this panel. |
| `` <esc> `` | Cancel |  |
| `` ? `` | Open keybindings menu |  |
| `` q `` | Quit |  |
| `` t a s `` | Suspend the application |  |
| `` t d w `` | Toggle whitespace | Toggle whether or not whitespace changes are shown in the diff view.<br><br>The default can be changed in the config file with the key 'git.ignoreWhitespaceInDiffView'. |
| `` e a `` | Edit config file | Open file in external editor. |
| `` w p `` | Filter by path |  |
| `` w u `` | Filter by author |  |
| `` w m `` | Filter by message |  |
| `` w t `` | Filter by added or removed text |  |
| `` w c `` | Clear the log filter |  |
| `` <f10> `` | Context menu |  |

## List panel navigation

| Key | Action | Info |
|-----|--------|-------------|
| `` 1 `` | Focus Status panel |  |
| `` 2 `` | Focus Files panel |  |
| `` 3 `` | Focus Branches panel |  |
| `` 4 `` | Focus Commits panel |  |
| `` 5 `` | Focus Stash panel |  |
| `` <pgup> `` | Previous page |  |
| `` <pgdown> `` | Next page |  |
| `` <home> `` | Scroll to top |  |
| `` <end> `` | Scroll to bottom |  |
| `` t h r `` | Toggle range select |  |
| `` <shift+down>, J `` | Range select down |  |
| `` <shift+up>, K `` | Range select up |  |
| `` / `` | Search the current view by text |  |
| `` , `` | Previous page |  |
| `` . `` | Next page |  |
| `` <, <home> `` | Scroll to top |  |
| `` >, <end> `` | Scroll to bottom |  |
| `` <alt+left> `` | Scroll left |  |
| `` <alt+right> `` | Scroll right |  |
| `` <ctrl+pgdown>, t ] `` | Next tab |  |
| `` <ctrl+pgup>, t [ `` | Previous tab |  |

## All files

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | Filter the current view by text |  |
| `` 0 `` | Focus main view |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | Toggle staged for selected file. |
| `` x `` | Delete ignored files |  |
| `` i `` | Ignore or exclude file |  |
| `` v i `` | Why is this ignored? |  |
| `` w s `` | Filter files by status |  |
| `` <enter> `` | Focus file diff / Collapse directory |  |
| `` e e `` | Edit | Open file in external editor. |
| `` e o `` | Open file | Open file in default application. |
| `` t t t `` | Toggle file tree view | Toggle file view between flat and tree layout. Flat layout shows all file paths in a single list, tree layout groups files by directory.<br><br>The default can be changed in the config file with the key 'gui.showFileTree'. |
| `` t t c `` | Collapse all files | Collapse all directories in the files tree |
| `` t t e `` | Expand all files | Expand all directories in the file tree |
| `` v b `` | Blame the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` y n `` | Copy file name |  |
| `` y f `` | Copy absolute path |  |
| `` y p `` | Relative path |  |
| `` y c `` | Copy file content |  |

## Blame

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Show the commit's changed files |  |
| `` <shift+enter> `` | Show commit message |  |
| `` v b `` | Blame the version before this line's commit |  |
| `` w v `` | Show in Commits |  |
| `` y h `` | Copy abbreviated commit hash to clipboard |  |
| `` y d `` | Copy the selected line |  |
| `` e e `` | Edit the working file at this line |  |
| `` <esc> `` | Return to files panel |  |
| `` / `` | Search the current view by text |  |

## Commit files

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | Copy path to clipboard |  |
| `` d w `` | Compare with the working files |  |
| `` d p `` | Compare with the previous commit |  |
| `` e d f `` | Compare with a working file… |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` e d w `` | Compare with the working files (external) |  |
| `` e d p `` | Compare with the previous commit (external) |  |
| `` e d c `` | Compare with another commit or branch… (external) |  |
| `` d m `` | Review a two-parent merge |  |
| `` w g `` | Filter files by glob |  |
| `` g v f `` | Restore files into Working | Restore whole files without changing the index |
| `` e o `` | Open file | Open file in default application. |
| `` e e `` | Edit | Open file in external editor. |
| `` e d d `` | Open external diff tool (git difftool) |  |
| `` <space>, g h t `` | Toggle file included in patch | Toggle whether the file is included in the custom patch. See https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches. |
| `` g h a `` | Toggle all files | Add/remove all commit's files to custom patch. See https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches. |
| `` <enter> `` | Focus file diff / Toggle directory | If a file is selected, focus its diff so you can act on individual lines. If it is a directory, collapse or expand it. |
| `` t t t `` | Toggle file tree view | Toggle file view between flat and tree layout. Flat layout shows all file paths in a single list, tree layout groups files by directory.<br><br>The default can be changed in the config file with the key 'gui.showFileTree'. |
| `` t t c `` | Collapse all files | Collapse all directories in the files tree |
| `` t t e `` | Expand all files | Expand all directories in the file tree |
| `` v b `` | Blame the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` y n `` | Copy file name |  |
| `` y f `` | Copy absolute path |  |
| `` y d `` | Copy file diff |  |
| `` y c `` | Copy file content |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` w s `` | Filter merge files |  |
| `` d r `` | Reverse comparison |  |
| `` x `` | Take whole files into Working |  |
| `` 0 `` | Focus main view |  |
| `` / `` | Filter the current view by text |  |

## Commit summary

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Confirm |  |
| `` <esc> `` | Close |  |
| `` <up>, k `` | Recall older cancelled message |  |
| `` <down>, j `` | Recall newer cancelled message |  |

## Commits

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` g b `` | View bisect options |  |
| `` m `` | Merge selected branch into current… | View options for merging the selected item into the current branch (regular merge, squash merge) |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` <f2> `` | Reword | Reword the selected commit's message. |
| `` e r `` | Reword with editor |  |
| `` <delete> `` | Drop | Drop the selected commit. This will remove the commit from the branch via a rebase. If the commit makes changes that later commits depend on, you may need to resolve merge conflicts. |
| `` g e p `` | Edit (pause the rebase after this commit) | During an interactive rebase, mark the selected commit so that the rebase pauses after it when you continue, to allow you to make changes. |
| `` g i `` | Start interactive rebase | Choose where the rebase starts. All commits of the branch starts from the base of the branch, which is the first merge commit or main branch commit below it, and pauses before its first commit. From the selected commit pauses right after it, so that you can change it. When the rebase is paused, use the rebase options menu to continue or abort it. |
| `` g r p `` | Pick | Mark the selected commit to be picked (when mid-rebase). This means that the commit will be retained upon continuing the rebase. |
| `` > `` | Move commit down one |  |
| `` < `` | Move commit up one |  |
| `` c p `` | Cherry-pick |  |
| `` g r b `` | Mark as base commit for rebase | Select a base commit for the next rebase. When you rebase onto a branch, only commits above the base commit will be brought across. This uses the `git rebase --onto` command. |
| `` a `` | Amend | Amend commit with staged changes. If the selected commit is the HEAD commit, this will perform `git commit --amend`. Otherwise the commit will be amended via a rebase. |
| `` g e a `` | Amend commit attribute | Set/Reset commit author or set co-author. |
| `` g v c `` | Revert | Create a revert commit for the selected commit, which applies the selected commit's changes in reverse. |
| `` g v n `` | Revert without committing |  |
| `` n t `` | Tag commit | Create a new tag pointing at the selected commit. You'll be prompted to enter a tag name and optional description. |
| `` t l o `` | View log options | View options for commit log e.g. changing sort order, hiding the git graph, showing the whole git graph. |
| `` e p v `` | Open pull request in browser |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` w a `` | Show selected commits and their ancestors |  |
| `` w d `` | Show selected commits and their descendants |  |
| `` w b `` | Show branch / tag |  |
| `` # `` | Go to branch, tag or commit |  |
| `` <right> `` | Expand collapsed commits |  |
| `` <left> `` | Collapse commits |  |
| `` <enter> `` | List the row's commits |  |
| `` w s `` | Simplified graph |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | Hard reset |  |
| `` s m `` | Mixed reset |  |
| `` s s `` | Soft reset |  |
| `` d w `` | Compare with the working files |  |
| `` d p `` | Compare with the previous commit |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` e d w `` | Compare with the working files (external) |  |
| `` e d p `` | Compare with the previous commit (external) |  |
| `` e d c `` | Compare with another commit or branch… (external) |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d d `` | Compare the two selected commits |  |
| `` d m `` | Review a two-parent merge |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` r `` | Rebase current branch onto this commit… | Rebase the checked-out branch onto the selected commit. Requires no tracked changes; never stashes or updates other branch refs. Independent of the marked base. |
| `` g c `` | Combine selected commits |  |
| `` s c `` | Checkout | Checkout the selected commit as a detached HEAD. |
| `` e b `` | Open commit in browser |  |
| `` g m n `` | Move commits to new branch | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | New worktree |  |
| `` e d d `` | Open external diff tool (git difftool) |  |
| `` t l s `` | Select commits of current branch |  |
| `` y h `` | Copy commit hash |  |
| `` y s `` | Copy commit subject |  |
| `` y m `` | Copy commit message |  |
| `` y b `` | Copy commit message body |  |
| `` y u `` | Copy commit URL |  |
| `` y d `` | Copy commit diff |  |
| `` y a `` | Copy commit author |  |
| `` y t `` | Copy commit tags |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` 0 `` | Focus main view |  |
| `` <enter> `` | Changed files |  |
| `` v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | Search the current view by text |  |

## Compared directories

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | Filter the current view by text |  |
| `` 0 `` | Focus main view |  |
| `` w g `` | Filter files by glob |  |
| `` <enter> `` | Open folder or go to diff |  |
| `` x `` | Copy or delete files |  |
| `` t t t `` | Toggle file tree view | Toggle file view between flat and tree layout. Flat layout shows all file paths in a single list, tree layout groups files by directory.<br><br>The default can be changed in the config file with the key 'gui.showFileTree'. |
| `` t t c `` | Collapse all files | Collapse all directories in the files tree |
| `` t t e `` | Expand all files | Expand all directories in the file tree |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |

## Confirmation panel

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Confirm |  |
| `` <esc> `` | Close/Cancel |  |
| `` <ctrl+o> `` | Copy to clipboard |  |

## Editing the file in the diff

| Key | Action | Info |
|-----|--------|-------------|
| `` <esc> `` | Back to the diff |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch the side that is edited |  |

## Files

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | Copy path to clipboard |  |
| `` v f `` | All files |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | Toggle staged for selected file. |
| `` w s `` | Filter files by status |  |
| `` c `` | Commit | Commit staged changes. |
| `` g e n `` | Commit changes without pre-commit hook |  |
| `` a `` | Amend last commit |  |
| `` e c `` | Commit changes using git editor |  |
| `` e e `` | Edit | Open file in external editor. |
| `` e o `` | Open file | Open file in default application. |
| `` i `` | Ignore or exclude file |  |
| `` <f5> `` | Refresh | Refresh the git state (i.e. run `git status`, `git branch`, etc in background to update the contents of panels). This does not run `git fetch`. |
| `` g s s `` | Stash | Stash all changes. For other variations of stashing, use the view stash options keybinding. |
| `` g s o `` | View stash options | View stash options (e.g. stash all, stash staged, stash unstaged). |
| `` x `` | Discard | View options for discarding changes to the selected file. |
| `` g z u `` | View upstream reset options |  |
| `` g z w `` | Reset | View reset options for working tree (e.g. nuking the working tree). |
| `` t t t `` | Toggle file tree view | Toggle file view between flat and tree layout. Flat layout shows all file paths in a single list, tree layout groups files by directory.<br><br>The default can be changed in the config file with the key 'gui.showFileTree'. |
| `` e d d `` | Open external diff tool (git difftool) |  |
| `` t t c `` | Collapse all files | Collapse all directories in the files tree |
| `` t t e `` | Expand all files | Expand all directories in the file tree |
| `` y n `` | Copy file name |  |
| `` y f `` | Copy absolute path |  |
| `` y d `` | Copy file diff |  |
| `` y w `` | Copy all files diff |  |
| `` d w `` | Compare with HEAD |  |
| `` d s `` | Compare with the staged version |  |
| `` d c `` | Compare with a commit or branch… |  |
| `` e d w `` | Compare with HEAD (external) |  |
| `` e d s `` | Compare with the staged version (external) |  |
| `` e d c `` | Compare with a commit or branch… (external) |  |
| `` e m `` | Open merge tool |  |
| `` v b `` | Blame the file |  |
| `` v i `` | Why is this ignored? |  |
| `` v r `` | Resolve conflict |  |
| `` v s `` | Enter submodule |  |
| `` v d `` | Show diff |  |
| `` g u s `` | Update submodule | Update selected submodule. |
| `` t n d `` | Next comparison of the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` <enter> `` | Inspect file | Focus the selected file's diff. A conflicted file opens its resolution, and a submodule entry enters the submodule. |
| `` 0 `` | Focus main view |  |
| `` / `` | Filter the current view by text |  |

## Input prompt

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Confirm |  |
| `` <esc> `` | Close/Cancel |  |

## Local branches

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | Copy branch name to clipboard |  |
| `` y h `` | Copy commit hash |  |
| `` y i `` | Copy abbreviated commit hash |  |
| `` y s `` | Copy commit subject |  |
| `` y m `` | Copy commit message |  |
| `` y b `` | Copy commit message body |  |
| `` y u `` | Copy commit URL |  |
| `` y d `` | Copy commit diff |  |
| `` y a `` | Copy commit author |  |
| `` y t `` | Copy commit tags |  |
| `` s d `` | Checkout detached HEAD |  |
| `` g y `` | Show git-flow options |  |
| `` s h `` | Hard reset |  |
| `` s m `` | Mixed reset |  |
| `` s s `` | Soft reset |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` w b `` | Show branch / tag |  |
| `` w v `` | Show in Commits |  |
| `` s c `` | Checkout | Checkout selected item. |
| `` g m n `` | Move commits to new branch | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | New worktree |  |
| `` e p c `` | Create pull request |  |
| `` e p o `` | View create pull request options |  |
| `` e p v `` | Open pull request in browser |  |
| `` y r `` | Copy pull request URL to clipboard |  |
| `` <delete> `` | Delete | View delete options for local/remote branch. |
| `` r `` | Rebase current onto selected branch… | Rebase the checked-out branch onto the selected branch. |
| `` m `` | Merge selected branch into current… | View options for merging the selected item into the current branch (regular merge, squash merge) |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` n t `` | New tag |  |
| `` t s o `` | Sort order |  |
| `` <f2> `` | Rename branch |  |
| `` b t `` | View upstream options | View options relating to the branch's upstream e.g. setting/unsetting the upstream and resetting to the upstream. |
| `` e d d `` | Open external diff tool (git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | Focus main view |  |
| `` <enter> `` | View commits |  |
| `` / `` | Filter the current view by text |  |

## Main panel (normal)

| Key | Action | Info |
|-----|--------|-------------|
| `` <mouse wheel down> (fn+up) `` | Scroll down |  |
| `` <mouse wheel up> (fn+down) `` | Scroll up |  |
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | Toggle hunk selection | Toggle line-by-line vs. hunk selection mode. |
| `` e e `` | Edit file | Open file in external editor. |
| `` g h t `` | Toggle lines in patch |  |
| `` <space> `` | Toggle lines in patch |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | Go to previous hunk |  |
| `` ], t n h `` | Go to next hunk |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | Exit back to side panel |  |
| `` g e n `` | Commit changes without pre-commit hook |  |
| `` e c `` | Commit changes using git editor |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | Search the current view by text |  |

## Menu

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | Filter the current view by text |  |
| `` <enter> `` | Execute |  |
| `` <esc> `` | Close/Cancel |  |

## Reflog

| Key | Action | Info |
|-----|--------|-------------|
| `` y h `` | Copy commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | Hard reset |  |
| `` s m `` | Mixed reset |  |
| `` s s `` | Soft reset |  |
| `` d w `` | Compare with the working files |  |
| `` d p `` | Compare with the previous commit |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` e d w `` | Compare with the working files (external) |  |
| `` e d p `` | Compare with the previous commit (external) |  |
| `` e d c `` | Compare with another commit or branch… (external) |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d d `` | Compare the two selected commits |  |
| `` d m `` | Review a two-parent merge |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` r `` | Rebase current branch onto this commit… | Rebase the checked-out branch onto the selected commit. Requires no tracked changes; never stashes or updates other branch refs. Independent of the marked base. |
| `` g c `` | Combine selected commits |  |
| `` s c `` | Checkout | Checkout the selected commit as a detached HEAD. |
| `` e b `` | Open commit in browser |  |
| `` g m n `` | Move commits to new branch | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | New worktree |  |
| `` e d d `` | Open external diff tool (git difftool) |  |
| `` t l s `` | Select commits of current branch |  |
| `` y i `` | Copy abbreviated commit hash |  |
| `` y s `` | Copy commit subject |  |
| `` y m `` | Copy commit message |  |
| `` y b `` | Copy commit message body |  |
| `` y u `` | Copy commit URL |  |
| `` y d `` | Copy commit diff |  |
| `` y a `` | Copy commit author |  |
| `` y t `` | Copy commit tags |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` 0 `` | Focus main view |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | Filter the current view by text |  |

## Remote branches

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | Copy branch name to clipboard |  |
| `` y h `` | Copy commit hash |  |
| `` y i `` | Copy abbreviated commit hash |  |
| `` y s `` | Copy commit subject |  |
| `` y m `` | Copy commit message |  |
| `` y b `` | Copy commit message body |  |
| `` y u `` | Copy commit URL |  |
| `` y d `` | Copy commit diff |  |
| `` y a `` | Copy commit author |  |
| `` y t `` | Copy commit tags |  |
| `` s d `` | Checkout detached HEAD |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` w b `` | Show branch / tag |  |
| `` w v `` | Show in Commits |  |
| `` s c `` | Checkout | Checkout a new local branch based on the selected remote branch, or the remote branch as a detached head. |
| `` n w `` | New worktree |  |
| `` m `` | Merge | View options for merging the selected item into the current branch (regular merge, squash merge) |
| `` r `` | Rebase current onto selected branch… | Rebase the checked-out branch onto the selected branch. |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` <delete> `` | Delete | Delete the remote branch from the remote. |
| `` b t `` | Set as upstream | Set the selected remote branch as the upstream of the checked-out branch. |
| `` t s o `` | Sort order |  |
| `` e d d `` | Open external diff tool (git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | Focus main view |  |
| `` <enter> `` | View commits |  |
| `` / `` | Filter the current view by text |  |

## Remotes

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | View branches |  |
| `` n r `` | New remote |  |
| `` <delete> `` | Remove | Remove the selected remote. Any local branches tracking a remote branch from the remote will be unaffected. |
| `` <f2> `` | Edit | Edit the selected remote's name or URL. |
| `` f `` | Fetch | Fetch updates from the remote repository. This retrieves new commits and branches without merging them into your local branches. |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` n f `` | Add fork remote | Quickly add a fork remote by replacing the owner in the origin URL and optionally check out a branch from new remote. |
| `` / `` | Filter the current view by text |  |

## Secondary

| Key | Action | Info |
|-----|--------|-------------|
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | Toggle hunk selection | Toggle line-by-line vs. hunk selection mode. |
| `` e e `` | Edit file | Open file in external editor. |
| `` g h t `` | Toggle lines in patch |  |
| `` <space> `` | Toggle lines in patch |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | Go to previous hunk |  |
| `` ], t n h `` | Go to next hunk |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | Exit back to side panel |  |
| `` g e n `` | Commit changes without pre-commit hook |  |
| `` e c `` | Commit changes using git editor |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | Search the current view by text |  |

## Stash

| Key | Action | Info |
|-----|--------|-------------|
| `` g s a `` | Apply | Apply the stash entry to your working directory. |
| `` g s p `` | Pop | Apply the stash entry to your working directory and remove the stash entry. |
| `` <delete> `` | Drop | Remove the stash entry from the stash list. |
| `` n w `` | New worktree |  |
| `` <f2> `` | Rename stash |  |
| `` 0 `` | Focus main view |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | Filter the current view by text |  |

## Status

| Key | Action | Info |
|-----|--------|-------------|
| `` s n `` | Open repository by path |  |
| `` n c `` | Clone repository |  |
| `` n r `` | Create repository |  |
| `` n d `` | Compare two directories |  |
| `` n f `` | Compare two files |  |
| `` n s `` | Compare typed text |  |
| `` e a `` | Edit config file | Open file in external editor. |
| `` t a u `` | Check for update |  |
| `` s r `` | Switch to a recent repo |  |
| `` t l n `` | Show/cycle all branch logs |  |
| `` t l p `` | Show/cycle all branch logs (reverse) |  |
| `` <enter>, 0 `` | Focus main view |  |

## Sub-commits

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | Hard reset |  |
| `` s m `` | Mixed reset |  |
| `` s s `` | Soft reset |  |
| `` d w `` | Compare with the working files |  |
| `` d p `` | Compare with the previous commit |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` e d w `` | Compare with the working files (external) |  |
| `` e d p `` | Compare with the previous commit (external) |  |
| `` e d c `` | Compare with another commit or branch… (external) |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d d `` | Compare the two selected commits |  |
| `` d m `` | Review a two-parent merge |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` r `` | Rebase current branch onto this commit… | Rebase the checked-out branch onto the selected commit. Requires no tracked changes; never stashes or updates other branch refs. Independent of the marked base. |
| `` g c `` | Combine selected commits |  |
| `` s c `` | Checkout | Checkout the selected commit as a detached HEAD. |
| `` e b `` | Open commit in browser |  |
| `` g m n `` | Move commits to new branch | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | New worktree |  |
| `` e d d `` | Open external diff tool (git difftool) |  |
| `` t l s `` | Select commits of current branch |  |
| `` y h `` | Copy commit hash |  |
| `` y s `` | Copy commit subject |  |
| `` y m `` | Copy commit message |  |
| `` y b `` | Copy commit message body |  |
| `` y u `` | Copy commit URL |  |
| `` y d `` | Copy commit diff |  |
| `` y a `` | Copy commit author |  |
| `` y t `` | Copy commit tags |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` 0 `` | Focus main view |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | Search the current view by text |  |

## Submodules

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | Copy submodule name to clipboard |  |
| `` <enter> `` | Enter | Enter submodule. After entering the submodule, you can press `<esc>` to escape back to the parent repo. |
| `` <delete> `` | Remove | Remove the selected submodule and its corresponding directory. |
| `` g u s `` | Update | Update selected submodule. |
| `` n s `` | New submodule |  |
| `` <f2> `` | Update submodule URL |  |
| `` g u i `` | Initialize | Initialize the selected submodule to prepare for fetching. You probably want to follow this up by invoking the 'update' action to fetch the submodule. |
| `` g u b `` | View bulk submodule options |  |
| `` t a g `` | Easter egg |  |
| `` / `` | Filter the current view by text |  |

## Tags

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | Copy tag to clipboard |  |
| `` y h `` | Copy commit hash |  |
| `` y i `` | Copy abbreviated commit hash |  |
| `` y s `` | Copy commit subject |  |
| `` y m `` | Copy commit message |  |
| `` y b `` | Copy commit message body |  |
| `` y u `` | Copy commit URL |  |
| `` y d `` | Copy commit diff |  |
| `` y a `` | Copy commit author |  |
| `` y t `` | Copy commit tags |  |
| `` s d `` | Checkout detached HEAD |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` w b `` | Show branch / tag |  |
| `` w v `` | Show in Commits |  |
| `` s c `` | Checkout | Checkout the selected tag as a detached HEAD. |
| `` n t `` | New tag | Create new tag from current commit. You'll be prompted to enter a tag name and optional description. |
| `` n w `` | New worktree |  |
| `` <delete> `` | Delete | View delete options for local/remote tag. |
| `` p `` | Push tag | Push the selected tag to a remote. You'll be prompted to select a remote. |
| `` e d d `` | Open external diff tool (git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected tags |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | Focus main view |  |
| `` <enter> `` | View commits |  |
| `` / `` | Filter the current view by text |  |

## Worktrees

| Key | Action | Info |
|-----|--------|-------------|
| `` n w `` | New worktree |  |
| `` s w `` | Switch | Switch to the selected worktree. |
| `` e w `` | Open in editor |  |
| `` <delete> `` | Remove | Remove the selected worktree. This will both delete the worktree's directory, as well as metadata about the worktree in the .git directory. |
| `` <f2> `` | Edit | Move, lock or unlock, or repair the selected worktree. |
| `` <enter> `` | View commits |  |
| `` / `` | Filter the current view by text |  |
