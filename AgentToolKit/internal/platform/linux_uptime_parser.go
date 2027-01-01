package platform

import (
	"fmt"
	"strconv"
	"strings"
)

const linuxNanosecondsPerSecond uint64 = 1000000000

// parseLinuxUptime extracts boot-relative uptime from
// /proc/uptime using exact integer nanosecond arithmetic.
// The second field is aggregate CPU idle time, not uptime.
func parseLinuxUptime(data []byte) (uint64, error) {
	fields := strings.Fields(string(data))

	if len(fields) != 2 {
		return 0, fmt.Errorf("invalid uptime field count")
	}

	parts := strings.Split(fields[0], ".")

	if len(parts) > 2 || parts[0] == "" {
		return 0, fmt.Errorf("invalid uptime decimal format")
	}

	isDigits := func(value string) bool {
		if value == "" {
			return false
		}

		for _, c := range value {
			if c < '0' || c > '9' {
				return false
			}
		}

		return true
	}

	if !isDigits(parts[0]) {
		return 0, fmt.Errorf("invalid uptime seconds")
	}

	seconds, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid uptime seconds: %w", err)
	}

	var fraction uint64

	if len(parts) == 2 {
		if !isDigits(parts[1]) || len(parts[1]) > 9 {
			return 0, fmt.Errorf("invalid uptime fractional seconds")
		}

		padded := parts[1] + strings.Repeat(
			"0", 9-len(parts[1]),
		)

		fraction, err = strconv.ParseUint(padded, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid uptime fraction: %w", err)
		}
	}

	maximum := ^uint64(0)

	if seconds > (maximum-fraction)/linuxNanosecondsPerSecond {
		return 0, fmt.Errorf("uptime nanosecond overflow")
	}

	return seconds*linuxNanosecondsPerSecond + fraction, nil
}
