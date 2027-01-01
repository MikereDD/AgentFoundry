package platform

import (
	"encoding/binary"
	"fmt"
)

const (
	linuxATNull   = 0
	linuxATClktck = 17
)

// parseLinuxClockTicks extracts AT_CLKTCK from a native
// Linux auxiliary vector without invoking external utilities.
func parseLinuxClockTicks(
	data []byte,
	wordSize int,
	order binary.ByteOrder,
) (uint64, error) {
	if wordSize != 4 && wordSize != 8 {
		return 0, fmt.Errorf("unsupported auxiliary vector word size")
	}

	if order == nil {
		return 0, fmt.Errorf("missing auxiliary vector byte order")
	}

	entrySize := wordSize * 2

	if len(data) == 0 || len(data)%entrySize != 0 {
		return 0, fmt.Errorf("invalid auxiliary vector length")
	}

	readWord := func(data []byte) uint64 {
		if wordSize == 4 {
			return uint64(order.Uint32(data))
		}
		return order.Uint64(data)
	}

	var ticks uint64
	found := false

	for offset := 0; offset < len(data); offset += entrySize {
		tag := readWord(data[offset : offset+wordSize])
		value := readWord(data[offset+wordSize : offset+entrySize])

		switch tag {
		case linuxATNull:
			if value != 0 {
				return 0, fmt.Errorf("invalid auxiliary vector terminator")
			}
			if !found {
				return 0, fmt.Errorf("AT_CLKTCK unavailable")
			}
			return ticks, nil

		case linuxATClktck:
			if found {
				return 0, fmt.Errorf("duplicate AT_CLKTCK entry")
			}
			if value == 0 {
				return 0, fmt.Errorf("invalid zero clock frequency")
			}

			ticks = value
			found = true
		}
	}

	return 0, fmt.Errorf("missing auxiliary vector terminator")
}
