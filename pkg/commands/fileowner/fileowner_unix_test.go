//go:build unix

package fileowner

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOwnerForNewItem(t *testing.T) {
	parent := ids{10, 20}
	for _, s := range []struct {
		name             string
		setgid           bool
		sudoUID, sudoGID string
		expected         ids
	}{
		{name: "without sudo", expected: parent},
		{name: "without sudo's user", sudoGID: "2", expected: parent},
		{name: "sudo", sudoUID: "1", sudoGID: "2", expected: ids{1, 2}},
		{name: "a setgid folder's group wins", setgid: true, sudoUID: "1", sudoGID: "2", expected: ids{1, 20}},
		{name: "no sudo group", sudoUID: "1", expected: ids{1, 20}},
		{name: "not numbers", sudoUID: "x", sudoGID: "2", expected: parent},
		{name: "not a group", sudoUID: "1", sudoGID: "-1", expected: ids{1, 20}},
	} {
		assert.Equal(t, s.expected, ownerForNewItem(parent, s.setgid, s.sudoUID, s.sudoGID), s.name)
	}
}

func TestKeptIDs(t *testing.T) {
	for _, s := range []struct {
		name            string
		root, setuid    bool
		current, wanted ids
		uid, gid        int
		ok              bool
	}{
		{name: "same", current: ids{1, 2}, wanted: ids{1, 2}, uid: -1, gid: -1, ok: true},
		{name: "group", setuid: true, current: ids{1, 2}, wanted: ids{1, 3}, uid: -1, gid: 3, ok: true},
		{name: "another's file", current: ids{1, 2}, wanted: ids{4, 3}, uid: -1, gid: 3, ok: true},
		{name: "another's setuid file", setuid: true, current: ids{1, 2}, wanted: ids{4, 2}, uid: -1, gid: -1},
		{name: "root", root: true, setuid: true, current: ids{0, 0}, wanted: ids{4, 3}, uid: 4, gid: 3, ok: true},
	} {
		uid, gid, ok := keptIDs(s.root, s.setuid, s.current, s.wanted)
		assert.Equal(t, []any{s.uid, s.gid, s.ok}, []any{uid, gid, ok}, s.name)
	}
}

func TestMustBeWritable(t *testing.T) {
	assert.False(t, mustBeWritable(1, 1))
	assert.False(t, mustBeWritable(0, 1))
	assert.True(t, mustBeWritable(2, 1))
}
