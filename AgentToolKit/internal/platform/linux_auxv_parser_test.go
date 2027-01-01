package platform

import (
	"encoding/binary"
	"testing"
)

func linuxAuxvFixture(
	wordSize int,
	order binary.ByteOrder,
	entries ...[2]uint64,
) []byte {
	data := make([]byte, len(entries)*wordSize*2)

	offset := 0

	for _, entry := range entries {
		for _, value := range entry {
			if wordSize == 4 {
				order.PutUint32(data[offset:], uint32(value))
			} else {
				order.PutUint64(data[offset:], value)
			}
			offset += wordSize
		}
	}

	return data
}

func TestParseLinuxClockTicks(t *testing.T) {
	le := binary.LittleEndian
	be := binary.BigEndian

	valid := []struct {
		name  string
		width int
		order binary.ByteOrder
		ticks uint64
	}{
		{"64bit_little_endian", 8, le, 100},
		{"64bit_big_endian", 8, be, 250},
		{"32bit_little_endian", 4, le, 100},
		{"32bit_big_endian", 4, be, 1000},
		{"nonstandard_frequency", 8, le, 123},
		{"maximum_32bit_frequency", 4, le, 4294967295},
		{"maximum_64bit_frequency", 8, le, ^uint64(0)},
	}

	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			data := linuxAuxvFixture(
				tc.width,
				tc.order,
				[2]uint64{6, 4096},
				[2]uint64{17, tc.ticks},
				[2]uint64{33, 123456},
				[2]uint64{0, 0},
			)

			got, err := parseLinuxClockTicks(
				data, tc.width, tc.order,
			)

			if err != nil {
				t.Fatal(err)
			}

			if got != tc.ticks {
				t.Fatalf("got %d; want %d", got, tc.ticks)
			}
		})
	}

	fixture := func(entries ...[2]uint64) []byte {
		return linuxAuxvFixture(8, le, entries...)
	}

	good := fixture(
		[2]uint64{17, 100},
		[2]uint64{0, 0},
	)

	invalid := []struct {
		name  string
		data  []byte
		width int
		order binary.ByteOrder
	}{
		{"empty_vector", nil, 8, le},
		{"unsupported_word_size", good, 2, le},
		{"missing_byte_order", good, 8, nil},
		{"truncated_entry", good[:len(good)-1], 8, le},
		{
			"missing_clock_frequency",
			fixture([2]uint64{6, 4096}, [2]uint64{0, 0}),
			8, le,
		},
		{
			"zero_clock_frequency",
			fixture([2]uint64{17, 0}, [2]uint64{0, 0}),
			8, le,
		},
		{
			"duplicate_clock_frequency",
			fixture(
				[2]uint64{17, 100},
				[2]uint64{17, 100},
				[2]uint64{0, 0},
			),
			8, le,
		},
		{
			"conflicting_clock_frequency",
			fixture(
				[2]uint64{17, 100},
				[2]uint64{17, 250},
				[2]uint64{0, 0},
			),
			8, le,
		},
		{
			"missing_terminator",
			fixture([2]uint64{17, 100}),
			8, le,
		},
		{
			"invalid_terminator",
			fixture([2]uint64{17, 100}, [2]uint64{0, 1}),
			8, le,
		},
		{
			"frequency_after_terminator",
			fixture([2]uint64{0, 0}, [2]uint64{17, 100}),
			8, le,
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseLinuxClockTicks(
				tc.data, tc.width, tc.order,
			)

			if err == nil {
				t.Fatal("expected parser failure")
			}

			if got != 0 {
				t.Fatalf("unexpected partial result: %d", got)
			}
		})
	}
}
