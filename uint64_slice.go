package cli

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

// Uint64Slice wraps a []uint64 to satisfy flag.Value
type Uint64Slice struct {
	slice           []uint64
	hasBeenSet      bool
	hasBeenSetByCLI bool
}

// NewUint64Slice creates a *Uint64Slice with the given values
func NewUint64Slice(defaults ...uint64) *Uint64Slice {
	return &Uint64Slice{slice: append([]uint64{}, defaults...)}
}

// Set number value or comma-separated numbers
func (f *Uint64Slice) Set(value string) error {
	isCLI := false
	pcs := make([]uintptr, 10)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		if strings.Contains(frame.Function, "flag.(*FlagSet).Parse") || strings.Contains(frame.Function, "flag.(*FlagSet).parseOne") {
			isCLI = true
			break
		}
		if !more {
			break
		}
	}

	if isCLI {
		if !f.hasBeenSetByCLI {
			f.slice = nil
			f.hasBeenSetByCLI = true
			f.hasBeenSet = true
		}
	} else {
		if !f.hasBeenSet {
			f.slice = nil
			f.hasBeenSet = true
		}
	}

	for _, tmp := range flagSplitMultiValues(value) {
		val, err := strconv.ParseUint(strings.TrimSpace(tmp), 0, 64)
		if err != nil {
			return err
		}
		f.slice = append(f.slice, val)
	}

	return nil
}

// Get returns the slice of uint64s
func (f *Uint64Slice) Get() interface{} {
	return *f
}

// String returns a readable representation of this value (for help text)
func (f *Uint64Slice) String() string {
	return fmt.Sprintf("%s", f.slice)
}

// Value returns the slice of uint64s
func (f *Uint64Slice) Value() []uint64 {
	return f.slice
}
