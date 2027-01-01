_This file is auto-generated. To update, make the changes in the pkg/i18n directory and then run `go generate ./...` from the project root._

# Lazygit 鍵盤快捷鍵

## 全域快捷鍵

| Key | Action | Info |
|-----|--------|-------------|
| `` <alt+up>, <pgup> (fn+up/shift+k) `` | 向上捲動主面板 |  |
| `` <alt+down>, <pgdown> (fn+down/shift+j) `` | 向下捲動主面板 |  |
| `` t l c `` | 開啟命令記錄選單 | 檢視命令日誌的選項，例如顯示/隱藏命令日誌以及聚焦命令日誌。 |
| `` u `` | Update branch | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` p `` | 推送 | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` g l `` | 拉取 | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` t d > `` | 提高重新命名相似度閾值 | 提高將刪除和新增對視為重新命名所需的相似度閾值。<br><br>預設值可在設定檔中透過鍵 'git.renameSimilarityThreshold' 更改。 |
| `` t d < `` | 降低重新命名相似度閾值 | 降低將刪除和新增對視為重新命名所需的相似度閾值。<br><br>預設值可在設定檔中透過鍵 'git.renameSimilarityThreshold' 更改。 |
| `` t d + `` | 增加差異檢視中顯示變更周圍上下文的大小 | 增加差異檢視中變更周圍顯示的上下文量。<br><br>預設值可在設定檔中透過鍵 'git.diffContextSize' 更改。 |
| `` t d - `` | 減小差異檢視中顯示變更周圍上下文的大小 | 減少差異檢視中變更周圍顯示的上下文量。<br><br>預設值可在設定檔中透過鍵 'git.diffContextSize' 更改。 |
| `` ~, t d a `` | Show the whole file | Show the whole file rather than the context around each change, in the built-in diff view. The choice stays for this session. |
| `` \, t d s `` | Cycle the diff layout | Cycle the built-in diff view between automatic, side by side and inline. Automatic is side by side when the pane is wide enough. The choice stays for this session. |
| `` t d l `` | Syntax language | Choose the language that this file is coloured as. The choice applies to every file with the same extension in this repository, or to every file with the same name if it has no extension. |
| `` t d m `` | Detect moved and copied lines |  |
| `` c p `` | 揀選 (Cherry-pick) |  |
| `` c n `` | Cherry-pick without committing |  |
| `` c c `` | Continue the operation in progress |  |
| `` g n `` | Name and email | Set the name and email that commits are made with, here or in all repositories. |
| `` f `` | 擷取 | 同步遠端異動 |
| `` : `` | 執行 Shell 命令 | 調出可輸入shell命令執行的提示符。 |
| `` g h o `` | 檢視自訂補丁選項 |  |
| `` g o `` | 查看合併/變基選項 | 檢視目前合併或變基的中止、繼續、跳過選項。 |
| `` <f5> `` | 重新整理 | 重新整理Git狀態（即在背景執行`git status`、`git branch`等命令以更新面板內容）。此操作不會執行`git fetch`。 |
| `` =, + `` | 下一個螢幕模式（常規/半螢幕/全螢幕） |  |
| `` - `` | 上一個螢幕模式 |  |
| `` t n j `` | Jump to file in diff | Pick one of the files of the diff shown in the main view, and scroll the main view to it. The focus stays in this panel. |
| `` <esc> `` | 取消 |  |
| `` ? `` | 開啟選單 |  |
| `` q `` | 結束 |  |
| `` t a s `` | 掛起應用程式 |  |
| `` t d w `` | 切換是否在差異檢視中顯示空格變更 | 切換是否在差異檢視中顯示空白字元更改。<br><br>預設值可在設定檔中透過鍵 'git.ignoreWhitespaceInDiffView' 更改。 |
| `` e a `` | 編輯設定檔案 | 使用外部編輯器開啟 |
| `` w p `` | Filter by path |  |
| `` w u `` | Filter by author |  |
| `` w m `` | Filter by message |  |
| `` w t `` | Filter by added or removed text |  |
| `` w c `` | Clear the log filter |  |
| `` <f10> `` | Context menu |  |

## 移動

| Key | Action | Info |
|-----|--------|-------------|
| `` 1 `` | Focus 狀態 panel |  |
| `` 2 `` | Focus 檔案 panel |  |
| `` 3 `` | Focus 分支 panel |  |
| `` 4 `` | Focus 提交 panel |  |
| `` 5 `` | Focus 收藏 (Stash) panel |  |
| `` <pgup> `` | 上一頁 |  |
| `` <pgdown> `` | 下一頁 |  |
| `` <home> `` | 捲動到頂部 |  |
| `` <end> `` | 捲動到底部 |  |
| `` t h r `` | 切換拖曳選擇 |  |
| `` <shift+down>, J `` | 向下擴充套件選擇範圍 |  |
| `` <shift+up>, K `` | 向上擴充套件選擇範圍 |  |
| `` / `` | 搜尋 |  |
| `` , `` | 上一頁 |  |
| `` . `` | 下一頁 |  |
| `` <, <home> `` | 捲動到頂部 |  |
| `` >, <end> `` | 捲動到底部 |  |
| `` <alt+left> `` | 向左捲動 |  |
| `` <alt+right> `` | 向右捲動 |  |
| `` <ctrl+pgdown>, t ] `` | 下一個索引標籤 |  |
| `` <ctrl+pgup>, t [ `` | 上一個索引標籤 |  |

## All files

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | 搜尋 |  |
| `` 0 `` | 聚焦主檢視 |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | 切換所選檔案的暫存狀態。 |
| `` x `` | Delete ignored files |  |
| `` i `` | 忽略或排除檔案 |  |
| `` v i `` | Why is this ignored? |  |
| `` w s `` | 篩選檔案 (預存/未預存) |  |
| `` <enter> `` | Focus file diff / Collapse directory |  |
| `` e e `` | 編輯 | 使用外部編輯器開啟 |
| `` e o `` | 開啟檔案 | 使用預設軟體開啟 |
| `` t t t `` | 顯示檔案樹狀視圖 | 在平面佈局和樹佈局之間切換檔案檢視。平面佈局在單個列表中顯示所有檔案路徑，樹佈局按目錄分組檔案。<br><br>可以在設定檔中使用 'gui.showFileTree' 鍵更改預設設定。 |
| `` t t c `` | 摺疊全部檔案 | 摺疊檔案樹中的全部目錄 |
| `` t t e `` | 展開全部檔案 | 展開檔案樹中的全部目錄 |
| `` v b `` | Blame the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` y n `` | Copy file name |  |
| `` y f `` | Copy absolute path |  |
| `` y p `` | 相對路徑 |  |
| `` y c `` | Copy file content |  |

## Blame

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Show the commit's changed files |  |
| `` <shift+enter> `` | Show commit message |  |
| `` v b `` | Blame the version before this line's commit |  |
| `` w v `` | Show in Commits |  |
| `` y h `` | 複製縮略提交雜湊值到剪貼簿 |  |
| `` y d `` | Copy the selected line |  |
| `` e e `` | Edit the working file at this line |  |
| `` <esc> `` | 返回檔案面板 |  |
| `` / `` | 搜尋 |  |

## Compared directories

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | 搜尋 |  |
| `` 0 `` | 聚焦主檢視 |  |
| `` w g `` | Filter files by glob |  |
| `` <enter> `` | Open folder or go to diff |  |
| `` x `` | Copy or delete files |  |
| `` t t t `` | 顯示檔案樹狀視圖 | 在平面佈局和樹佈局之間切換檔案檢視。平面佈局在單個列表中顯示所有檔案路徑，樹佈局按目錄分組檔案。<br><br>可以在設定檔中使用 'gui.showFileTree' 鍵更改預設設定。 |
| `` t t c `` | 摺疊全部檔案 | 摺疊檔案樹中的全部目錄 |
| `` t t e `` | 展開全部檔案 | 展開檔案樹中的全部目錄 |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |

## Editing the file in the diff

| Key | Action | Info |
|-----|--------|-------------|
| `` <esc> `` | Back to the diff |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch the side that is edited |  |

## 主面板（一般）

| Key | Action | Info |
|-----|--------|-------------|
| `` <mouse wheel down> (fn+up) `` | 向下捲動 |  |
| `` <mouse wheel up> (fn+down) `` | 向上捲動 |  |
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | 切換程式碼塊選擇 | 切換逐行選擇與程式碼塊選擇模式。 |
| `` e e `` | 編輯檔案 | 使用外部編輯器開啟 |
| `` g h t `` | 向 (或從) 補丁中添加/刪除行 |  |
| `` <space> `` | 向 (或從) 補丁中添加/刪除行 |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | 選擇上一段 |  |
| `` ], t n h `` | 選擇下一段 |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | 退出回到側邊面板 |  |
| `` g e n `` | 沒有預提交 hook 就提交更改 |  |
| `` e c `` | 使用 git 編輯器提交變更 |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | 搜尋 |  |

## 功能表

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | 搜尋 |  |
| `` <enter> `` | 執行 |  |
| `` <esc> `` | 關閉/取消 |  |

## 子提交

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | 強制重設 |  |
| `` s m `` | 混合重設 |  |
| `` s s `` | 軟重設（保留變動） |  |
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
| `` s c `` | 檢出 | 檢出所選擇的提交作為分離HEAD。 |
| `` e b `` | 在瀏覽器中開啟提交 |  |
| `` g m n `` | 移動提交至新分支 | 建立一個新分支，並將目前分支未推送的提交移動到該分支。如果您打算開始新工作但忘記先建立新分支，這會很有用。<br><br>請注意，此操作忽略選擇，新分支總是從主分支建立或堆疊在目前分支之上（您可以選擇哪種方式）。 |
| `` n w `` | 新建工作樹 |  |
| `` e d d `` | 開啟外部差異工具 (git difftool) |  |
| `` t l s `` | 選擇目前分支的提交 |  |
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
| `` 0 `` | 聚焦主檢視 |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 搜尋 |  |

## 子模組

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | 複製子模組名稱到剪貼簿 |  |
| `` <enter> `` | 進入 | 進入子模組 |
| `` <delete> `` | 刪除 | 刪除選定的子模組及其相應的目錄。 |
| `` g u s `` | 更新 | 更新子模組 |
| `` n s `` | 新增子模組 |  |
| `` <f2> `` | 更新子模組 URL |  |
| `` g u i `` | 初始化 | 初始化子模組 |
| `` g u b `` | 查看批量子模組選項 |  |
| `` t a g `` | 彩蛋 |  |
| `` / `` | 搜尋 |  |

## 工作目錄

| Key | Action | Info |
|-----|--------|-------------|
| `` n w `` | 新建工作樹 |  |
| `` s w `` | 切換 | 切換到選中的工作樹。 |
| `` e w `` | 在編輯器中開啟 |  |
| `` <delete> `` | 刪除 | 刪除選定的工作樹。這將刪除工作樹的目錄以及 .git 目錄中有關工作樹的後設資料。 |
| `` <f2> `` | 編輯 | Move, lock or unlock, or repair the selected worktree. |
| `` <enter> `` | 檢視提交 |  |
| `` / `` | 搜尋 |  |

## 提交

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` g b `` | 查看二分選項 |  |
| `` m `` | Merge selected branch into current… | 檢視將選中項合併到目前分支的選項(正常合併，壓縮合並) |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` <f2> `` | 改寫提交 | 改寫選中的提交訊息 |
| `` e r `` | 使用編輯器改寫提交 |  |
| `` <delete> `` | 刪除提交 | 刪除選中的提交。這將透過變基從分支中刪除該提交，如果該提交修改的內容依賴於後續的提交，則需要解決合併衝突。 |
| `` g e p `` | 編輯(開始互動變基) | 編輯提交 |
| `` g i `` | 開始互動變基 | 為分支上的提交啟動互動式變基。這將包括從 HEAD 提交到第一個合併提交或主分支提交的所有提交。<br>如果您想從所選提交啟動互動式變基，請按 `{{.editKey}}`。 |
| `` g r p `` | 挑選 | 挑選提交 (於變基過程中) |
| `` > `` | 向下移動提交 |  |
| `` < `` | 向上移動提交 |  |
| `` c p `` | 揀選 (Cherry-pick) |  |
| `` g r b `` | 為了變基已標注提交為基準提交 | 請為了下一次變基選擇一項基準提交；此將執行 `git rebase --onto`。 |
| `` a `` | 修改 | 使用已預存的更改修正提交 |
| `` g e a `` | 設定/重設提交作者 | 設定或重置提交的作者，或新增其他作者。 |
| `` g v c `` | 還原 | 為所選提交建立還原提交，這會反向應用所選提交的更改。 |
| `` g v n `` | Revert without committing |  |
| `` n t `` | 打標籤到提交 | 建立一個新標籤指向所選提交。您可以在彈窗中輸入標籤名稱和描述(可選)。 |
| `` t l o `` | 開啟記錄選單 | 檢視提交日誌的選項，例如更改排序順序、隱藏 git graph、顯示整個 git graph。 |
| `` e p v `` | 在瀏覽器中開啟拉取請求 |  |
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
| `` s h `` | 強制重設 |  |
| `` s m `` | 混合重設 |  |
| `` s s `` | 軟重設（保留變動） |  |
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
| `` s c `` | 檢出 | 檢出所選擇的提交作為分離HEAD。 |
| `` e b `` | 在瀏覽器中開啟提交 |  |
| `` g m n `` | 移動提交至新分支 | 建立一個新分支，並將目前分支未推送的提交移動到該分支。如果您打算開始新工作但忘記先建立新分支，這會很有用。<br><br>請注意，此操作忽略選擇，新分支總是從主分支建立或堆疊在目前分支之上（您可以選擇哪種方式）。 |
| `` n w `` | 新建工作樹 |  |
| `` e d d `` | 開啟外部差異工具 (git difftool) |  |
| `` t l s `` | 選擇目前分支的提交 |  |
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
| `` 0 `` | 聚焦主檢視 |  |
| `` <enter> `` | Changed files |  |
| `` v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 搜尋 |  |

## 提交摘要

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 確認 |  |
| `` <esc> `` | 關閉 |  |
| `` <up>, k `` | Recall older cancelled message |  |
| `` <down>, j `` | Recall newer cancelled message |  |

## 提交檔案

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | 複製檔案名稱到剪貼簿 |  |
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
| `` e o `` | 開啟檔案 | 使用預設軟體開啟 |
| `` e e `` | 編輯 | 使用外部編輯器開啟 |
| `` e d d `` | 開啟外部差異工具 (git difftool) |  |
| `` <space>, g h t `` | 切換檔案是否包含在補丁中 | 切換檔案是否包含在自定義補丁中。請參閱 https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches。 |
| `` g h a `` | 切換所有檔案是否包含在補丁中 | 新增或刪除所有提交中的檔案到自定義的補丁中。請參閱 https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches。 |
| `` <enter> `` | Focus file diff / Toggle directory | If a file is selected, focus its diff so you can act on individual lines. If it is a directory, collapse or expand it. |
| `` t t t `` | 顯示檔案樹狀視圖 | 在平面佈局和樹佈局之間切換檔案檢視。平面佈局在單個列表中顯示所有檔案路徑，樹佈局按目錄分組檔案。<br><br>可以在設定檔中使用 'gui.showFileTree' 鍵更改預設設定。 |
| `` t t c `` | 摺疊全部檔案 | 摺疊檔案樹中的全部目錄 |
| `` t t e `` | 展開全部檔案 | 展開檔案樹中的全部目錄 |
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
| `` 0 `` | 聚焦主檢視 |  |
| `` / `` | 搜尋 |  |

## 收藏 (Stash)

| Key | Action | Info |
|-----|--------|-------------|
| `` g s a `` | 套用 | 將貯藏項應用到您的工作目錄。 |
| `` g s p `` | 還原 | 將儲存項應用到工作目錄並刪除儲存項。 |
| `` <delete> `` | 捨棄 | 從貯藏列表中刪除該貯藏項。 |
| `` n w `` | 新建工作樹 |  |
| `` <f2> `` | 重新命名收藏 |  |
| `` 0 `` | 聚焦主檢視 |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 搜尋 |  |

## 日誌

| Key | Action | Info |
|-----|--------|-------------|
| `` y h `` | Copy commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | 強制重設 |  |
| `` s m `` | 混合重設 |  |
| `` s s `` | 軟重設（保留變動） |  |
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
| `` s c `` | 檢出 | 檢出所選擇的提交作為分離HEAD。 |
| `` e b `` | 在瀏覽器中開啟提交 |  |
| `` g m n `` | 移動提交至新分支 | 建立一個新分支，並將目前分支未推送的提交移動到該分支。如果您打算開始新工作但忘記先建立新分支，這會很有用。<br><br>請注意，此操作忽略選擇，新分支總是從主分支建立或堆疊在目前分支之上（您可以選擇哪種方式）。 |
| `` n w `` | 新建工作樹 |  |
| `` e d d `` | 開啟外部差異工具 (git difftool) |  |
| `` t l s `` | 選擇目前分支的提交 |  |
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
| `` 0 `` | 聚焦主檢視 |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 搜尋 |  |

## 本地分支

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | 複製分支名稱到剪貼簿 |  |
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
| `` g y `` | 顯示 git-flow 選項 |  |
| `` s h `` | 強制重設 |  |
| `` s m `` | 混合重設 |  |
| `` s s `` | 軟重設（保留變動） |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` w b `` | Show branch / tag |  |
| `` w v `` | Show in Commits |  |
| `` s c `` | 檢出 | 檢出選定的項目。 |
| `` g m n `` | 移動提交至新分支 | 建立一個新分支，並將目前分支未推送的提交移動到該分支。如果您打算開始新工作但忘記先建立新分支，這會很有用。<br><br>請注意，此操作忽略選擇，新分支總是從主分支建立或堆疊在目前分支之上（您可以選擇哪種方式）。 |
| `` n w `` | 新建工作樹 |  |
| `` e p c `` | 建立拉取請求 |  |
| `` e p o `` | 建立拉取請求選項 |  |
| `` e p v `` | 在瀏覽器中開啟拉取請求 |  |
| `` y r `` | 複製拉取請求的 URL 到剪貼板 |  |
| `` <delete> `` | 刪除 | 檢視本地/遠端分支的刪除選項。 |
| `` r `` | Rebase current onto selected branch… | 將檢出的分支變基到所選的分支上。 |
| `` m `` | Merge selected branch into current… | 檢視將選中項合併到目前分支的選項(正常合併，壓縮合並) |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` n t `` | 建立標籤 |  |
| `` t s o `` | 排序規則 |  |
| `` <f2> `` | 重新命名分支 |  |
| `` b t `` | 檢視遠端設定 | 檢視有關遠端分支的設定（例如重設至遠端） |
| `` e d d `` | 開啟外部差異工具 (git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | 聚焦主檢視 |  |
| `` <enter> `` | 檢視提交 |  |
| `` / `` | 搜尋 |  |

## 標籤

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | 複製標籤到剪貼簿 |  |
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
| `` s c `` | 檢出 | 檢出選擇的標籤作為分離的HEAD。 |
| `` n t `` | 建立標籤 | 基於目前提交建立一個新標籤。您將在彈窗中輸入標籤名稱和描述(可選)。 |
| `` n w `` | 新建工作樹 |  |
| `` <delete> `` | 刪除 | 檢視本機／遠端標籤的刪除選項。 |
| `` p `` | 推送標籤 | 推送選擇的標籤到遠端。您將在彈窗中選擇一個遠端。 |
| `` e d d `` | 開啟外部差異工具 (git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected tags |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | 聚焦主檢視 |  |
| `` <enter> `` | 檢視提交 |  |
| `` / `` | 搜尋 |  |

## 檔案

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | 複製檔案名稱到剪貼簿 |  |
| `` v f `` | All files |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | 切換所選檔案的暫存狀態。 |
| `` w s `` | 篩選檔案 (預存/未預存) |  |
| `` c `` | 提交變更 | 提交暫存區變更 |
| `` g e n `` | 沒有預提交 hook 就提交更改 |  |
| `` a `` | 修改上次提交 |  |
| `` e c `` | 使用 git 編輯器提交變更 |  |
| `` e e `` | 編輯 | 使用外部編輯器開啟 |
| `` e o `` | 開啟檔案 | 使用預設軟體開啟 |
| `` i `` | 忽略或排除檔案 |  |
| `` <f5> `` | 重新整理 | 重新整理Git狀態（即在背景執行`git status`、`git branch`等命令以更新面板內容）。此操作不會執行`git fetch`。 |
| `` g s s `` | 收藏 | 貯藏所有變更.若要使用其他貯藏變體,請使用檢視貯藏選項快捷鍵。 |
| `` g s o `` | 檢視收藏選項 | 檢視貯藏選項（例如：貯藏所有、貯藏已暫存變更、貯藏未暫存變更）。 |
| `` x `` | 捨棄 | 檢視選中變動進行捨棄復原 |
| `` g z u `` | 檢視遠端重設選項 |  |
| `` g z w `` | 重設 | 檢視工作樹的重置選項（例如：清除工作樹）。 |
| `` t t t `` | 顯示檔案樹狀視圖 | 在平面佈局和樹佈局之間切換檔案檢視。平面佈局在單個列表中顯示所有檔案路徑，樹佈局按目錄分組檔案。<br><br>可以在設定檔中使用 'gui.showFileTree' 鍵更改預設設定。 |
| `` e d d `` | 開啟外部差異工具 (git difftool) |  |
| `` t t c `` | 摺疊全部檔案 | 摺疊檔案樹中的全部目錄 |
| `` t t e `` | 展開全部檔案 | 展開檔案樹中的全部目錄 |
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
| `` g u s `` | Update submodule | 更新子模組 |
| `` t n d `` | Next comparison of the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` <enter> `` | Inspect file | Focus the selected file's diff. A conflicted file opens its resolution, and a submodule entry enters the submodule. |
| `` 0 `` | 聚焦主檢視 |  |
| `` / `` | 搜尋 |  |

## 次要

| Key | Action | Info |
|-----|--------|-------------|
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | 切換程式碼塊選擇 | 切換逐行選擇與程式碼塊選擇模式。 |
| `` e e `` | 編輯檔案 | 使用外部編輯器開啟 |
| `` g h t `` | 向 (或從) 補丁中添加/刪除行 |  |
| `` <space> `` | 向 (或從) 補丁中添加/刪除行 |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | 選擇上一段 |  |
| `` ], t n h `` | 選擇下一段 |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | 退出回到側邊面板 |  |
| `` g e n `` | 沒有預提交 hook 就提交更改 |  |
| `` e c `` | 使用 git 編輯器提交變更 |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | 搜尋 |  |

## 狀態

| Key | Action | Info |
|-----|--------|-------------|
| `` s n `` | Open repository by path |  |
| `` n c `` | Clone repository |  |
| `` n r `` | Create repository |  |
| `` n d `` | Compare two directories |  |
| `` n f `` | Compare two files |  |
| `` n s `` | Compare typed text |  |
| `` e a `` | 編輯設定檔案 | 使用外部編輯器開啟 |
| `` t a u `` | 檢查更新 |  |
| `` s r `` | 切換到最近使用的版本庫 |  |
| `` t l n `` | 顯示/迴圈所有分支日誌 |  |
| `` t l p `` | 顯示/迴圈所有分支日誌（反向） |  |
| `` <enter>, 0 `` | 聚焦主檢視 |  |

## 確認面板

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 確認 |  |
| `` <esc> `` | 關閉/取消 |  |
| `` <ctrl+o> `` | 複製到剪貼簿 |  |

## 輸入提示

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 確認 |  |
| `` <esc> `` | 關閉/取消 |  |

## 遠端

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 檢視分支 |  |
| `` n r `` | 新增遠端 |  |
| `` <delete> `` | 刪除 | 刪除選中的遠端。從遠端跟蹤遠端分支的任何本地分支都不會受到影響。 |
| `` <f2> `` | 編輯 | 編輯遠端 |
| `` f `` | 擷取 | 擷取遠端 |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` n f `` | 新增復刻遠端倉庫 | 透過替換 origin URL 中的所有者來快速新增復刻遠端倉庫，並可選擇從新遠端倉庫檢出分支。 |
| `` / `` | 搜尋 |  |

## 遠端分支

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | 複製分支名稱到剪貼簿 |  |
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
| `` s c `` | 檢出 | 基於目前選中的遠端分支檢出一個新的本地分支，或者將遠端分支作分離的HEAD。 |
| `` n w `` | 新建工作樹 |  |
| `` m `` | 合併到當前檢出的分支 | 檢視將選中項合併到目前分支的選項(正常合併，壓縮合並) |
| `` r `` | Rebase current onto selected branch… | 將檢出的分支變基到所選的分支上。 |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` <delete> `` | 刪除 | 從遠端刪除遠端分支。 |
| `` b t `` | 設置為遠端 | 將此分支設為當前分支之遠端 |
| `` t s o `` | 排序規則 |  |
| `` e d d `` | 開啟外部差異工具 (git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | 聚焦主檢視 |  |
| `` <enter> `` | 檢視提交 |  |
| `` / `` | 搜尋 |  |
