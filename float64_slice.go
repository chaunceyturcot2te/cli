package cli

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

// Float64Slice wraps a []float64 to satisfy flag.Value
type Float64Slice struct {
	slice           []float64
	hasBeenSet      bool
	hasBeenSetByCLI bool
}

// NewFloat64Slice creates a *Float64Slice with the given values
func NewFloat64Slice(defaults ...float64) *Float64Slice {
	return &Float64Slice{slice: append([]float64{}, defaults...)}
}

// Set number value or comma-separated numbers
func (f *Float64Slice) Set(value string) error {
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
		val, err := strconv.ParseFloat(strings.TrimSpace(tmp), 64)
		if err != nil {
			return err
		}
		f.slice = append(f.slice, val)
	}

	return nil
}

// Get returns the slice of float64s
func (f *Float64Slice) Get() interface{} {
	return *f
}

// String returns a readable representation of this value (for help text)
func (f *Float64Slice) String() string {
	return fmt.Sprintf("%s", f.slice)
}

// Value returns the slice of float64s
func (f *Float64Slice) Value() []float64 {
	return f.slice
}
