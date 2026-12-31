package oscommands

import (
	"os"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows has no polite signal, so every stop terminates the processes at
// once; the later SIGKILL pass finds nothing left to do.

// listProcesses returns every process, with its creation time. A parent that
// was created after its child is a stale id, from a parent that has exited,
// so the child is reported as having no parent.
func listProcesses() ([]processEntry, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = windows.CloseHandle(snap) }()

	var procs []processEntry
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err := windows.Process32First(snap, &entry); err == nil; err = windows.Process32Next(snap, &entry) {
		procs = append(procs, processEntry{
			pid:  int(entry.ProcessID),
			ppid: int(entry.ParentProcessID),
			name: windows.UTF16ToString(entry.ExeFile[:]),
		})
	}

	created := map[int]int64{}
	for i := range procs {
		if start, ok := creationTime(procs[i].pid); ok {
			created[procs[i].pid] = start
			procs[i].start = strconv.FormatInt(start, 10)
		}
	}
	for i := range procs {
		parentStart, parentFound := created[procs[i].ppid]
		childStart, childFound := created[procs[i].pid]
		if parentFound && childFound && parentStart > childStart {
			procs[i].ppid = 0
		}
	}
	return procs, nil
}

// creationTime returns the creation time of a process, in 100-nanosecond
// intervals since 1601, or false if the process cannot be opened.
func creationTime(pid int) (int64, bool) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return 0, false
	}
	defer func() { _ = windows.CloseHandle(handle) }()

	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user); err != nil {
		return 0, false
	}
	return creation.Nanoseconds(), true
}

func signalPid(pid int, _ syscall.Signal) error {
	handle, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(handle) }()

	return windows.TerminateProcess(handle, 1)
}

func signalProcess(proc *os.Process, _ syscall.Signal) error {
	return proc.Kill()
}
