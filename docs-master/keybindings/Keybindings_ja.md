_This file is auto-generated. To update, make the changes in the pkg/i18n directory and then run `go generate ./...` from the project root._

# Lazygit キーバインディング

## グローバルキーバインド

| Key | Action | Info |
|-----|--------|-------------|
| `` <alt+up>, <pgup> (fn+up/shift+k) `` | メインウィンドウを上にスクロール |  |
| `` <alt+down>, <pgdown> (fn+down/shift+j) `` | メインウィンドウを下にスクロール |  |
| `` t l c `` | コマンドログオプションを表示 | コマンドログのオプションを表示します（例：コマンドログの表示/非表示、コマンドログへのフォーカスなど）。 |
| `` u `` | Update branch | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` p `` | プッシュ | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` g l `` | プル | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` t d > `` | リネーム検出の類似度しきい値を上げる | Increase the similarity threshold for a deletion and addition pair to be treated as a rename.<br><br>The default can be changed in the config file with the key 'git.renameSimilarityThreshold'. |
| `` t d < `` | リネーム検出の類似度しきい値を下げる | Decrease the similarity threshold for a deletion and addition pair to be treated as a rename.<br><br>The default can be changed in the config file with the key 'git.renameSimilarityThreshold'. |
| `` t d + `` | 差分コンテキストサイズを増やす | Increase the amount of the context shown around changes in the diff view.<br><br>The default can be changed in the config file with the key 'git.diffContextSize'. |
| `` t d - `` | 差分コンテキストサイズを減らす | Decrease the amount of the context shown around changes in the diff view.<br><br>The default can be changed in the config file with the key 'git.diffContextSize'. |
| `` ~, t d a `` | Show the whole file | Show the whole file rather than the context around each change, in the built-in diff view. The choice stays for this session. |
| `` \, t d s `` | Cycle the diff layout | Cycle the built-in diff view between automatic, side by side and inline. Automatic is side by side when the pane is wide enough. The choice stays for this session. |
| `` t d l `` | Syntax language | Choose the language that this file is coloured as. The choice applies to every file with the same extension in this repository, or to every file with the same name if it has no extension. |
| `` t d m `` | Detect moved and copied lines |  |
| `` c p `` | チェリーピック |  |
| `` c n `` | Cherry-pick without committing |  |
| `` c c `` | Continue the operation in progress |  |
| `` g n `` | Name and email | Set the name and email that commits are made with, here or in all repositories. |
| `` f `` | フェッチ | リモートから変更をフェッチします。 |
| `` : `` | シェルコマンドを実行 | 実行するシェルコマンドを入力するプロンプトを表示します。 |
| `` g h o `` | カスタムパッチオプションを表示 |  |
| `` g o `` | マージ/リベースオプションを表示 | 現在のマージ/リベースを中止/継続/スキップするオプションを表示します。 |
| `` <f5> `` | 更新 | Gitの状態を更新します（`git status`、`git branch`などをバックグラウンドで実行してパネルの内容を更新します）。これは`git fetch`を実行しません。 |
| `` =, + `` | 次の画面モード（通常/半分/全画面） |  |
| `` - `` | 前の画面モード |  |
| `` t n j `` | Jump to file in diff | Pick one of the files of the diff shown in the main view, and scroll the main view to it. The focus stays in this panel. |
| `` <esc> `` | キャンセル |  |
| `` ? `` | キーバインディングメニューを開く |  |
| `` q `` | 終了 |  |
| `` t a s `` | Suspend the application |  |
| `` t d w `` | 空白表示の切り替え | Toggle whether or not whitespace changes are shown in the diff view.<br><br>The default can be changed in the config file with the key 'git.ignoreWhitespaceInDiffView'. |
| `` e a `` | 設定ファイルを編集 | 外部エディタでファイルを開きます。 |
| `` w p `` | Filter by path |  |
| `` w u `` | Filter by author |  |
| `` w m `` | Filter by message |  |
| `` w t `` | Filter by added or removed text |  |
| `` w c `` | Clear the log filter |  |
| `` <f10> `` | Context menu |  |

## リストパネルのナビゲーション

| Key | Action | Info |
|-----|--------|-------------|
| `` 1 `` | Focus ステータス panel |  |
| `` 2 `` | Focus ファイル panel |  |
| `` 3 `` | Focus ブランチ panel |  |
| `` 4 `` | Focus コミット panel |  |
| `` 5 `` | Focus スタッシュ panel |  |
| `` <pgup> `` | 前のページ |  |
| `` <pgdown> `` | 次のページ |  |
| `` <home> `` | 先頭にスクロール |  |
| `` <end> `` | 末尾にスクロール |  |
| `` t h r `` | 範囲選択を切り替え |  |
| `` <shift+down>, J `` | 範囲選択を下に |  |
| `` <shift+up>, K `` | 範囲選択を上に |  |
| `` / `` | 現在のビューをテキストで検索 |  |
| `` , `` | 前のページ |  |
| `` . `` | 次のページ |  |
| `` <, <home> `` | 先頭にスクロール |  |
| `` >, <end> `` | 末尾にスクロール |  |
| `` <alt+left> `` | 左にスクロール |  |
| `` <alt+right> `` | 右にスクロール |  |
| `` <ctrl+pgdown>, t ] `` | 次のタブ |  |
| `` <ctrl+pgup>, t [ `` | 前のタブ |  |

## All files

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | 現在のビューをテキストでフィルタリング |  |
| `` 0 `` | メインビューにフォーカス |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | 選択したファイルのステージ状態を切り替えます。 |
| `` x `` | Delete ignored files |  |
| `` i `` | ファイルを無視または除外 |  |
| `` v i `` | Why is this ignored? |  |
| `` w s `` | ステータスでファイルをフィルタリング |  |
| `` <enter> `` | Focus file diff / Collapse directory |  |
| `` e e `` | 編集 | 外部エディタでファイルを開きます。 |
| `` e o `` | ファイルを開く | デフォルトのアプリケーションでファイルを開きます。 |
| `` t t t `` | ファイルツリービューを切り替え | ファイル表示をフラット表示とツリー表示で切り替えます。フラット表示はすべてのファイルパスを一覧で表示し、ツリー表示はディレクトリごとにファイルをグループ化します。<br><br>デフォルトは設定ファイル内の 'gui.showFileTree' キーで変更できます。 |
| `` t t c `` | すべてのファイルを折りたたむ | ファイルツリー内のすべてのディレクトリを折りたたみます |
| `` t t e `` | すべてのファイルを展開 | ファイルツリー内のすべてのディレクトリを展開します |
| `` v b `` | Blame the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` y n `` | Copy file name |  |
| `` y f `` | Copy absolute path |  |
| `` y p `` | 相対パス |  |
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
| `` <esc> `` | ファイルパネルに戻る |  |
| `` / `` | 現在のビューをテキストで検索 |  |

## Compared directories

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | 現在のビューをテキストでフィルタリング |  |
| `` 0 `` | メインビューにフォーカス |  |
| `` w g `` | Filter files by glob |  |
| `` <enter> `` | Open folder or go to diff |  |
| `` x `` | Copy or delete files |  |
| `` t t t `` | ファイルツリービューを切り替え | ファイル表示をフラット表示とツリー表示で切り替えます。フラット表示はすべてのファイルパスを一覧で表示し、ツリー表示はディレクトリごとにファイルをグループ化します。<br><br>デフォルトは設定ファイル内の 'gui.showFileTree' キーで変更できます。 |
| `` t t c `` | すべてのファイルを折りたたむ | ファイルツリー内のすべてのディレクトリを折りたたみます |
| `` t t e `` | すべてのファイルを展開 | ファイルツリー内のすべてのディレクトリを展開します |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |

## Editing the file in the diff

| Key | Action | Info |
|-----|--------|-------------|
| `` <esc> `` | Back to the diff |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch the side that is edited |  |

## Input prompt

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 確認 |  |
| `` <esc> `` | 閉じる/キャンセル |  |

## コミット

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` g b `` | bisectオプションを表示 |  |
| `` m `` | Merge selected branch into current… | 選択した項目を現在のブランチにマージするためのオプションを表示します（通常のマージ、スカッシュマージ） |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` <f2> `` | メッセージ変更 | 選択したコミットのメッセージを変更します。 |
| `` e r `` | エディタでメッセージ変更 |  |
| `` <delete> `` | 削除 | 選択したコミットを削除します。これはリベースを通じてブランチからコミットを削除します。コミットが後続のコミットが依存する変更を行っている場合、マージコンフリクトを解決する必要があるかもしれません。 |
| `` g e p `` | 編集（対話型リベースを開始） | 選択したコミットを編集します。これを使用して、選択したコミットから対話型リベースを開始します。すでにリベース中の場合、これは選択したコミットを編集用にマークし、リベースを続行すると、リベースは選択したコミットで一時停止して変更を行えるようにします。 |
| `` g i `` | 対話的リベースを開始 | ブランチ上のコミットの対話的リベースを開始します。これには、HEADコミットから最初のマージコミットまたはメインブランチのコミットまでのすべてのコミットが含まれます。<br>選択したコミットから対話的リベースを開始したい場合は、代わりに `{{.editKey}}` を押してください。 |
| `` g r p `` | ピック | 選択したコミットをピックするようにマークします（リベース中）。これは、リベースを続行すると、コミットが保持されることを意味します。 |
| `` > `` | コミットを1つ下に移動 |  |
| `` < `` | コミットを1つ上に移動 |  |
| `` c p `` | チェリーピック |  |
| `` g r b `` | リベース用のベースコミットとしてマーク | 次のリベース用のベースコミットを選択します。ブランチにリベースするとき、ベースコミットより上のコミットのみが持ち込まれます。これは `git rebase --onto` コマンドを使用します。 |
| `` a `` | 修正 | ステージされた変更でコミットを修正します。選択したコミットがHEADコミットの場合、これは `git commit --amend` を実行します。それ以外の場合、コミットはリベースを通じて修正されます。 |
| `` g e a `` | コミット属性を修正 | コミット作者の設定/リセットまたは共同作者の設定を行います。 |
| `` g v c `` | リバート | 選択したコミットの変更を逆に適用する、リバートコミットを作成します。 |
| `` g v n `` | Revert without committing |  |
| `` n t `` | コミットにタグを付ける | 選択したコミットを指すタグを新規作成します。タグ名とオプションの説明を入力するよう促されます。 |
| `` t l o `` | ログオプションを表示 | コミットログのオプションを表示します（例：並び順の変更、Gitグラフの非表示、Gitグラフ全体の表示）。 |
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
| `` s h `` | ハードリセット |  |
| `` s m `` | ミックスリセット |  |
| `` s s `` | ソフトリセット（変更を保持してステージ） |  |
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
| `` s c `` | チェックアウト（ブランチの切り替え） | 選択したコミットをデタッチドヘッド（特定のブランチに属さない状態）としてチェックアウトします。 |
| `` e b `` | ブラウザでコミットを開く |  |
| `` g m n `` | コミットを新しいブランチに移動 | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | 新しいワークツリー |  |
| `` e d d `` | 外部差分ツールを開く（git difftool） |  |
| `` t l s `` | 現在のブランチのコミットを選択 |  |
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
| `` 0 `` | メインビューにフォーカス |  |
| `` <enter> `` | Changed files |  |
| `` v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 現在のビューをテキストで検索 |  |

## コミットファイル

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | パスをクリップボードにコピー |  |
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
| `` e o `` | ファイルを開く | デフォルトのアプリケーションでファイルを開きます。 |
| `` e e `` | 編集 | 外部エディタでファイルを開きます。 |
| `` e d d `` | 外部差分ツールを開く（git difftool） |  |
| `` <space>, g h t `` | パッチに含めるファイルを切り替え | ファイルがカスタムパッチに含まれるかどうかを切り替えます。https://github.com/jesseduffield/lazygit#rebase-magic-custom-patchesを参照してください。 |
| `` g h a `` | すべてのファイルを切り替え | コミットのすべてのファイルをカスタムパッチに追加/削除します。https://github.com/jesseduffield/lazygit#rebase-magic-custom-patchesを参照してください。 |
| `` <enter> `` | Focus file diff / Toggle directory | If a file is selected, focus its diff so you can act on individual lines. If it is a directory, collapse or expand it. |
| `` t t t `` | ファイルツリービューを切り替え | ファイル表示をフラット表示とツリー表示で切り替えます。フラット表示はすべてのファイルパスを一覧で表示し、ツリー表示はディレクトリごとにファイルをグループ化します。<br><br>デフォルトは設定ファイル内の 'gui.showFileTree' キーで変更できます。 |
| `` t t c `` | すべてのファイルを折りたたむ | ファイルツリー内のすべてのディレクトリを折りたたみます |
| `` t t e `` | すべてのファイルを展開 | ファイルツリー内のすべてのディレクトリを展開します |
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
| `` 0 `` | メインビューにフォーカス |  |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## コミット概要

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 確認 |  |
| `` <esc> `` | 閉じる |  |
| `` <up>, k `` | Recall older cancelled message |  |
| `` <down>, j `` | Recall newer cancelled message |  |

## サブコミット

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | ハードリセット |  |
| `` s m `` | ミックスリセット |  |
| `` s s `` | ソフトリセット（変更を保持してステージ） |  |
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
| `` s c `` | チェックアウト（ブランチの切り替え） | 選択したコミットをデタッチドヘッド（特定のブランチに属さない状態）としてチェックアウトします。 |
| `` e b `` | ブラウザでコミットを開く |  |
| `` g m n `` | コミットを新しいブランチに移動 | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | 新しいワークツリー |  |
| `` e d d `` | 外部差分ツールを開く（git difftool） |  |
| `` t l s `` | 現在のブランチのコミットを選択 |  |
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
| `` 0 `` | メインビューにフォーカス |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 現在のビューをテキストで検索 |  |

## サブモジュール

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | サブモジュール名をクリップボードにコピー |  |
| `` <enter> `` | 入る | サブモジュールに入ります。サブモジュールに入った後、`<esc>`を押して親リポジトリに戻ることができます。 |
| `` <delete> `` | 削除 | 選択したサブモジュールとそれに対応するディレクトリを削除します。 |
| `` g u s `` | 更新 | 選択したサブモジュールを更新します。 |
| `` n s `` | 新しいサブモジュール |  |
| `` <f2> `` | サブモジュールURLを更新 |  |
| `` g u i `` | 初期化 | 選択したサブモジュールを初期化してフェッチの準備をします。おそらく、続いて「更新」アクションを呼び出してサブモジュールをフェッチしたいでしょう。 |
| `` g u b `` | 一括サブモジュールオプションを表示 |  |
| `` t a g `` | イースターエッグ |  |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## スタッシュ

| Key | Action | Info |
|-----|--------|-------------|
| `` g s a `` | 適用 | スタッシュエントリをワーキングディレクトリに適用します。 |
| `` g s p `` | ポップ | スタッシュエントリをワーキングディレクトリに適用し、スタッシュエントリを削除します。 |
| `` <delete> `` | 削除 | スタッシュリストからスタッシュエントリを削除します。 |
| `` n w `` | 新しいワークツリー |  |
| `` <f2> `` | スタッシュの名前を変更 |  |
| `` 0 `` | メインビューにフォーカス |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## ステータス

| Key | Action | Info |
|-----|--------|-------------|
| `` s n `` | Open repository by path |  |
| `` n c `` | Clone repository |  |
| `` n r `` | Create repository |  |
| `` n d `` | Compare two directories |  |
| `` n f `` | Compare two files |  |
| `` n s `` | Compare typed text |  |
| `` e a `` | 設定ファイルを編集 | 外部エディタでファイルを開きます。 |
| `` t a u `` | 更新を確認 |  |
| `` s r `` | 最近のリポジトリをチェックアウト |  |
| `` t l n `` | ブランチログの表示モードを順に切り替え |  |
| `` t l p `` | Show/cycle all branch logs (reverse) |  |
| `` <enter>, 0 `` | メインビューにフォーカス |  |

## セカンダリ

| Key | Action | Info |
|-----|--------|-------------|
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | ハンクの選択を切り替える | Toggle line-by-line vs. hunk selection mode. |
| `` e e `` | ファイルを編集 | 外部エディタでファイルを開きます。 |
| `` g h t `` | パッチ内の行を切り替え |  |
| `` <space> `` | パッチ内の行を切り替え |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | 前のハンクに移動 |  |
| `` ], t n h `` | 次のハンクに移動 |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | サイドパネルに戻る |  |
| `` g e n `` | pre-commitフックなしで変更をコミット |  |
| `` e c `` | Gitエディタを使用して変更をコミット |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | 現在のビューをテキストで検索 |  |

## タグ

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | タグをクリップボードにコピー |  |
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
| `` s c `` | チェックアウト（ブランチの切り替え） | 選択したタグをデタッチドHEADとしてチェックアウトします。 |
| `` n t `` | 新しいタグを作成 | 現在のコミットから新しいタグを作成します。タグ名とオプションの説明を入力するよう促されます。 |
| `` n w `` | 新しいワークツリー |  |
| `` <delete> `` | 削除 | ローカル/リモートタグの削除オプションを表示します。 |
| `` p `` | タグをプッシュ | 選択したタグをリモートにプッシュします。リモートを選択するよう促されます。 |
| `` e d d `` | 外部差分ツールを開く（git difftool） |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected tags |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | メインビューにフォーカス |  |
| `` <enter> `` | コミットを表示 |  |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## ファイル

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | パスをクリップボードにコピー |  |
| `` v f `` | All files |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | 選択したファイルのステージ状態を切り替えます。 |
| `` w s `` | ステータスでファイルをフィルタリング |  |
| `` c `` | コミット | ステージされた変更をコミットします。 |
| `` g e n `` | pre-commitフックなしで変更をコミット |  |
| `` a `` | 直前のコミットを修正 |  |
| `` e c `` | Gitエディタを使用して変更をコミット |  |
| `` e e `` | 編集 | 外部エディタでファイルを開きます。 |
| `` e o `` | ファイルを開く | デフォルトのアプリケーションでファイルを開きます。 |
| `` i `` | ファイルを無視または除外 |  |
| `` <f5> `` | 更新 | Gitの状態を更新します（`git status`、`git branch`などをバックグラウンドで実行してパネルの内容を更新します）。これは`git fetch`を実行しません。 |
| `` g s s `` | スタッシュ | すべての変更をスタッシュします。スタッシュの他のバリエーションについては、スタッシュオプションを表示するキーバインディングを使用してください。 |
| `` g s o `` | スタッシュオプションを表示 | スタッシュオプション（すべてをスタッシュ、ステージされた変更をスタッシュ、ステージされていない変更をスタッシュなど）を表示します。 |
| `` x `` | 破棄 | 選択したファイルの変更を破棄するオプションを表示します。 |
| `` g z u `` | アップストリームへのリセットオプションを表示 |  |
| `` g z w `` | リセット | 作業ツリーのリセットオプション（例：作業ツリーの完全破棄）を表示します。 |
| `` t t t `` | ファイルツリービューを切り替え | ファイル表示をフラット表示とツリー表示で切り替えます。フラット表示はすべてのファイルパスを一覧で表示し、ツリー表示はディレクトリごとにファイルをグループ化します。<br><br>デフォルトは設定ファイル内の 'gui.showFileTree' キーで変更できます。 |
| `` e d d `` | 外部差分ツールを開く（git difftool） |  |
| `` t t c `` | すべてのファイルを折りたたむ | ファイルツリー内のすべてのディレクトリを折りたたみます |
| `` t t e `` | すべてのファイルを展開 | ファイルツリー内のすべてのディレクトリを展開します |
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
| `` g u s `` | Update submodule | 選択したサブモジュールを更新します。 |
| `` t n d `` | Next comparison of the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` <enter> `` | Inspect file | Focus the selected file's diff. A conflicted file opens its resolution, and a submodule entry enters the submodule. |
| `` 0 `` | メインビューにフォーカス |  |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## メインパネル（通常）

| Key | Action | Info |
|-----|--------|-------------|
| `` <mouse wheel down> (fn+up) `` | 下にスクロール |  |
| `` <mouse wheel up> (fn+down) `` | 上にスクロール |  |
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | ハンクの選択を切り替える | Toggle line-by-line vs. hunk selection mode. |
| `` e e `` | ファイルを編集 | 外部エディタでファイルを開きます。 |
| `` g h t `` | パッチ内の行を切り替え |  |
| `` <space> `` | パッチ内の行を切り替え |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | 前のハンクに移動 |  |
| `` ], t n h `` | 次のハンクに移動 |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | サイドパネルに戻る |  |
| `` g e n `` | pre-commitフックなしで変更をコミット |  |
| `` e c `` | Gitエディタを使用して変更をコミット |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | 現在のビューをテキストで検索 |  |

## メニュー

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | 現在のビューをテキストでフィルタリング |  |
| `` <enter> `` | 実行 |  |
| `` <esc> `` | 閉じる/キャンセル |  |

## リフログ

| Key | Action | Info |
|-----|--------|-------------|
| `` y h `` | Copy commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | ハードリセット |  |
| `` s m `` | ミックスリセット |  |
| `` s s `` | ソフトリセット（変更を保持してステージ） |  |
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
| `` s c `` | チェックアウト（ブランチの切り替え） | 選択したコミットをデタッチドヘッド（特定のブランチに属さない状態）としてチェックアウトします。 |
| `` e b `` | ブラウザでコミットを開く |  |
| `` g m n `` | コミットを新しいブランチに移動 | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | 新しいワークツリー |  |
| `` e d d `` | 外部差分ツールを開く（git difftool） |  |
| `` t l s `` | 現在のブランチのコミットを選択 |  |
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
| `` 0 `` | メインビューにフォーカス |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## リモート

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | ブランチを表示 |  |
| `` n r `` | 新しいリモート |  |
| `` <delete> `` | 削除 | 選択したリモートを削除します。そのリモートからのリモートブランチを追跡しているローカルブランチは影響を受けません。 |
| `` <f2> `` | 編集 | 選択したリモートの名前またはURLを編集します。 |
| `` f `` | フェッチ | リモートリポジトリから更新をフェッチします。これにより、ローカルブランチにマージせずに新しいコミットとブランチを取得します。 |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` n f `` | Add fork remote | Quickly add a fork remote by replacing the owner in the origin URL and optionally check out a branch from new remote. |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## リモートブランチ

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | ブランチ名をクリップボードにコピー |  |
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
| `` s c `` | チェックアウト（ブランチの切り替え） | 選択したリモートブランチに基づいて新しいローカルブランチをチェックアウトするか、リモートブランチをデタッチドヘッドとしてチェックアウトします。 |
| `` n w `` | 新しいワークツリー |  |
| `` m `` | マージ | 選択した項目を現在のブランチにマージするためのオプションを表示します（通常のマージ、スカッシュマージ） |
| `` r `` | Rebase current onto selected branch… | チェックアウトしたブランチを選択したブランチ上にリベースします。 |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` <delete> `` | 削除 | リモートからリモートブランチを削除します。 |
| `` b t `` | アップストリームとして設定 | 選択したリモートブランチをチェックアウトされたブランチのアップストリームとして設定します。 |
| `` t s o `` | 並び順 |  |
| `` e d d `` | 外部差分ツールを開く（git difftool） |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | メインビューにフォーカス |  |
| `` <enter> `` | コミットを表示 |  |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## ローカルブランチ

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | ブランチ名をクリップボードにコピー |  |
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
| `` g y `` | git-flowオプションを表示 |  |
| `` s h `` | ハードリセット |  |
| `` s m `` | ミックスリセット |  |
| `` s s `` | ソフトリセット（変更を保持してステージ） |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` w b `` | Show branch / tag |  |
| `` w v `` | Show in Commits |  |
| `` s c `` | チェックアウト（ブランチの切り替え） | 選択した項目をチェックアウトします。 |
| `` g m n `` | コミットを新しいブランチに移動 | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | 新しいワークツリー |  |
| `` e p c `` | プルリクエストを作成 |  |
| `` e p o `` | プルリクエスト作成オプションを表示 |  |
| `` e p v `` | Open pull request in browser |  |
| `` y r `` | プルリクエストURLをクリップボードにコピー |  |
| `` <delete> `` | 削除 | ローカル/リモートブランチの削除オプションを表示します。 |
| `` r `` | Rebase current onto selected branch… | チェックアウトしたブランチを選択したブランチ上にリベースします。 |
| `` m `` | Merge selected branch into current… | 選択した項目を現在のブランチにマージするためのオプションを表示します（通常のマージ、スカッシュマージ） |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` n t `` | 新しいタグを作成 |  |
| `` t s o `` | 並び順 |  |
| `` <f2> `` | ブランチ名を変更 |  |
| `` b t `` | アップストリームオプションを表示 | ブランチのアップストリームに関連するオプションを表示します（例：アップストリームの設定/解除やアップストリームへのリセット）。 |
| `` e d d `` | 外部差分ツールを開く（git difftool） |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | メインビューにフォーカス |  |
| `` <enter> `` | コミットを表示 |  |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## ワークツリー

| Key | Action | Info |
|-----|--------|-------------|
| `` n w `` | 新しいワークツリー |  |
| `` s w `` | チェックアウト（切り替え） | 選択したワークツリーをチェックアウト（切り替え）します。 |
| `` e w `` | エディタで開く |  |
| `` <delete> `` | 削除 | 選択したワークツリーを削除します。これはワークツリーのディレクトリとワークツリーに関するメタデータの両方を.gitディレクトリから削除します。 |
| `` <f2> `` | 編集 | Move, lock or unlock, or repair the selected worktree. |
| `` <enter> `` | コミットを表示 |  |
| `` / `` | 現在のビューをテキストでフィルタリング |  |

## 確認パネル

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | 確認 |  |
| `` <esc> `` | 閉じる/キャンセル |  |
| `` <ctrl+o> `` | クリップボードにコピー |  |
