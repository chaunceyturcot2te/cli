package cli

import (
	"flag"
	"fmt"
	"runtime"
	"strings"
)

// StringSlice wraps a []string to satisfy flag.Value
type StringSlice struct {
	slice           []string
	hasBeenSet      bool
	hasBeenSetByCLI bool
}

// NewStringSlice creates a *StringSlice with the given values
func NewStringSlice(defaults ...string) *StringSlice {
	return &StringSlice{slice: append([]string{}, defaults...)}
}

// Set appends the value to the slice of strings.
func (f *StringSlice) Set(value string) error {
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

	for _, val := range flagSplitMultiValues(value) {
		f.slice = append(f.slice, val)
	}

	return nil
}

// Get returns the slice of strings
func (f *StringSlice) Get() interface{} {
	return *f
}

// String returns a readable representation of this value (for help text)
func (f *StringSlice) String() string {
	return fmt.Sprintf("%s", f.slice)
}

// Value returns the slice of strings
func (f *StringSlice) Value() []string {
	return f.slice
}
