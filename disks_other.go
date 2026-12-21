//go:build !darwin && !windows

package main

import "github.com/shirou/gopsutil/v4/disk"

// localDisks relies on gopsutil's all=false filter, which on Linux keeps only
// device-backed filesystems.
func localDisks() ([]DiskInfo, error) {
	parts, err := disk.Partitions(false)
	if err != nil {
		return nil, err
	}
	var disks []DiskInfo
	for _, p := range parts {
		u, err := disk.Usage(p.Mountpoint)
		if err != nil {
			continue
		}
		disks = append(disks, newDiskInfo(p.Mountpoint, u.Total, u.Free))
	}
	return disks, nil
}
