package patch

// Fork: Space and a in the files of a commit toggle whole files. Git's diffs are loaded on a
// worker, and the patch is then changed in one step on the UI thread, which renders it. Adding
// the files one by one on the worker let a render in between show part of the change.

// FileToToggle is a file of the commit, with the path it was renamed from, if any.
type FileToToggle struct {
	Path         string
	PreviousPath string
}

// FilesToggle holds the diffs of the files to toggle, and the patch that they are for.
type FilesToggle struct {
	files    []FileToToggle
	infos    map[string]*fileInfo
	from, to string
	reverse  bool
}

// PrepareToggle starts a toggle of the files, with the diffs that the patch has already loaded.
// Call it on the UI thread.
func (p *PatchBuilder) PrepareToggle(files []FileToToggle) *FilesToggle {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	toggle := &FilesToggle{files: files, infos: map[string]*fileInfo{}, from: p.From, to: p.To, reverse: p.reverse}
	for _, file := range files {
		if info, ok := p.fileInfoMap[file.Path]; ok {
			toggle.infos[file.Path] = &fileInfo{mode: UNSELECTED, diff: info.diff, previousPath: info.previousPath}
		}
	}
	return toggle
}

// LoadDiffs loads the diffs that are still missing. It doesn't read or change the patch, so it
// can run on a worker.
func (p *PatchBuilder) LoadDiffs(toggle *FilesToggle) error {
	for _, file := range toggle.files {
		if toggle.infos[file.Path] != nil {
			continue
		}
		diff, err := p.loadFileDiff(toggle.from, toggle.to, toggle.reverse, file.Path, file.PreviousPath)
		if err != nil {
			return err
		}
		toggle.infos[file.Path] = &fileInfo{mode: UNSELECTED, diff: diff, previousPath: file.PreviousPath}
	}
	return nil
}

// ApplyToggle adds all the files whole when any of them is not whole in the patch yet,
// and removes all of them otherwise. A patch that becomes empty is given up. It does nothing
// when another patch, or none, is being built by now. Call it on the UI thread.
func (p *PatchBuilder) ApplyToggle(toggle *FilesToggle) {
	p.mutex.Lock()
	if p.To == "" || p.From != toggle.from || p.To != toggle.to || p.reverse != toggle.reverse {
		p.mutex.Unlock()
		return
	}
	infos := make([]*fileInfo, 0, len(toggle.files))
	adding := false
	for _, file := range toggle.files {
		info, ok := p.fileInfoMap[file.Path]
		if !ok {
			info = toggle.infos[file.Path]
			p.fileInfoMap[file.Path] = info
		}
		adding = adding || info.mode != WHOLE
		infos = append(infos, info)
	}
	for _, info := range infos {
		if adding {
			p.addFileWhole(info)
		} else {
			p.removeFile(info)
		}
	}
	p.generation++
	p.mutex.Unlock()

	if p.IsEmpty() {
		p.Reset()
	}
}
