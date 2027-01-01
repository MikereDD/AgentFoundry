package platform

import (
	"errors"
	"unicode/utf8"
)

// ErrProcessNameRepresentation identifies name-only representation loss.
// Other process observations remain usable independently of the name.
var ErrProcessNameRepresentation = errors.New("process name cannot be represented as UTF-8")

// RepresentProcessName validates source bytes before text or JSON conversion.
// It returns a shallow copy with only an unrepresentable name unavailable;
// valid strings, including literal U+FFFD, are preserved without normalization.
func RepresentProcessName(info ProcessInfo) (ProcessInfo, error) {
	if info.Name != nil && !utf8.ValidString(*info.Name) {
		info.Name = nil
		return info, ErrProcessNameRepresentation
	}
	return info, nil
}
