package oscommands

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/samber/lo"
)

// Fork: the processes that a stopped command leaves behind.

// processEntry is one process: its pid, its parent's pid, its start time
// as the platform prints it, which tells a process from another that reused
// its pid, and its executable name.
type processEntry struct {
	pid   int
	ppid  int
	start string
	name  string
}

// GitProcessRunning reports whether a process named git or git.exe runs. An
// error means the processes could not be listed, so nothing is known.
func GitProcessRunning() (bool, error) {
	procs, err := listProcesses()
	if err != nil {
		return false, err
	}
	return lo.ContainsBy(procs, func(proc processEntry) bool {
		name := strings.ToLower(path.Base(filepath.ToSlash(proc.name)))
		return name == "git" || name == "git.exe"
	}), nil
}

// descendantsOf returns the processes below root, found by following parent
// ids through procs.
func descendantsOf(root int, procs []processEntry) []processEntry {
	children := map[int][]processEntry{}
	for _, proc := range procs {
		children[proc.ppid] = append(children[proc.ppid], proc)
	}

	var found []processEntry
	seen := map[int]bool{root: true}
	queue := []int{root}
	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]
		for _, child := range children[parent] {
			if !seen[child.pid] {
				seen[child.pid] = true
				found = append(found, child)
				queue = append(queue, child.pid)
			}
		}
	}
	return found
}
