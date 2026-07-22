package cli

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

// IntSlice wraps a []int to satisfy flag.Value
type IntSlice struct {
	slice           []int
	hasBeenSet      bool
	hasBeenSetByCLI bool
}

// NewIntSlice creates a *IntSlice with the given values
func NewIntSlice(defaults ...int) *IntSlice {
	return &IntSlice{slice: append([]int{}, defaults...)}
}

// Set number value or comma-separated numbers
func (f *IntSlice) Set(value string) error {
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
		val, err := strconv.Atoi(strings.TrimSpace(tmp))
		if err != nil {
			return err
		}
		f.slice = append(f.slice, val)
	}

	return nil
}

// Get returns the slice of ints
func (f *IntSlice) Get() interface{} {
	return *f
}

// String returns a readable representation of this value (for help text)
func (f *IntSlice) String() string {
	return fmt.Sprintf("%s", f.slice)
}

// Value returns the slice of ints
func (f *IntSlice) Value() []int {
	return f.slice
}
