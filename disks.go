package main

type DiskInfo struct {
	Path        string  `json:"path"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"usedPercent"`
}

// newDiskInfo derives Used from Total - Free rather than the volume's own used
// count: on APFS, "/" is a sealed system snapshot whose used count excludes
// user data, while free space is shared across the whole container.
func newDiskInfo(path string, total, free uint64) DiskInfo {
	d := DiskInfo{Path: path, Total: total, Free: free}
	if total > free {
		d.Used = total - free
	}
	if total > 0 {
		d.UsedPercent = float64(d.Used) / float64(total) * 100
	}
	return d
}
