package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
)

// The upstream primary-file handler opens a conflict picker for a single
// dialog-only conflict instead of toggling its staging. Describe that existing
// dispatch using the same predicate, without embedding selected paths in IDs.
// Fork: the picker is the conflict menu (fork_conflict_menu.go), which x also opens
// for conflicted files only.
func filePrimaryCommandIdentity(nodes []*filetree.FileNode, needsDialog func(*models.File) bool) (string, string) {
	if len(nodes) == 1 && needsDialog(nodes[0].File) {
		return "conflict.file.resolve", "resolve"
	}
	return "file.toggle-stage", "toggle-stage"
}

func (self *FilesController) primaryFileCommandIdentity() (string, string) {
	nodes, _, _ := self.context().GetSelectedItems()
	return filePrimaryCommandIdentity(nodes, self.conflictNeedsResolutionDialog)
}

func (self *FilesController) primaryFileCommandID() string {
	id, _ := self.primaryFileCommandIdentity()
	return id
}

func (self *FilesController) primaryFileVerb() string {
	_, verb := self.primaryFileCommandIdentity()
	return verb
}

// Fork: x on conflicted files only resolves them (fork_conflict_menu.go); otherwise it discards.
func (self *FilesController) removeCommandIdentity() (string, string) {
	nodes, _, _ := self.context().GetSelectedItems()
	if _, resolves := self.filesToResolve(nodes); resolves {
		return "conflict.file.resolve", "resolve"
	}
	return "file.discard-menu", "discard"
}

func (self *FilesController) removeCommandID() string {
	id, _ := self.removeCommandIdentity()
	return id
}

func (self *FilesController) removeVerb() string {
	_, verb := self.removeCommandIdentity()
	return verb
}

func (self *FilesController) removeDescription() string {
	if id, _ := self.removeCommandIdentity(); id == "conflict.file.resolve" {
		return self.c.Tr.InspectResolveConflict
	}
	return self.c.Tr.Discard
}
