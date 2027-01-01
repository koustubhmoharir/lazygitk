_This file is auto-generated. To update, make the changes in the pkg/i18n directory and then run `go generate ./...` from the project root._

# Lazygit 按键绑定

## 全局键绑定

| Key | Action | Info |
|-----|--------|-------------|
| `` <alt+up>, <pgup> (fn+up/shift+k) `` | 向上滚动主面板 |  |
| `` <alt+down>, <pgdown> (fn+down/shift+j) `` | 向下滚动主面板 |  |
| `` t l c `` | 打开命令日志菜单 | 查看命令日志的选项，例如显示/隐藏命令日志以及聚焦命令日志 |
| `` u `` | Update branch | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` p `` | 推送 | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` g l `` | 拉取 | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` t d > `` | 提高重命名相似度阈值 | 提高将删除和添加对视为重命名所需的相似度阈值。<br><br>默认值可在配置文件中通过键 'git.renameSimilarityThreshold' 更改。 |
| `` t d < `` | 降低重命名相似度阈值 | 降低将删除和添加对视为重命名所需的相似度阈值。<br><br>默认值可在配置文件中通过键 'git.renameSimilarityThreshold' 更改。 |
| `` t d + `` | 扩大差异视图中显示的上下文范围 | 增加差异视图中变更周围显示的上下文量。<br><br>默认值可在配置文件中通过键 'git.diffContextSize' 更改。 |
| `` t d - `` | 缩小差异视图中显示的上下文范围 | 减少差异视图中变更周围显示的上下文量。<br><br>默认值可在配置文件中通过键 'git.diffContextSize' 更改。 |
| `` ~, t d a `` | Show the whole file | Show the whole file rather than the context around each change, in the built-in diff view. The choice stays for this session. |
| `` \, t d s `` | Cycle the diff layout | Cycle the built-in diff view between automatic, side by side and inline. Automatic is side by side when the pane is wide enough. The choice stays for this session. |
| `` t d l `` | Syntax language | Choose the language that this file is coloured as. The choice applies to every file with the same extension in this repository, or to every file with the same name if it has no extension. |
| `` t d m `` | Detect moved and copied lines |  |
| `` c p `` | 拣选(Cherry-Pick) |  |
| `` c n `` | Cherry-pick without committing |  |
| `` c c `` | Continue the operation in progress |  |
| `` g n `` | Name and email | Set the name and email that commits are made with, here or in all repositories. |
| `` f `` | 抓取 | 从远程获取变更 |
| `` : `` | 执行 Shell 命令 | 调出可输入shell命令执行的提示符。 |
| `` g h o `` | 查看自定义补丁选项 |  |
| `` g o `` | 查看合并/变基选项 | 查看当前合并或变基的中止、继续、跳过选项 |
| `` <f5> `` | 刷新 | 刷新Git状态（即在后台运行`git status`、`git branch`等命令以更新面板内容）。此操作不会执行`git fetch`。 |
| `` =, + `` | 下一屏模式(正常/半屏/全屏) |  |
| `` - `` | 上一屏模式 |  |
| `` t n j `` | Jump to file in diff | Pick one of the files of the diff shown in the main view, and scroll the main view to it. The focus stays in this panel. |
| `` <esc> `` | 取消 |  |
| `` ? `` | 打开菜单 |  |
| `` q `` | 退出 |  |
| `` t a s `` | 挂起应用程序 |  |
| `` t d w `` | 切换是否在差异视图中显示空白字符差异 | 切换是否在差异视图中显示空白字符更改。<br><br>默认值可在配置文件中通过键 'git.ignoreWhitespaceInDiffView' 更改。 |
| `` e a `` | 编辑配置文件 | 使用外部编辑器打开文件 |
| `` w p `` | Filter by path |  |
| `` w u `` | Filter by author |  |
| `` w m `` | Filter by message |  |
| `` w t `` | Filter by added or removed text |  |
| `` w c `` | Clear the log filter |  |
| `` <f10> `` | Context menu |  |

## 列表面板导航

| Key | Action | Info |
|-----|--------|-------------|
| `` 1 `` | Focus 状态 panel |  |
| `` 2 `` | Focus 文件 panel |  |
| `` 3 `` | Focus 分支 panel |  |
| `` 4 `` | Focus 提交 panel |  |
| `` 5 `` | Focus 贮藏 panel |  |
| `` <pgup> `` | 上一页 |  |
| `` <pgdown> `` | 下一页 |  |
| `` <home> `` | 滚动到顶部 |  |
| `` <end> `` | 滚动到底部 |  |
| `` t h r `` | 切换拖动选择 |  |
| `` <shift+down>, J `` | 向下扩展选择范围 |  |
| `` <shift+up>, K `` | 向上扩展选择范围 |  |
| `` / `` | 开始搜索 |  |
| `` , `` | 上一页 |  |
| `` . `` | 下一页 |  |
| `` <, <home> `` | 滚动到顶部 |  |
| `` >, <end> `` | 滚动到底部 |  |
| `` <alt+left> `` | 向左滚动 |  |
| `` <alt+right> `` | 向右滚动 |  |
| `` <ctrl+pgdown>, t ] `` | 下一个标签 |  |
| `` <ctrl+pgup>, t [ `` | 上一个标签 |  |

## All files

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | 通过文本过滤当前视图 |  |
| `` 0 `` | 聚焦主视图 |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | 为选定的文件切换暂存状态 |
| `` x `` | Delete ignored files |  |
| `` i `` | 忽略文件 |  |
| `` v i `` | Why is this ignored? |  |
| `` w s `` | 通过状态过滤文件 |  |
| `` <enter> `` | Focus file diff / Collapse directory |  |
| `` e e `` | 编辑(Edit) | 使用外部编辑器打开文件 |
| `` e o `` | 打开文件 | 使用默认程序打开该文件 |
| `` t t t `` | 切换文件树视图 | 在平面布局和树布局之间切换文件视图。平面布局在单个列表中显示所有文件路径，树布局按目录分组文件。<br><br>可以在配置文件中使用 'gui.showFileTree' 键更改默认设置。 |
| `` t t c `` | 折叠全部文件 | 折叠文件树中的全部目录 |
| `` t t e `` | 展开全部文件 | 展开文件树中的全部目录 |
| `` v b `` | Blame the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` y n `` | Copy file name |  |
| `` y f `` | Copy absolute path |  |
| `` y p `` | 相对路径 |  |
| `` y c `` | Copy file content |  |

## Blame

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Show the commit's changed files |  |
| `` <shift+enter> `` | Show commit message |  |
| `` v b `` | Blame the version before this line's commit |  |
| `` w v `` | Show in Commits |  |
| `` y h `` | 复制缩略提交哈希值到剪贴板 |  |
| `` y d `` | Copy the selected line |  |
| `` e e `` | Edit the working file at this line |  |
| `` <esc> `` | 返回文件面板 |  |
| `` / `` | 开始搜索 |  |

## Compared directories

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | 通过文本过滤当前视图 |  |
| `` 0 `` | 聚焦主视图 |  |
| `` w g `` | Filter files by glob |  |
| `` <enter> `` | Open folder or go to diff |  |
| `` x `` | Copy or delete files |  |
| `` t t t `` | 切换文件树视图 | 在平面布局和树布局之间切换文件视图。平面布局在单个列表中显示所有文件路径，树布局按目录分组文件。<br><br>可以在配置文件中使用 'gui.showFileTree' 键更改默认设置。 |
| `` t t c `` | 折叠全部文件 | 折叠文件树中的全部目录 |
| `` t t e `` | 展开全部文件 | 展开文件树中的全部目录 |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |

## Editing the file in the diff

| Key | Action | Info |
|-----|--------|-------------|
| `` <esc> `` | Back to the diff |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch the side that is edited |  |

## 子提交

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | 硬重置 |  |
| `` s m `` | 混合重置 |  |
| `` s s `` | 软重置 |  |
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
| `` s c `` | 检出 | 检出所选择的提交作为分离HEAD。 |
| `` e b `` | 在浏览器中打开提交 |  |
| `` g m n `` | 移动提交至新分支 | 创建一个新分支，并将当前分支未推送的提交移动到该分支。如果您打算开始新工作但忘记先创建新分支，这会很有用。<br><br>请注意，此操作忽略选择，新分支总是从主分支创建或堆叠在当前分支之上（您可以选择哪种方式）。 |
| `` n w `` | 新建工作树 |  |
| `` e d d `` | 使用外部差异比较工具(git difftool) |  |
| `` t l s `` | 选择当前分支的提交 |  |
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
| `` 0 `` | 聚焦主视图 |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 开始搜索 |  |

## 子模块

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | 复制子模块名称到剪贴板 |  |
| `` <enter> `` | 进入 | 输入子模块 |
| `` <delete> `` | 删除 | 删除选定的子模块及其相应的目录 |
| `` g u s `` | 更新 | 更新子模块 |
| `` n s `` | 添加新的子模块 |  |
| `` <f2> `` | 更新子模块 URL |  |
| `` g u i `` | 初始化 | 初始化子模块 |
| `` g u b `` | 查看批量子模块选项 |  |
| `` t a g `` | 彩蛋 |  |
| `` / `` | 通过文本过滤当前视图 |  |

## 工作区

| Key | Action | Info |
|-----|--------|-------------|
| `` n w `` | 新建工作树 |  |
| `` s w `` | 切换 | 切换到选中的工作树 |
| `` e w `` | 在编辑器中编写 |  |
| `` <delete> `` | 删除 | 删除选定的工作树。这将删除工作树的目录以及 .git 目录中有关工作树的元数据。 |
| `` <f2> `` | 编辑(Edit) | Move, lock or unlock, or repair the selected worktree. |
| `` <enter> `` | 查看提交 |  |
| `` / `` | 通过文本过滤当前视图 |  |

## 引用日志

| Key | Action | Info |
|-----|--------|-------------|
| `` y h `` | Copy commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | 硬重置 |  |
| `` s m `` | 混合重置 |  |
| `` s s `` | 软重置 |  |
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
| `` s c `` | 检出 | 检出所选择的提交作为分离HEAD。 |
| `` e b `` | 在浏览器中打开提交 |  |
| `` g m n `` | 移动提交至新分支 | 创建一个新分支，并将当前分支未推送的提交移动到该分支。如果您打算开始新工作但忘记先创建新分支，这会很有用。<br><br>请注意，此操作忽略选择，新分支总是从主分支创建或堆叠在当前分支之上（您可以选择哪种方式）。 |
| `` n w `` | 新建工作树 |  |
| `` e d d `` | 使用外部差异比较工具(git difftool) |  |
| `` t l s `` | 选择当前分支的提交 |  |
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
| `` 0 `` | 聚焦主视图 |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 通过文本过滤当前视图 |  |

## 提交

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` g b `` | 查看二分查找选项 |  |
| `` m `` | Merge selected branch into current… | 查看将选中项合并到当前分支的选项(正常合并，压缩合并) |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` <f2> `` | 改写提交 | 重写所选提交的消息。 |
| `` e r `` | 使用编辑器重命名提交 |  |
| `` <delete> `` | 删除提交 | 删除选中的提交。这将通过变基从分支中删除该提交，如果该提交修改的内容依赖于后续的提交，则需要解决合并冲突。 |
| `` g e p `` | 编辑(开始交互式变基) | 编辑提交 |
| `` g i `` | 开始交互式变基 | 为分支上的提交启动交互式变基。这将包括从 HEAD 提交到第一个合并提交或主分支提交的所有提交。<br>如果您想从所选提交启动交互式变基，请按 `{{.editKey}}`。 |
| `` g r p `` | 拣选(Pick) | 标记选中的提交为 picked（变基过程中）。这意味该提交将在后续的变基中保留。 |
| `` > `` | 下移提交 |  |
| `` < `` | 上移提交 |  |
| `` c p `` | 拣选(Cherry-Pick) |  |
| `` g r b `` | 标记一个主提交用于变基 | 选择下一次变基的主提交。当您变基到一个分支时，只有高于主提交的提交才会被引入。这使用“git rebase --onto”命令。 |
| `` a `` | 修补(Amend) | 用已暂存的变更来修补提交 |
| `` g e a `` | 修补提交属性 | 设置或重置提交的作者，或添加其他作者。 |
| `` g v c `` | 撤销(Revert) | 为所选提交创建还原提交，这会反向应用所选提交的更改。 |
| `` g v n `` | Revert without committing |  |
| `` n t `` | 标签提交 | 创建一个新标签指向所选提交。您可以在弹窗中输入标签名称和描述(可选)。 |
| `` t l o `` | 打开日志菜单 | 查看提交日志的选项，例如更改排序顺序、隐藏 git graph、显示整个 git graph。 |
| `` e p v `` | 在浏览器中打开拉取请求 |  |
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
| `` s h `` | 硬重置 |  |
| `` s m `` | 混合重置 |  |
| `` s s `` | 软重置 |  |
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
| `` s c `` | 检出 | 检出所选择的提交作为分离HEAD。 |
| `` e b `` | 在浏览器中打开提交 |  |
| `` g m n `` | 移动提交至新分支 | 创建一个新分支，并将当前分支未推送的提交移动到该分支。如果您打算开始新工作但忘记先创建新分支，这会很有用。<br><br>请注意，此操作忽略选择，新分支总是从主分支创建或堆叠在当前分支之上（您可以选择哪种方式）。 |
| `` n w `` | 新建工作树 |  |
| `` e d d `` | 使用外部差异比较工具(git difftool) |  |
| `` t l s `` | 选择当前分支的提交 |  |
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
| `` 0 `` | 聚焦主视图 |  |
| `` <enter> `` | Changed files |  |
| `` v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 开始搜索 |  |

## 提交信息

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 确认 |  |
| `` <esc> `` | 关闭 |  |
| `` <up>, k `` | Recall older cancelled message |  |
| `` <down>, j `` | Recall newer cancelled message |  |

## 提交文件

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | 复制路径到剪贴板 |  |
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
| `` e o `` | 打开文件 | 使用默认程序打开该文件 |
| `` e e `` | 编辑(Edit) | 使用外部编辑器打开文件 |
| `` e d d `` | 使用外部差异比较工具(git difftool) |  |
| `` <space>, g h t `` | 补丁中包含的切换文件 | 切换文件是否包含在自定义补丁中。请参阅 https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches。 |
| `` g h a `` | 操作所有文件 | 添加或删除所有提交中的文件到自定义的补丁中。请参阅 https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches。 |
| `` <enter> `` | Focus file diff / Toggle directory | If a file is selected, focus its diff so you can act on individual lines. If it is a directory, collapse or expand it. |
| `` t t t `` | 切换文件树视图 | 在平面布局和树布局之间切换文件视图。平面布局在单个列表中显示所有文件路径，树布局按目录分组文件。<br><br>可以在配置文件中使用 'gui.showFileTree' 键更改默认设置。 |
| `` t t c `` | 折叠全部文件 | 折叠文件树中的全部目录 |
| `` t t e `` | 展开全部文件 | 展开文件树中的全部目录 |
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
| `` 0 `` | 聚焦主视图 |  |
| `` / `` | 通过文本过滤当前视图 |  |

## 文件

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | 复制路径到剪贴板 |  |
| `` v f `` | All files |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | 为选定的文件切换暂存状态 |
| `` w s `` | 通过状态过滤文件 |  |
| `` c `` | 提交变更 | 提交暂存文件 |
| `` g e n `` | 提交变更而无需预先提交钩子 |  |
| `` a `` | 修补最后一次提交 |  |
| `` e c `` | 使用 Git 编辑器提交变更 |  |
| `` e e `` | 编辑(Edit) | 使用外部编辑器打开文件 |
| `` e o `` | 打开文件 | 使用默认程序打开该文件 |
| `` i `` | 忽略文件 |  |
| `` <f5> `` | 刷新 | 刷新Git状态（即在后台运行`git status`、`git branch`等命令以更新面板内容）。此操作不会执行`git fetch`。 |
| `` g s s `` | 贮藏 | 贮藏所有变更.若要使用其他贮藏变体,请使用查看贮藏选项快捷键 |
| `` g s o `` | 查看贮藏选项 | 查看贮藏选项（例如：贮藏所有、贮藏已暂存变更、贮藏未暂存变更） |
| `` x `` | 查看'放弃变更'选项 | 查看选中文件的放弃变更选项 |
| `` g z u `` | 查看上游重置选项 |  |
| `` g z w `` | 重置 | 查看工作树的重置选项（例如：清除工作树）。 |
| `` t t t `` | 切换文件树视图 | 在平面布局和树布局之间切换文件视图。平面布局在单个列表中显示所有文件路径，树布局按目录分组文件。<br><br>可以在配置文件中使用 'gui.showFileTree' 键更改默认设置。 |
| `` e d d `` | 使用外部差异比较工具(git difftool) |  |
| `` t t c `` | 折叠全部文件 | 折叠文件树中的全部目录 |
| `` t t e `` | 展开全部文件 | 展开文件树中的全部目录 |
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
| `` g u s `` | Update submodule | 更新子模块 |
| `` t n d `` | Next comparison of the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` <enter> `` | Inspect file | Focus the selected file's diff. A conflicted file opens its resolution, and a submodule entry enters the submodule. |
| `` 0 `` | 聚焦主视图 |  |
| `` / `` | 通过文本过滤当前视图 |  |

## 本地分支

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | 复制分支名称到剪贴板 |  |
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
| `` g y `` | 显示 git-flow 选项 |  |
| `` s h `` | 硬重置 |  |
| `` s m `` | 混合重置 |  |
| `` s s `` | 软重置 |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` w b `` | Show branch / tag |  |
| `` w v `` | Show in Commits |  |
| `` s c `` | 检出 | 检出选中的项目 |
| `` g m n `` | 移动提交至新分支 | 创建一个新分支，并将当前分支未推送的提交移动到该分支。如果您打算开始新工作但忘记先创建新分支，这会很有用。<br><br>请注意，此操作忽略选择，新分支总是从主分支创建或堆叠在当前分支之上（您可以选择哪种方式）。 |
| `` n w `` | 新建工作树 |  |
| `` e p c `` | 创建拉取请求 |  |
| `` e p o `` | 创建拉取请求选项 |  |
| `` e p v `` | 在浏览器中打开拉取请求 |  |
| `` y r `` | 复制拉取请求 URL 到剪贴板 |  |
| `` <delete> `` | 删除 | 查看本地/远程分支的删除选项 |
| `` r `` | Rebase current onto selected branch… | 将检出的分支变基到所选的分支上。 |
| `` m `` | Merge selected branch into current… | 查看将选中项合并到当前分支的选项(正常合并，压缩合并) |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` n t `` | 创建标签 |  |
| `` t s o `` | 排序 |  |
| `` <f2> `` | 重命名分支 |  |
| `` b t `` | 查看上游选项 | 查看与分支上游相关的选项，例如设置/取消设置上游和重置为上游。 |
| `` e d d `` | 使用外部差异比较工具(git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | 聚焦主视图 |  |
| `` <enter> `` | 查看提交 |  |
| `` / `` | 通过文本过滤当前视图 |  |

## 标签

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | 复制标签到剪贴板 |  |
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
| `` s c `` | 检出 | 检出选择的标签作为分离的HEAD |
| `` n t `` | 创建标签 | 基于当前提交创建一个新标签。您将在弹窗中输入标签名称和描述(可选)。 |
| `` n w `` | 新建工作树 |  |
| `` <delete> `` | 删除 | 查看本地/远程标签的删除选项 |
| `` p `` | 推送标签 | 推送选择的标签到远端。您将在弹窗中选择一个远端。 |
| `` e d d `` | 使用外部差异比较工具(git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected tags |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | 聚焦主视图 |  |
| `` <enter> `` | 查看提交 |  |
| `` / `` | 通过文本过滤当前视图 |  |

## 次要

| Key | Action | Info |
|-----|--------|-------------|
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | 切换代码块选择 | 切换逐行选择与代码块选择模式。 |
| `` e e `` | 编辑文件 | 使用外部编辑器打开文件 |
| `` g h t `` | 添加/移除 行到补丁 |  |
| `` <space> `` | 添加/移除 行到补丁 |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | 选择上一个区块 |  |
| `` ], t n h `` | 选择下一个区块 |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | 退出回到侧边面板 |  |
| `` g e n `` | 提交变更而无需预先提交钩子 |  |
| `` e c `` | 使用 Git 编辑器提交变更 |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | 开始搜索 |  |

## 正常

| Key | Action | Info |
|-----|--------|-------------|
| `` <mouse wheel down> (fn+up) `` | 向下滚动 |  |
| `` <mouse wheel up> (fn+down) `` | 向上滚动 |  |
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | 切换代码块选择 | 切换逐行选择与代码块选择模式。 |
| `` e e `` | 编辑文件 | 使用外部编辑器打开文件 |
| `` g h t `` | 添加/移除 行到补丁 |  |
| `` <space> `` | 添加/移除 行到补丁 |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | 选择上一个区块 |  |
| `` ], t n h `` | 选择下一个区块 |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | 退出回到侧边面板 |  |
| `` g e n `` | 提交变更而无需预先提交钩子 |  |
| `` e c `` | 使用 Git 编辑器提交变更 |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | 开始搜索 |  |

## 状态

| Key | Action | Info |
|-----|--------|-------------|
| `` s n `` | Open repository by path |  |
| `` n c `` | Clone repository |  |
| `` n r `` | Create repository |  |
| `` n d `` | Compare two directories |  |
| `` n f `` | Compare two files |  |
| `` n s `` | Compare typed text |  |
| `` e a `` | 编辑配置文件 | 使用外部编辑器打开文件 |
| `` t a u `` | 检查更新 |  |
| `` s r `` | 切换到最近的仓库 |  |
| `` t l n `` | 显示/循环所有分支日志 |  |
| `` t l p `` | 显示/循环所有分支日志（反向） |  |
| `` <enter>, 0 `` | 聚焦主视图 |  |

## 确认面板

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 确认 |  |
| `` <esc> `` | 关闭 |  |
| `` <ctrl+o> `` | 复制到剪贴板 |  |

## 菜单

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | 通过文本过滤当前视图 |  |
| `` <enter> `` | 执行 |  |
| `` <esc> `` | 关闭 |  |

## 贮藏

| Key | Action | Info |
|-----|--------|-------------|
| `` g s a `` | 应用 | 将贮藏项应用到您的工作目录。 |
| `` g s p `` | 应用并删除 | 将存储项应用到工作目录并删除存储项。 |
| `` <delete> `` | 删除 | 从贮藏列表中删除该贮藏项 |
| `` n w `` | 新建工作树 |  |
| `` <f2> `` | 重命名贮藏 |  |
| `` 0 `` | 聚焦主视图 |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 通过文本过滤当前视图 |  |

## 输入提示

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 确认 |  |
| `` <esc> `` | 关闭 |  |

## 远程

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 查看分支 |  |
| `` n r `` | 添加新的远程仓库 |  |
| `` <delete> `` | 删除 | 删除选中的远程。从远程跟踪远程分支的任何本地分支都不会受到影响。 |
| `` <f2> `` | 编辑(Edit) | 编辑远程仓库 |
| `` f `` | 抓取 | 抓取远程仓库 |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` n f `` | 添加复刻远程仓库 | 通过替换 origin URL 中的所有者来快速添加复刻远程仓库，并可选择从新远程仓库检出分支。 |
| `` / `` | 通过文本过滤当前视图 |  |

## 远程分支

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | 复制分支名称到剪贴板 |  |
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
| `` s c `` | 检出 | 基于当前选中的远程分支检出一个新的本地分支，或者将远程分支作分离的HEAD。 |
| `` n w `` | 新建工作树 |  |
| `` m `` | 合并到当前检出的分支 | 查看将选中项合并到当前分支的选项(正常合并，压缩合并) |
| `` r `` | Rebase current onto selected branch… | 将检出的分支变基到所选的分支上。 |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` <delete> `` | 删除 | 从远程删除远程分支。 |
| `` b t `` | 设置为上游 | 设置为检出分支的上游 |
| `` t s o `` | 排序 |  |
| `` e d d `` | 使用外部差异比较工具(git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | 聚焦主视图 |  |
| `` <enter> `` | 查看提交 |  |
| `` / `` | 通过文本过滤当前视图 |  |
