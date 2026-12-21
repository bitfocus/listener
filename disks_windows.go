package main

import (
	"golang.org/x/sys/windows"
)

// localDisks lists fixed and removable drive letters. Mapped network drives
// are skipped before any volume call, so a dead share can't block.
func localDisks() ([]DiskInfo, error) {
	buf := make([]uint16, 256)
	n, err := windows.GetLogicalDriveStrings(uint32(len(buf)), &buf[0])
	if err != nil {
		return nil, err
	}

	var disks []DiskInfo
	// The buffer holds NUL-terminated roots ("C:\", "D:\", …); 26 letters fit.
	start := 0
	for i := 0; i < int(n) && i < len(buf); i++ {
		if buf[i] != 0 {
			continue
		}
		s := start
		start = i + 1
		if i == s {
			continue
		}
		root := buf[s:i]
		rootPtr := &buf[s]
		switch windows.GetDriveType(rootPtr) {
		case windows.DRIVE_FIXED, windows.DRIVE_REMOVABLE:
		default:
			continue
		}
		var freeToCaller, total, totalFree uint64
		// Fails for removable drives with no media; skip those.
		if err := windows.GetDiskFreeSpaceEx(rootPtr, &freeToCaller, &total, &totalFree); err != nil {
			continue
		}
		disks = append(disks, newDiskInfo(windows.UTF16ToString(root), total, freeToCaller))
	}
	return disks, nil
}
