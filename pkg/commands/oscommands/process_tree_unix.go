//go:build !windows

package oscommands

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// listProcesses returns every process that ps shows. The start time is ps's
// lstart, which has a resolution of a second.
func listProcesses() ([]processEntry, error) {
	out, err := exec.Command("ps", "-Ao", "pid=,ppid=,lstart=").Output()
	if err != nil {
		return nil, err
	}

	var procs []processEntry
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		pid, pidErr := strconv.Atoi(fields[0])
		ppid, ppidErr := strconv.Atoi(fields[1])
		if pidErr != nil || ppidErr != nil {
			continue
		}
		procs = append(procs, processEntry{pid: pid, ppid: ppid, start: strings.Join(fields[2:], " ")})
	}
	return procs, nil
}

func signalPid(pid int, sig syscall.Signal) error {
	return syscall.Kill(pid, sig)
}

// signalProcess uses the process handle, which is safe against pid reuse.
func signalProcess(proc *os.Process, sig syscall.Signal) error {
	return proc.Signal(sig)
}
