package errx

import (
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// Frame is one location in an error's trace.
type Frame struct {
	// Function is the package path-qualified function name,
	// such as "example.com/app/repo.(*Repo).Get".
	Function string

	// File is the path of the source file as recorded by the compiler:
	// a full path, or, in builds with -trimpath, a path that starts with
	// the module path (and version, for dependencies).
	File string

	// Line is the line number in File.
	Line int
}

// String returns the frame in short form, such as
// "repo.(*Repo).Get (repo.go:19)".
func (f Frame) String() string {
	fn := f.Function[strings.LastIndexByte(f.Function, '/')+1:]
	return fn + " (" + path.Base(f.File) + ":" + strconv.Itoa(f.Line) + ")"
}

// Trace returns the locations where the error was created and wrapped.
// The first frame is where the error was created, and each next frame is
// a later call to [Wrap] or [Newf]. It returns nil if there are no frames.
//
// The trace records only these calls, not full stack traces, so it stays
// small and cheap to capture. It leaves out the line where a
// package-level error is declared with New: a sentinel error's trace
// starts where it is wrapped, because that is where the failure happens. A frame that repeats
// the one before it, as in Wrap(Newf(...)), is shown once.
func (e *Error) Trace() []Frame {
	n := 0
	for x := e; x != nil; x = x.prev {
		n++
	}

	// Walk from the newest frame to the oldest, then reverse.
	frames := make([]Frame, 0, n)
	var pcs [1]uintptr
	for x := e; x != nil; x = x.prev {
		pcs[0] = x.pc
		if f, ok := frame(pcs[:]); ok {
			frames = append(frames, f)
		}
	}
	slices.Reverse(frames)
	frames = slices.Compact(frames)
	if len(frames) == 0 {
		return nil
	}
	return frames
}

// frame resolves the single pc in pcs. It reports false for a missing
// frame and for the initialization of package-level variables.
func frame(pcs []uintptr) (Frame, bool) {
	// Resolve each pc on its own: given a whole list, CallersFrames expands
	// inlined calls and would add frames that the trace never recorded.
	f, _ := runtime.CallersFrames(pcs).Next()
	if f.Function == "" || isVarInit(f.Function) {
		return Frame{}, false
	}
	return Frame{
		// The linker escapes dots in the last element of a package path,
		// so "example.com/yaml.v3" appears as "example.com/yaml%2ev3".
		Function: strings.ReplaceAll(f.Function, "%2e", "."),
		File:     f.File,
		Line:     f.Line,
	}, true
}

// isVarInit reports whether function initializes package-level variables.
// Go names it "<package path>.init". Explicit init functions are named
// "init.0", "init.1" and so on, and they are kept.
func isVarInit(function string) bool {
	short := function[strings.LastIndexByte(function, '/')+1:]
	_, name, _ := strings.Cut(short, ".")
	return name == "init"
}

// caller returns the program counter of the code that called the errx
// function that called caller, skipping skip more frames. It returns 0 if
// there is no such frame. The frame is resolved later, in Trace.
func caller(skip int) uintptr {
	var pcs [1]uintptr
	// Skip runtime.Callers, caller, and the errx function.
	runtime.Callers(3+min(max(skip, 0), maxSkip), pcs[:])
	return pcs[0]
}
