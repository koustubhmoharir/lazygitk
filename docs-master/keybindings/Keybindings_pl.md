_This file is auto-generated. To update, make the changes in the pkg/i18n directory and then run `go generate ./...` from the project root._

# Lazygit Skróty klawiszowe

## Globalne skróty klawiszowe

| Key | Action | Info |
|-----|--------|-------------|
| `` <alt+up>, <pgup> (fn+up/shift+k) `` | Przewiń główne okno w górę |  |
| `` <alt+down>, <pgdown> (fn+down/shift+j) `` | Przewiń główne okno w dół |  |
| `` t l c `` | Pokaż opcje dziennika poleceń | Pokaż opcje dla dziennika poleceń, np. pokazywanie/ukrywanie dziennika poleceń i skupienie na dzienniku poleceń. |
| `` u `` | Update branch | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` p `` | Wypchnij | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` g l `` | Pociągnij | Uses the branch selected when the action starts; changing selection cannot redirect an open prompt or running operation. |
| `` t d > `` | Increase rename similarity threshold | Increase the similarity threshold for a deletion and addition pair to be treated as a rename.<br><br>The default can be changed in the config file with the key 'git.renameSimilarityThreshold'. |
| `` t d < `` | Decrease rename similarity threshold | Decrease the similarity threshold for a deletion and addition pair to be treated as a rename.<br><br>The default can be changed in the config file with the key 'git.renameSimilarityThreshold'. |
| `` t d + `` | Zwiększ rozmiar kontekstu w widoku różnic | Increase the amount of the context shown around changes in the diff view.<br><br>The default can be changed in the config file with the key 'git.diffContextSize'. |
| `` t d - `` | Zmniejsz rozmiar kontekstu w widoku różnic | Decrease the amount of the context shown around changes in the diff view.<br><br>The default can be changed in the config file with the key 'git.diffContextSize'. |
| `` ~, t d a `` | Show the whole file | Show the whole file rather than the context around each change, in the built-in diff view. The choice stays for this session. |
| `` \, t d s `` | Cycle the diff layout | Cycle the built-in diff view between automatic, side by side and inline. Automatic is side by side when the pane is wide enough. The choice stays for this session. |
| `` t d l `` | Syntax language | Choose the language that this file is coloured as. The choice applies to every file with the same extension in this repository, or to every file with the same name if it has no extension. |
| `` t d m `` | Detect moved and copied lines |  |
| `` c p `` | Cherry-pick |  |
| `` c n `` | Cherry-pick without committing |  |
| `` c c `` | Continue the operation in progress |  |
| `` g n `` | Name and email | Set the name and email that commits are made with, here or in all repositories. |
| `` f `` | Pobierz | Pobierz zmiany ze zdalnego serwera. |
| `` : `` | Wykonaj polecenie w powłoce | Bring up a prompt where you can enter a shell command to execute. |
| `` g h o `` | Wyświetl opcje niestandardowej łatki |  |
| `` g o `` | Pokaż opcje scalania/rebase | Pokaż opcje do przerwania/kontynuowania/pominięcia bieżącego scalania/rebase. |
| `` <f5> `` | Odśwież | Odśwież stan git (tj. uruchom `git status`, `git branch`, itp. w tle, aby zaktualizować zawartość paneli). To nie uruchamia `git fetch`. |
| `` =, + `` | Następny tryb ekranu (normalny/półpełny/pełnoekranowy) |  |
| `` - `` | Poprzedni tryb ekranu |  |
| `` t n j `` | Jump to file in diff | Pick one of the files of the diff shown in the main view, and scroll the main view to it. The focus stays in this panel. |
| `` <esc> `` | Anuluj |  |
| `` ? `` | Otwórz menu przypisań klawiszy |  |
| `` q `` | Wyjdź |  |
| `` t a s `` | Suspend the application |  |
| `` t d w `` | Przełącz białe znaki | Toggle whether or not whitespace changes are shown in the diff view.<br><br>The default can be changed in the config file with the key 'git.ignoreWhitespaceInDiffView'. |
| `` e a `` | Edytuj plik konfiguracyjny | Otwórz plik w zewnętrznym edytorze. |
| `` w p `` | Filter by path |  |
| `` w u `` | Filter by author |  |
| `` w m `` | Filter by message |  |
| `` w t `` | Filter by added or removed text |  |
| `` w c `` | Clear the log filter |  |
| `` <f10> `` | Context menu |  |

## Nawigacja panelu listy

| Key | Action | Info |
|-----|--------|-------------|
| `` 1 `` | Focus Status panel |  |
| `` 2 `` | Focus Pliki panel |  |
| `` 3 `` | Focus Gałęzie panel |  |
| `` 4 `` | Focus Commity panel |  |
| `` 5 `` | Focus Schowek panel |  |
| `` <pgup> `` | Poprzednia strona |  |
| `` <pgdown> `` | Następna strona |  |
| `` <home> `` | Przewiń do góry |  |
| `` <end> `` | Przewiń do dołu |  |
| `` t h r `` | Przełącz zaznaczenie zakresu |  |
| `` <shift+down>, J `` | Zaznacz zakres w dół |  |
| `` <shift+up>, K `` | Zaznacz zakres w górę |  |
| `` / `` | Szukaj w bieżącym widoku po tekście |  |
| `` , `` | Poprzednia strona |  |
| `` . `` | Następna strona |  |
| `` <, <home> `` | Przewiń do góry |  |
| `` >, <end> `` | Przewiń do dołu |  |
| `` <alt+left> `` | Przewiń w lewo |  |
| `` <alt+right> `` | Przewiń w prawo |  |
| `` <ctrl+pgdown>, t ] `` | Następna zakładka |  |
| `` <ctrl+pgup>, t [ `` | Poprzednia zakładka |  |

## All files

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | Filtruj bieżący widok po tekście |  |
| `` 0 `` | Focus main view |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | Przełącz zatwierdzenie dla wybranego pliku. |
| `` x `` | Delete ignored files |  |
| `` i `` | Ignoruj lub wyklucz plik |  |
| `` v i `` | Why is this ignored? |  |
| `` w s `` | Filtruj pliki według statusu |  |
| `` <enter> `` | Focus file diff / Collapse directory |  |
| `` e e `` | Edytuj | Otwórz plik w zewnętrznym edytorze. |
| `` e o `` | Otwórz plik | Otwórz plik w domyślnej aplikacji. |
| `` t t t `` | Przełącz widok drzewa plików | Toggle file view between flat and tree layout. Flat layout shows all file paths in a single list, tree layout groups files by directory.<br><br>The default can be changed in the config file with the key 'gui.showFileTree'. |
| `` t t c `` | Collapse all files | Collapse all directories in the files tree |
| `` t t e `` | Expand all files | Expand all directories in the file tree |
| `` v b `` | Blame the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` y n `` | Copy file name |  |
| `` y f `` | Copy absolute path |  |
| `` y p `` | Ścieżka względna |  |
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
| `` <esc> `` | Wróć do panelu plików |  |
| `` / `` | Szukaj w bieżącym widoku po tekście |  |

## Commity

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` g b `` | Zobacz opcje bisect |  |
| `` m `` | Merge selected branch into current… | Scal wybraną gałąź z aktualnie sprawdzoną gałęzią. |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` <f2> `` | Przeformułuj | Przeformułuj wiadomość wybranego commita. |
| `` e r `` | Przeformułuj za pomocą edytora |  |
| `` <delete> `` | Usuń | Usuń wybrany commit. To usunie commit z gałęzi za pomocą przebazowania. Jeśli commit wprowadza zmiany, od których zależą późniejsze commity, być może będziesz musiał rozwiązać konflikty scalania. |
| `` g e p `` | Edytuj (rozpocznij interaktywne przebazowanie) | Edytuj wybrany commit. Użyj tego, aby rozpocząć interaktywne przebazowanie od wybranego commita. Podczas trwania przebazowania, to oznaczy wybrany commit do edycji, co oznacza, że po kontynuacji przebazowania, przebazowanie zostanie wstrzymane na wybranym commicie, aby umożliwić wprowadzenie zmian. |
| `` g i `` | Rozpocznij interaktywne przebazowanie | Rozpocznij interaktywne przebazowanie dla commitów na twojej gałęzi. To będzie zawierać wszystkie commity od HEAD do pierwszego commita scalenia lub commita głównej gałęzi.<br>Jeśli zamiast tego chcesz rozpocząć interaktywne przebazowanie od wybranego commita, naciśnij `{{.editKey}}`. |
| `` g r p `` | Wybierz | Oznacz wybrany commit do wybrania (podczas przebazowania). Oznacza to, że commit zostanie zachowany po kontynuacji przebazowania. |
| `` > `` | Przesuń commit w dół |  |
| `` < `` | Przesuń commit w górę |  |
| `` c p `` | Cherry-pick |  |
| `` g r b `` | Oznacz jako bazowy commit dla przebazowania | Wybierz bazowy commit dla następnego przebazowania. Kiedy robisz przebazowanie na gałąź, tylko commity powyżej bazowego commita zostaną przeniesione. Używa to polecenia `git rebase --onto`. |
| `` a `` | Popraw | Popraw commit ze zmianami zatwierdzonymi. Jeśli wybrany commit jest commit HEAD, to wykona `git commit --amend`. W przeciwnym razie commit zostanie poprawiony za pomocą przebazowania. |
| `` g e a `` | Popraw atrybut commita | Ustaw/Resetuj autora commita lub ustaw współautora. |
| `` g v c `` | Cofnij | Utwórz commit cofający dla wybranego commita, który stosuje zmiany wybranego commita w odwrotnej kolejności. |
| `` g v n `` | Revert without committing |  |
| `` n t `` | Otaguj commit | Utwórz nowy tag wskazujący na wybrany commit. Zostaniesz poproszony o wprowadzenie nazwy tagu i opcjonalnego opisu. |
| `` t l o `` | Zobacz opcje logów | Zobacz opcje dla logów commitów, np. zmiana kolejności sortowania, ukrywanie grafu gita, pokazywanie całego grafu gita. |
| `` e p v `` | Otwórz żądanie ściągnięcia w przeglądarce |  |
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
| `` s h `` | Twardy reset |  |
| `` s m `` | Mieszany reset |  |
| `` s s `` | Miękki reset |  |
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
| `` s c `` | Przełącz | Przełącz wybrany commit jako odłączoną HEAD. |
| `` e b `` | Otwórz commit w przeglądarce |  |
| `` g m n `` | Przenieś commity do nowej gałęzi | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | Nowe drzewo pracy |  |
| `` e d d `` | Otwórz zewnętrzne narzędzie różnic (git difftool) |  |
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
| `` / `` | Szukaj w bieżącym widoku po tekście |  |

## Compared directories

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | Filtruj bieżący widok po tekście |  |
| `` 0 `` | Focus main view |  |
| `` w g `` | Filter files by glob |  |
| `` <enter> `` | Open folder or go to diff |  |
| `` x `` | Copy or delete files |  |
| `` t t t `` | Przełącz widok drzewa plików | Toggle file view between flat and tree layout. Flat layout shows all file paths in a single list, tree layout groups files by directory.<br><br>The default can be changed in the config file with the key 'gui.showFileTree'. |
| `` t t c `` | Collapse all files | Collapse all directories in the files tree |
| `` t t e `` | Expand all files | Expand all directories in the file tree |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |

## Dodatkowy

| Key | Action | Info |
|-----|--------|-------------|
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | Toggle hunk selection | Toggle line-by-line vs. hunk selection mode. |
| `` e e `` | Edytuj plik | Otwórz plik w zewnętrznym edytorze. |
| `` g h t `` | Przełącz linie w łatce |  |
| `` <space> `` | Przełącz linie w łatce |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | Idź do poprzedniego fragmentu |  |
| `` ], t n h `` | Idź do następnego fragmentu |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | Exit back to side panel |  |
| `` g e n `` | Zatwierdź zmiany bez hooka pre-commit |  |
| `` e c `` | Zatwierdź zmiany używając edytora git |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | Szukaj w bieżącym widoku po tekście |  |

## Drzewa pracy

| Key | Action | Info |
|-----|--------|-------------|
| `` n w `` | Nowe drzewo pracy |  |
| `` s w `` | Przełącz | Przełącz do wybranego drzewa pracy. |
| `` e w `` | Otwórz w edytorze |  |
| `` <delete> `` | Usuń | Usuń wybrane drzewo pracy. To usunie zarówno katalog drzewa pracy, jak i metadane o drzewie pracy w katalogu .git. |
| `` <f2> `` | Edytuj | Move, lock or unlock, or repair the selected worktree. |
| `` <enter> `` | Pokaż commity |  |
| `` / `` | Filtruj bieżący widok po tekście |  |

## Dziennik reflog

| Key | Action | Info |
|-----|--------|-------------|
| `` y h `` | Copy commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | Twardy reset |  |
| `` s m `` | Mieszany reset |  |
| `` s s `` | Miękki reset |  |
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
| `` s c `` | Przełącz | Przełącz wybrany commit jako odłączoną HEAD. |
| `` e b `` | Otwórz commit w przeglądarce |  |
| `` g m n `` | Przenieś commity do nowej gałęzi | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | Nowe drzewo pracy |  |
| `` e d d `` | Otwórz zewnętrzne narzędzie różnic (git difftool) |  |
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
| `` / `` | Filtruj bieżący widok po tekście |  |

## Editing the file in the diff

| Key | Action | Info |
|-----|--------|-------------|
| `` <esc> `` | Back to the diff |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch the side that is edited |  |

## Input prompt

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Potwierdź |  |
| `` <esc> `` | Zamknij/Anuluj |  |

## Lokalne gałęzie

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | Kopiuj nazwę gałęzi do schowka |  |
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
| `` g y `` | Pokaż opcje git-flow |  |
| `` s h `` | Twardy reset |  |
| `` s m `` | Mieszany reset |  |
| `` s s `` | Miękki reset |  |
| `` n b `` | Create/move branch here… | Create or move a local branch to the selected commit without changing HEAD, the index or working files. |
| `` w b `` | Show branch / tag |  |
| `` w v `` | Show in Commits |  |
| `` s c `` | Przełącz | Przełącz wybrany element. |
| `` g m n `` | Przenieś commity do nowej gałęzi | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | Nowe drzewo pracy |  |
| `` e p c `` | Utwórz żądanie ściągnięcia |  |
| `` e p o `` | Zobacz opcje tworzenia pull requesta |  |
| `` e p v `` | Otwórz żądanie ściągnięcia w przeglądarce |  |
| `` y r `` | Kopiuj adres URL żądania ściągnięcia do schowka |  |
| `` <delete> `` | Usuń | Wyświetl opcje usuwania lokalnej/odległej gałęzi. |
| `` r `` | Rebase current onto selected branch… | Przebazuj przełączoną gałąź na wybraną gałąź. |
| `` m `` | Merge selected branch into current… | Scal wybraną gałąź z aktualnie sprawdzoną gałęzią. |
| `` b f `` | Fast-forward selected branches to upstreams (without fetch) | Move each selected branch to its upstream as it exists locally, without fetching. A branch behind its upstream fast-forwards with no prompt; a checked-out branch uses a fast-forward-only merge that keeps your uncommitted changes. You are asked only before overwriting ignored files. Diverged branches, branches without an upstream or with a missing tracking ref, and branches another worktree occupies are listed in one alert at the end. |
| `` n t `` | Nowy tag |  |
| `` t s o `` | Kolejność sortowania |  |
| `` <f2> `` | Zmień nazwę gałęzi |  |
| `` b t `` | Pokaż opcje upstream | Pokaż opcje dotyczące upstream gałęzi, np. ustawianie/usuwanie upstream i resetowanie do upstream. |
| `` e d d `` | Otwórz zewnętrzne narzędzie różnic (git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | Focus main view |  |
| `` <enter> `` | Pokaż commity |  |
| `` / `` | Filtruj bieżący widok po tekście |  |

## Menu

| Key | Action | Info |
|-----|--------|-------------|
| `` / `` | Filtruj bieżący widok po tekście |  |
| `` <enter> `` | Wykonaj |  |
| `` <esc> `` | Zamknij/Anuluj |  |

## Panel główny (normalny)

| Key | Action | Info |
|-----|--------|-------------|
| `` <mouse wheel down> (fn+up) `` | Przewiń w dół |  |
| `` <mouse wheel up> (fn+down) `` | Przewiń w górę |  |
| `` <space> `` | Toggle text review |  |
| `` d r `` | Reverse comparison |  |
| `` t n d `` | Switch diff pane | Switch to the other focused diff pane. |
| `` b `` | Toggle hunk selection | Toggle line-by-line vs. hunk selection mode. |
| `` e e `` | Edytuj plik | Otwórz plik w zewnętrznym edytorze. |
| `` g h t `` | Przełącz linie w łatce |  |
| `` <space> `` | Przełącz linie w łatce |  |
| `` g h t `` | Remove selected lines from custom patch |  |
| `` <space> `` | Remove selected lines from custom patch |  |
| `` x `` | Take the other side's lines | Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side. |
| `` y d `` | Copy selected diff lines to clipboard |  |
| `` [, t p h `` | Idź do poprzedniego fragmentu |  |
| `` ], t n h `` | Idź do następnego fragmentu |  |
| `` {, t p f `` | Go to previous file |  |
| `` }, t n f `` | Go to next file |  |
| `` t n j `` | Jump to file |  |
| `` e p v `` | Open pull request at selected line | Open the branch's pull request in your browser, at the line the selection is on, so that you can comment on it there. Only pull requests on GitHub are found. |
| `` <esc> `` | Exit back to side panel |  |
| `` g e n `` | Zatwierdź zmiany bez hooka pre-commit |  |
| `` e c `` | Zatwierdź zmiany używając edytora git |  |
| `` <enter> `` | Edit the file |  |
| `` <ctrl+z>, z u `` | Undo edit |  |
| `` <ctrl+y>, z r `` | Redo edit |  |
| `` <ctrl+s> `` | Save the side |  |
| `` <f6> `` | Switch review side |  |
| `` <f3> `` | Next occurrence |  |
| `` <shift+f3> `` | Previous occurrence |  |
| `` v b `` | Blame the file |  |
| `` / `` | Szukaj w bieżącym widoku po tekście |  |

## Panel potwierdzenia

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Potwierdź |  |
| `` <esc> `` | Zamknij/Anuluj |  |
| `` <ctrl+o> `` | Kopiuj do schowka |  |

## Pliki

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | Kopiuj ścieżkę do schowka |  |
| `` v f `` | All files |  |
| `` w g `` | Filter files by glob |  |
| `` <space> `` | Toggle staging of selected files | Przełącz zatwierdzenie dla wybranego pliku. |
| `` w s `` | Filtruj pliki według statusu |  |
| `` c `` | Commit | Zatwierdź zmiany zatwierdzone. |
| `` g e n `` | Zatwierdź zmiany bez hooka pre-commit |  |
| `` a `` | Popraw ostatni commit |  |
| `` e c `` | Zatwierdź zmiany używając edytora git |  |
| `` e e `` | Edytuj | Otwórz plik w zewnętrznym edytorze. |
| `` e o `` | Otwórz plik | Otwórz plik w domyślnej aplikacji. |
| `` i `` | Ignoruj lub wyklucz plik |  |
| `` <f5> `` | Odśwież | Odśwież stan git (tj. uruchom `git status`, `git branch`, itp. w tle, aby zaktualizować zawartość paneli). To nie uruchamia `git fetch`. |
| `` g s s `` | Schowaj | Schowaj wszystkie zmiany. Dla innych wariantów schowania, użyj klawisza wyświetlania opcji schowka. |
| `` g s o `` | Wyświetl opcje schowka | Wyświetl opcje schowka (np. schowaj wszystko, schowaj zatwierdzone, schowaj niezatwierdzone). |
| `` x `` | Odrzuć | Wyświetl opcje odrzucania zmian w wybranym pliku. |
| `` g z u `` | Pokaż opcje resetowania do upstream |  |
| `` g z w `` | Reset | Wyświetl opcje resetu dla drzewa roboczego (np. zniszczenie drzewa roboczego). |
| `` t t t `` | Przełącz widok drzewa plików | Toggle file view between flat and tree layout. Flat layout shows all file paths in a single list, tree layout groups files by directory.<br><br>The default can be changed in the config file with the key 'gui.showFileTree'. |
| `` e d d `` | Otwórz zewnętrzne narzędzie różnic (git difftool) |  |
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
| `` g u s `` | Update submodule | Aktualizuj wybrany submoduł. |
| `` t n d `` | Next comparison of the file |  |
| `` <left> `` | Collapse directory or select parent |  |
| `` <right> `` | Expand directory or select first child |  |
| `` <enter> `` | Inspect file | Focus the selected file's diff. A conflicted file opens its resolution, and a submodule entry enters the submodule. |
| `` 0 `` | Focus main view |  |
| `` / `` | Filtruj bieżący widok po tekście |  |

## Pliki commita

| Key | Action | Info |
|-----|--------|-------------|
| `` y p `` | Kopiuj ścieżkę do schowka |  |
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
| `` e o `` | Otwórz plik | Otwórz plik w domyślnej aplikacji. |
| `` e e `` | Edytuj | Otwórz plik w zewnętrznym edytorze. |
| `` e d d `` | Otwórz zewnętrzne narzędzie różnic (git difftool) |  |
| `` <space>, g h t `` | Przełącz plik włączony w łatkę | Przełącz, czy plik jest włączony w niestandardową łatkę. Zobacz https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches. |
| `` g h a `` | Przełącz wszystkie pliki | Dodaj/usuń wszystkie pliki commita do niestandardowej łatki. Zobacz https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches. |
| `` <enter> `` | Focus file diff / Toggle directory | If a file is selected, focus its diff so you can act on individual lines. If it is a directory, collapse or expand it. |
| `` t t t `` | Przełącz widok drzewa plików | Toggle file view between flat and tree layout. Flat layout shows all file paths in a single list, tree layout groups files by directory.<br><br>The default can be changed in the config file with the key 'gui.showFileTree'. |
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
| `` / `` | Filtruj bieżący widok po tekście |  |

## Podsumowanie commita

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Potwierdź |  |
| `` <esc> `` | Zamknij |  |
| `` <up>, k `` | Recall older cancelled message |  |
| `` <down>, j `` | Recall newer cancelled message |  |

## Schowek

| Key | Action | Info |
|-----|--------|-------------|
| `` g s a `` | Zastosuj | Zastosuj wpis schowka do katalogu roboczego. |
| `` g s p `` | Wyciągnij | Zastosuj wpis schowka do katalogu roboczego i usuń wpis schowka. |
| `` <delete> `` | Usuń | Usuń wpis schowka z listy schowka. |
| `` n w `` | Nowe drzewo pracy |  |
| `` <f2> `` | Zmień nazwę schowka |  |
| `` 0 `` | Focus main view |  |
| `` <enter>, v d `` | Changed files |  |
| `` v f `` | All files |  |
| `` / `` | Filtruj bieżący widok po tekście |  |

## Status

| Key | Action | Info |
|-----|--------|-------------|
| `` s n `` | Open repository by path |  |
| `` n c `` | Clone repository |  |
| `` n r `` | Create repository |  |
| `` n d `` | Compare two directories |  |
| `` n f `` | Compare two files |  |
| `` n s `` | Compare typed text |  |
| `` e a `` | Edytuj plik konfiguracyjny | Otwórz plik w zewnętrznym edytorze. |
| `` t a u `` | Sprawdź aktualizacje |  |
| `` s r `` | Przełącz na ostatnie repozytorium |  |
| `` t l n `` | Show/cycle all branch logs |  |
| `` t l p `` | Show/cycle all branch logs (reverse) |  |
| `` <enter>, 0 `` | Focus main view |  |

## Sub-commity

| Key | Action | Info |
|-----|--------|-------------|
| `` y i `` | Copy abbreviated commit hash |  |
| `` w v `` | Show in Commits |  |
| `` s d `` | Checkout detached HEAD |  |
| `` s h `` | Twardy reset |  |
| `` s m `` | Mieszany reset |  |
| `` s s `` | Miękki reset |  |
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
| `` s c `` | Przełącz | Przełącz wybrany commit jako odłączoną HEAD. |
| `` e b `` | Otwórz commit w przeglądarce |  |
| `` g m n `` | Przenieś commity do nowej gałęzi | Create a new branch and move the unpushed commits of the current branch to it. Useful if you meant to start new work and forgot to create a new branch first.<br><br>Note that this disregards the selection, the new branch is always created either from the main branch or stacked on top of the current branch (you get to choose which). |
| `` n w `` | Nowe drzewo pracy |  |
| `` e d d `` | Otwórz zewnętrzne narzędzie różnic (git difftool) |  |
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
| `` / `` | Szukaj w bieżącym widoku po tekście |  |

## Submoduły

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | Kopiuj nazwę submodułu do schowka |  |
| `` <enter> `` | Wejdź | Wejdź do submodułu. Po wejściu do submodułu możesz nacisnąć `<esc>`, aby wrócić do repozytorium nadrzędnego. |
| `` <delete> `` | Usuń | Usuń wybrany submoduł i odpowiadający mu katalog. |
| `` g u s `` | Aktualizuj | Aktualizuj wybrany submoduł. |
| `` n s `` | Nowy submoduł |  |
| `` <f2> `` | Zaktualizuj URL submodułu |  |
| `` g u i `` | Zainicjuj | Zainicjuj wybrany submoduł, aby przygotować do pobrania. Prawdopodobnie chcesz to kontynuować, wywołując akcję 'update', aby pobrać submoduł. |
| `` g u b `` | Pokaż opcje masowych operacji na submodułach |  |
| `` t a g `` | Jajko wielkanocne |  |
| `` / `` | Filtruj bieżący widok po tekście |  |

## Tagi

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | Skopiuj tag do schowka |  |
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
| `` s c `` | Przełącz | Przełącz wybrany tag jako odłączoną głowę (detached HEAD). |
| `` n t `` | Nowy tag | Utwórz nowy tag z bieżącego commita. Zostaniesz poproszony o wprowadzenie nazwy tagu i opcjonalnego opisu. |
| `` n w `` | Nowe drzewo pracy |  |
| `` <delete> `` | Usuń | Wyświetl opcje usuwania lokalnego/odległego tagu. |
| `` p `` | Wyślij tag | Wyślij wybrany tag do zdalnego. Zostaniesz poproszony o wybranie zdalnego. |
| `` e d d `` | Otwórz zewnętrzne narzędzie różnic (git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected tags |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | Focus main view |  |
| `` <enter> `` | Pokaż commity |  |
| `` / `` | Filtruj bieżący widok po tekście |  |

## Zdalne

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Wyświetl gałęzie |  |
| `` n r `` | Nowy zdalny |  |
| `` <delete> `` | Usuń | Usuń wybrany zdalny. Wszelkie lokalne gałęzie śledzące gałąź zdalną z tego zdalnego nie zostaną dotknięte. |
| `` <f2> `` | Edytuj | Edytuj nazwę lub URL wybranego zdalnego. |
| `` f `` | Pobierz | Pobierz aktualizacje z zdalnego repozytorium. Pobiera nowe commity i gałęzie bez scalania ich z lokalnymi gałęziami. |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` n f `` | Add fork remote | Quickly add a fork remote by replacing the owner in the origin URL and optionally check out a branch from new remote. |
| `` / `` | Filtruj bieżący widok po tekście |  |

## Zdalne gałęzie

| Key | Action | Info |
|-----|--------|-------------|
| `` y n `` | Kopiuj nazwę gałęzi do schowka |  |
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
| `` s c `` | Przełącz | Przełącz na nową lokalną gałąź na podstawie wybranej gałęzi zdalnej. Nowa gałąź będzie śledzić gałąź zdalną. |
| `` n w `` | Nowe drzewo pracy |  |
| `` m `` | Scal | Scal wybraną gałąź z aktualnie sprawdzoną gałęzią. |
| `` r `` | Rebase current onto selected branch… | Przebazuj przełączoną gałąź na wybraną gałąź. |
| `` g p `` | Prune | Remove the remote-tracking branches that the remote no longer has. Local branches stay. |
| `` <delete> `` | Usuń | Usuń gałąź zdalną ze zdalnego. |
| `` b t `` | Ustaw jako upstream | Ustaw wybraną gałąź zdalną jako upstream sprawdzonej gałęzi. |
| `` t s o `` | Kolejność sortowania |  |
| `` e d d `` | Otwórz zewnętrzne narzędzie różnic (git difftool) |  |
| `` d w `` | Compare with the working files |  |
| `` d b `` | Changes since it split from the current branch |  |
| `` d c `` | Compare with another commit or branch… |  |
| `` d d `` | Compare the two selected branches |  |
| `` <space> `` | Toggle selection |  |
| `` t c `` | Clear selection |  |
| `` w a `` | Show selected refs and their ancestors |  |
| `` w d `` | Show selected refs and their descendants |  |
| `` 0 `` | Focus main view |  |
| `` <enter> `` | Pokaż commity |  |
| `` / `` | Filtruj bieżący widok po tekście |  |
