package platform

import (
	"fmt"
	"strconv"
	"strings"
)

// linuxProcessStat contains the process identity and timing
// fields required from Linux procfs stat records.
type linuxProcessStat struct {
	PID        int
	Name       string
	ParentPID  int
	StartTicks uint64
}

func parseLinuxProcessStat(data []byte) (linuxProcessStat, error) {
	var result linuxProcessStat

	record := string(data)

	open := strings.Index(record, " (")
	close := strings.LastIndex(record, ") ")

	if open <= 0 || close < open+2 {
		return result, fmt.Errorf("invalid process stat delimiters")
	}

	pid, err := strconv.Atoi(record[:open])
	if err != nil || pid <= 0 {
		return result, fmt.Errorf("invalid process stat PID")
	}

	name := record[open+2 : close]
	fields := strings.Fields(record[close+2:])

	// The suffix begins at field 3 (state).
	// Parent PID is field 4; start time is field 22.
	if len(fields) < 20 {
		return result, fmt.Errorf("incomplete process stat record")
	}

	if len(fields[0]) != 1 {
		return result, fmt.Errorf("invalid process state field")
	}

	parent, err := strconv.Atoi(fields[1])
	if err != nil || parent < 0 {
		return result, fmt.Errorf("invalid process parent PID")
	}

	start, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil {
		return result, fmt.Errorf("invalid process start ticks: %w", err)
	}

	return linuxProcessStat{
		PID:        pid,
		Name:       name,
		ParentPID:  parent,
		StartTicks: start,
	}, nil
}
