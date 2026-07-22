package cli

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

// UintSlice wraps a []uint to satisfy flag.Value
type UintSlice struct {
	slice           []uint
	hasBeenSet      bool
	hasBeenSetByCLI bool
}

// NewUintSlice creates a *UintSlice with the given values
func NewUintSlice(defaults ...uint) *UintSlice {
	return &UintSlice{slice: append([]uint{}, defaults...)}
}

// Set number value or comma-separated numbers
func (f *UintSlice) Set(value string) error {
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
		f.slice = append(f.slice, uint(val))
	}

	return nil
}

// Get returns the slice of uints
func (f *UintSlice) Get() interface{} {
	return *f
}

// String returns a readable representation of this value (for help text)
func (f *UintSlice) String() string {
	return fmt.Sprintf("%s", f.slice)
}

// Value returns the slice of uints
func (f *UintSlice) Value() []uint {
	return f.slice
}
