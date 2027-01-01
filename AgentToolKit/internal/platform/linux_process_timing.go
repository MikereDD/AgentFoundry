package platform

import (
	"fmt"
	"math/bits"
	"time"
)

// linuxProcessTiming contains derived timing observations.
// Its precision is limited by the underlying procfs inputs.
type linuxProcessTiming struct {
	StartedAt time.Time
	ElapsedMS int64
}

// deriveLinuxProcessTiming converts boot-relative process
// start ticks into a UTC timestamp and elapsed milliseconds.
//
// Elapsed time is derived from uptime, not the wall clock.
func deriveLinuxProcessTiming(
	bootTime int64,
	startTicks uint64,
	clockTicks uint64,
	uptimeNS uint64,
) (linuxProcessTiming, error) {
	var result linuxProcessTiming

	if clockTicks == 0 {
		return result, fmt.Errorf("invalid zero clock frequency")
	}

	if bootTime < 0 {
		return result, fmt.Errorf("invalid negative boot timestamp")
	}

	seconds := startTicks / clockTicks
	remainder := startTicks % clockTicks

	// Use a full-width intermediate to prevent overflow
	// when converting fractional ticks into nanoseconds.
	hi, lo := bits.Mul64(
		remainder,
		linuxNanosecondsPerSecond,
	)

	fractionNS, _ := bits.Div64(hi, lo, clockTicks)

	maximum := ^uint64(0)

	if seconds > (maximum-fractionNS)/linuxNanosecondsPerSecond {
		return result, fmt.Errorf("process start offset overflow")
	}

	startNS := seconds*linuxNanosecondsPerSecond + fractionNS

	if startNS > uptimeNS {
		return result, fmt.Errorf("process start exceeds observed uptime")
	}

	// Restrict the timestamp to the range supported by
	// time.Time JSON serialization.
	const maximumUnixSeconds int64 = 253402300799

	if bootTime > maximumUnixSeconds ||
		seconds > uint64(maximumUnixSeconds-bootTime) {
		return result, fmt.Errorf("process timestamp outside supported range")
	}

	startedAt := time.Unix(
		bootTime+int64(seconds),
		int64(fractionNS),
	).UTC()

	elapsedNS := uptimeNS - startNS
	elapsedMS := int64(elapsedNS / 1000000)

	return linuxProcessTiming{
		StartedAt: startedAt,
		ElapsedMS: elapsedMS,
	}, nil
}
