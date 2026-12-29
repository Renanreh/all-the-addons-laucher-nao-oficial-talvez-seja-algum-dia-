package app

import (
	"github.com/liteldev/LeviLauncher/internal/mcservice"
	"golang.org/x/sys/windows"
)

// ataRaisePriority gives the running game a bit more CPU time than background
// programs. It reports whether a game process was found.
func ataRaisePriority() bool {
	found := false
	for _, p := range mcservice.ListMinecraftProcesses() {
		h, err := windows.OpenProcess(windows.PROCESS_SET_INFORMATION, false, uint32(p.Pid))
		if err != nil {
			continue
		}
		if windows.SetPriorityClass(h, windows.ABOVE_NORMAL_PRIORITY_CLASS) == nil {
			found = true
		}
		_ = windows.CloseHandle(h)
	}
	return found
}
