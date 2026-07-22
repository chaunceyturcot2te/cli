package cli

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

// Int64Slice wraps a []int64 to satisfy flag.Value
type Int64Slice struct {
	slice           []int64
	hasBeenSet      bool
	hasBeenSetByCLI bool
}

// NewInt64Slice creates a *Int64Slice with the given values
func NewInt64Slice(defaults ...int64) *Int64Slice {
	return &Int64Slice{slice: append([]int64{}, defaults...)}
}

// Set number value or comma-separated numbers
func (f *Int64Slice) Set(value string) error {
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
		val, err := strconv.ParseInt(strings.TrimSpace(tmp), 0, 64)
		if err != nil {
			return err
		}
		f.slice = append(f.slice, val)
	}

	return nil
}

// Get returns the slice of int64s
func (f *Int64Slice) Get() interface{} {
	return *f
}

// String returns a readable representation of this value (for help text)
func (f *Int64Slice) String() string {
	return fmt.Sprintf("%s", f.slice)
}

// Value returns the slice of int64s
func (f *Int64Slice) Value() []int64 {
	return f.slice
}
