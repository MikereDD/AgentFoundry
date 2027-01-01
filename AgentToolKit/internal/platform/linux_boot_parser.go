package platform

import (
	"fmt"
	"strconv"
	"strings"
)

// parseLinuxBootTime extracts the kernel-reported boot
// timestamp in whole Unix seconds from /proc/stat.
func parseLinuxBootTime(data []byte) (int64, error) {
	var bootTime int64
	found := false

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)

		if len(fields) == 0 || fields[0] != "btime" {
			continue
		}

		if found {
			return 0, fmt.Errorf("duplicate btime record")
		}

		if len(fields) != 2 {
			return 0, fmt.Errorf("invalid btime field count")
		}

		for _, c := range fields[1] {
			if c < '0' || c > '9' {
				return 0, fmt.Errorf("invalid btime value")
			}
		}

		value, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid btime timestamp: %w", err)
		}

		bootTime = value
		found = true
	}

	if !found {
		return 0, fmt.Errorf("btime record unavailable")
	}

	return bootTime, nil
}
