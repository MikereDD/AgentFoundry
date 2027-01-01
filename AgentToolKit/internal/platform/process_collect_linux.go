package platform

import (
	"errors"
	"fmt"
)

// LinuxProcessCollector implements ProcessCollector
// using read-only Linux procfs observations.
type LinuxProcessCollector struct{}

var _ ProcessCollector = LinuxProcessCollector{}

func (LinuxProcessCollector) CollectProcess(pid int) (ProcessInfo, error) {
	return collectLinuxProcessWithOps(pid, nativeLinuxProcessOps())
}

func collectLinuxProcessWithOps(
	pid int,
	ops linuxProcessOps,
) (result ProcessInfo, resultErr error) {
	unknown := ProcessInfo{
		PID:        pid,
		ObservedAt: ops.now().UTC(),
	}

	if pid <= 0 || uint64(pid) > uint64(2147483647) {
		return unknown, fmt.Errorf("invalid Linux process PID: %d", pid)
	}

	root, err := ops.openRoot(fmt.Sprintf("/proc/%d", pid))
	if err != nil {
		return unknown, fmt.Errorf("open process directory: %w", err)
	}

	defer func() {
		if err := root.Close(); err != nil {
			resultErr = errors.Join(
				resultErr,
				fmt.Errorf("close process directory: %w", err),
			)
		}
	}()

	readStat := func() (linuxProcessStat, error) {
		data, err := root.ReadFile("stat")
		if err != nil {
			return linuxProcessStat{}, fmt.Errorf("read process stat: %w", err)
		}

		stat, err := parseLinuxProcessStat(data)
		if err != nil {
			return linuxProcessStat{}, fmt.Errorf("parse process stat: %w", err)
		}

		if stat.PID != pid {
			return linuxProcessStat{}, fmt.Errorf(
				"process PID mismatch: requested %d, observed %d",
				pid, stat.PID,
			)
		}

		return stat, nil
	}

	initial, err := readStat()
	if err != nil {
		return unknown, err
	}

	timing, timingErr := collectLinuxTiming(initial.StartTicks, ops)

	final, err := readStat()
	if err != nil {
		return unknown, errors.Join(timingErr, err)
	}

	if final.StartTicks != initial.StartTicks {
		return unknown, errors.Join(
			timingErr,
			fmt.Errorf("process start ticks changed during collection"),
		)
	}

	observedAt := ops.now().UTC()

	exists := true
	parent := final.ParentPID

	info := ProcessInfo{
		PID:        pid,
		ObservedAt: observedAt,
		Exists:     &exists,
		ParentPID:  &parent,
	}

	if final.Name != "" {
		name := final.Name
		info.Name = &name
	}

	info, nameErr := RepresentProcessName(info)

	if timingErr != nil {
		return info, errors.Join(nameErr, timingErr)
	}

	if timing.StartedAt.After(observedAt) {
		return info, errors.Join(nameErr, fmt.Errorf(
			"derived process creation timestamp exceeds observation time",
		))
	}

	info.StartedAt = &timing.StartedAt
	info.ElapsedMS = &timing.ElapsedMS

	return info, nameErr
}

func collectLinuxTiming(
	startTicks uint64,
	ops linuxProcessOps,
) (linuxProcessTiming, error) {
	var unknown linuxProcessTiming

	auxv, err := ops.readFile("/proc/self/auxv")
	if err != nil {
		return unknown, fmt.Errorf("read auxiliary vector: %w", err)
	}

	frequency, err := parseLinuxClockTicks(
		auxv, ops.wordSize, ops.byteOrder,
	)
	if err != nil {
		return unknown, fmt.Errorf("parse clock frequency: %w", err)
	}

	stat, err := ops.readFile("/proc/stat")
	if err != nil {
		return unknown, fmt.Errorf("read system stat: %w", err)
	}

	bootTime, err := parseLinuxBootTime(stat)
	if err != nil {
		return unknown, fmt.Errorf("parse boot timestamp: %w", err)
	}

	uptime, err := ops.readFile("/proc/uptime")
	if err != nil {
		return unknown, fmt.Errorf("read system uptime: %w", err)
	}

	uptimeNS, err := parseLinuxUptime(uptime)
	if err != nil {
		return unknown, fmt.Errorf("parse system uptime: %w", err)
	}

	return deriveLinuxProcessTiming(
		bootTime,
		startTicks,
		frequency,
		uptimeNS,
	)
}
