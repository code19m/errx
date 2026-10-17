package errx_test

import (
	"errors"
	"io"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/code19m/errx"
)

// loc returns the location of its caller. Call it in the same statement as
// the errx call it describes, so both are on the same line.
func loc() errx.Frame {
	pc, file, line, _ := runtime.Caller(1)
	return errx.Frame{Function: runtime.FuncForPC(pc).Name(), File: file, Line: line}
}

// traceOf returns the trace of the first *errx.Error in err's chain.
func traceOf(t *testing.T, err error) []errx.Frame {
	t.Helper()
	var e *errx.Error
	if !errors.As(err, &e) {
		t.Fatalf("errors.As(%T, *errx.Error) = false", err)
	}
	return e.Trace()
}

func checkTrace(t *testing.T, err error, want ...errx.Frame) {
	t.Helper()
	if got := traceOf(t, err); !slices.Equal(got, want) {
		t.Errorf("Trace() =\n%v\nwant\n%v", got, want)
	}
}

func origin() ([]errx.Frame, error) {
	return []errx.Frame{loc()}, errx.New("boom")
}

func middle() ([]errx.Frame, error) {
	frames, err := origin()
	return append(frames, loc()), errx.Wrap(err)
}

func outer() ([]errx.Frame, error) {
	frames, err := middle()
	return append(frames, loc()), errx.Newf("outer: %w", err)
}

func TestTrace(t *testing.T) {
	want, err := outer()
	checkTrace(t, err, want...)
}

// The compiler inlines inlinedNew into inlinedWrap (see go test -gcflags=-m).
// Both frames must still have their own names.
func inlinedNew() error  { return errx.New("boom") }
func inlinedWrap() error { return errx.Wrap(inlinedNew()) }

func TestTraceInlined(t *testing.T) {
	got := traceOf(t, inlinedWrap())
	want := []string{"errx_test.inlinedNew", "errx_test.inlinedWrap"}
	if len(got) != len(want) {
		t.Fatalf("Trace() = %v, want %d frames", got, len(want))
	}
	for i, f := range got {
		if !strings.HasSuffix(f.Function, want[i]) {
			t.Errorf("frame %d function = %q, want suffix %q", i, f.Function, want[i])
		}
	}
}

var errFromInit error

func init() { errFromInit = errx.New("from init") }

func TestTraceInit(t *testing.T) {
	t.Run("package-level declaration is left out", func(t *testing.T) {
		if got := traceOf(t, errSentinel); got != nil {
			t.Errorf("sentinel Trace() = %v, want nil", got)
		}
		err, at := errx.Wrap(errSentinel), loc()
		checkTrace(t, err, at)
	})

	t.Run("init function is kept", func(t *testing.T) {
		got := traceOf(t, errFromInit)
		if len(got) != 1 || !strings.HasPrefix(got[0].Function, "github.com/code19m/errx_test.init.") {
			t.Errorf("Trace() = %v, want the init function frame", got)
		}
	})
}

func TestTraceRepeatedFrame(t *testing.T) {
	err, at := errx.Wrap(errx.Newf("read: %w", io.EOF), errx.WithKind(errx.KindUnavailable)), loc()
	checkTrace(t, err, at)
}

// TestTraceBranches checks that wrapping one error twice gives two
// independent traces.
func TestTraceBranches(t *testing.T) {
	base, atBase := errx.New("boom"), loc()
	a, atA := errx.Wrap(base), loc()
	b, atB := errx.Wrap(base), loc()

	checkTrace(t, a, atBase, atA)
	checkTrace(t, b, atBase, atB)
	checkTrace(t, base, atBase)
}

// Helpers as users write them around errx.

func newHelper() error { return errx.New("boom", errx.WithCallerSkip(1)) }

func wrapHelper(err error) error { return errx.Wrap(err, errx.WithCallerSkip(1)) }

func innerHelper(err error, opts ...errx.Option) error {
	return errx.Wrap(err, append(opts, errx.WithCallerSkip(1))...)
}

func outerHelper(err error) error { return innerHelper(err, errx.WithCallerSkip(1)) }

func TestCallerSkip(t *testing.T) {
	err, at1 := newHelper(), loc()
	err, at2 := wrapHelper(err), loc()
	err, at3 := outerHelper(err), loc()
	checkTrace(t, err, at1, at2, at3)

	t.Run("negative total counts as zero", func(t *testing.T) {
		err, at := errx.New("boom", errx.WithCallerSkip(1), errx.WithCallerSkip(-3)), loc()
		checkTrace(t, err, at)
	})

	t.Run("beyond the stack", func(t *testing.T) {
		for _, skips := range [][]int{{1000}, {math.MaxInt}, {math.MaxInt - 2}, {math.MaxInt, math.MaxInt}} {
			var opts []errx.Option
			for _, n := range skips {
				opts = append(opts, errx.WithCallerSkip(n))
			}
			if got := traceOf(t, errx.New("boom", opts...)); got != nil {
				t.Errorf("skips %v: Trace() = %v, want nil", skips, got)
			}
		}
	})
}

func TestFrameString(t *testing.T) {
	f := errx.Frame{
		Function: "example.com/app/user.(*Repo).Get",
		File:     "/src/app/user/repo.go",
		Line:     42,
	}
	if got, want := f.String(), "user.(*Repo).Get (repo.go:42)"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
