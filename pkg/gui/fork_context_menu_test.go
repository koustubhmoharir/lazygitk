package gui

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/keymap"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

func TestForkContextMenuFiltersWithoutUnshadowing(t *testing.T) {
	nav := &types.Binding{CommandID: "navigation.list.next", ViewName: "files", Keys: []gocui.Key{gocui.NewKeyRune('j')}}
	hidden := &types.Binding{CommandID: "repo.fetch", DefaultCommand: true, CommandPaths: [][]gocui.Key{{gocui.NewKeyRune('j'), gocui.NewKeyRune('f')}}}
	local := &types.Binding{CommandID: "file.delete", ViewName: "files", Keys: []gocui.Key{gocui.NewKeyRune('x')}}
	tree := forkContextTree(keymap.BuildCommandTree([]*types.Binding{nav, hidden, local}, "files"))
	assert.Len(t, tree.Children, 1)
	assert.True(t, tree.Children[0].Key.Equals(gocui.NewKeyRune('x')))
}

func TestForkContextMenuGroupFollowsCommandIdentity(t *testing.T) {
	binding := &types.Binding{CommandID: "diff.commit.worktree", DefaultCommand: true}
	tree := &keymap.CommandTree{Children: []keymap.CommandEdge{{Key: gocui.NewKeyRune('x'), Tree: &keymap.CommandTree{Bindings: []*types.Binding{binding}}}}}
	assert.Equal(t, "Compare and review", forkContextGroupDescription(tree))
	tree.Children = append(tree.Children, keymap.CommandEdge{Key: gocui.NewKeyRune('y'), Tree: &keymap.CommandTree{Bindings: []*types.Binding{{CommandID: "repo.fetch", DefaultCommand: true}}}})
	assert.Equal(t, "Commands", forkContextGroupDescription(tree))
}

func TestForkContextMenuShowsSingleActionBeforeInvoking(t *testing.T) {
	h := &forkPrefixMenuHarness{valid: true}
	flow := h.flow()
	flow.contextRoot = true
	leaf := &types.Binding{CommandID: "file.delete", Description: "Delete"}
	tree := &keymap.CommandTree{Children: []keymap.CommandEdge{{Key: gocui.NewKeyRune('x'), Tree: &keymap.CommandTree{Bindings: []*types.Binding{leaf}}}}}
	assert.NoError(t, flow.show(tree, nil, nil, nil))
	if !assert.Len(t, h.menus, 1) {
		return
	}
	assert.Empty(t, h.invoked)
	assert.Equal(t, "Context menu", h.menus[0].Title)
	assert.NoError(t, forkPrefixAccept(h, h.menus[0], h.menus[0].Items[0]))
	assert.Equal(t, []*types.Binding{leaf}, h.invoked)
}
