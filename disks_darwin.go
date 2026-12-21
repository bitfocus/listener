package main

import (
	"strings"

	"golang.org/x/sys/unix"
)

// localDisks lists "/" and user-visible local volumes under /Volumes.
// Use cached mount metadata to avoid polling network shares during enumeration.
func localDisks() ([]DiskInfo, error) {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil {
		return nil, err
	}
	fs := make([]unix.Statfs_t, n)
	n, err = unix.Getfsstat(fs, unix.MNT_NOWAIT)
	if err != nil {
		return nil, err
	}

	var disks []DiskInfo
	for _, st := range fs[:n] {
		if st.Flags&unix.MNT_LOCAL == 0 || st.Flags&unix.MNT_DONTBROWSE != 0 {
			continue
		}
		path := unix.ByteSliceToString(st.Mntonname[:])
		if path != "/" && !strings.HasPrefix(path, "/Volumes/") {
			continue
		}
		// Refresh usage only for local mounts. A volume may have been ejected
		// since enumeration, leaving its mount point on another filesystem.
		var current unix.Statfs_t
		if err := unix.Statfs(path, &current); err != nil || current.Fsid != st.Fsid {
			continue
		}
		bsize := uint64(current.Bsize)
		disks = append(disks, newDiskInfo(path, current.Blocks*bsize, current.Bavail*bsize))
	}
	return disks, nil
}
