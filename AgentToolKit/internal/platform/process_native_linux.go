package platform

import (
	"encoding/binary"
	"os"
	"strconv"
	"time"
)

// linuxProcessRoot represents a retained process directory.
type linuxProcessRoot interface {
	ReadFile(name string) ([]byte, error)
	Close() error
}

// linuxProcessOps isolates native operations for deterministic
// qualification without mutable global state.
type linuxProcessOps struct {
	openRoot  func(string) (linuxProcessRoot, error)
	readFile  func(string) ([]byte, error)
	now       func() time.Time
	wordSize  int
	byteOrder binary.ByteOrder
}

func nativeLinuxProcessOps() linuxProcessOps {
	return linuxProcessOps{
		openRoot: func(path string) (linuxProcessRoot, error) {
			return os.OpenRoot(path)
		},
		readFile:  os.ReadFile,
		now:       time.Now,
		wordSize:  strconv.IntSize / 8,
		byteOrder: binary.NativeEndian,
	}
}
