package errx_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"testing"

	"github.com/code19m/errx"
)

var errSentinel = errx.New("sentinel",
	errx.WithCode("SENTINEL"),
	errx.WithKind(errx.KindNotFound),
	errx.WithFieldErrors(errx.FieldErrors{"id": {"unknown"}}),
	errx.WithDetails(errx.Details{"table": "users"}),
)

// want describes the expected properties of an *errx.Error.
type want struct {
	msg     string
	code    string
	kind    errx.Kind
	fields  errx.FieldErrors
	details errx.Details
}

// sentinelWant is what errSentinel and errors that inherit from it have.
var sentinelWant = want{
	msg:     "sentinel",
	code:    "SENTINEL",
	kind:    errx.KindNotFound,
	fields:  errx.FieldErrors{"id": {"unknown"}},
	details: errx.Details{"table": "users"},
}

func check(t *testing.T, err error, w want) {
	t.Helper()
	var e *errx.Error
	if !errors.As(err, &e) {
		t.Fatalf("errors.As(%T, *errx.Error) = false", err)
	}
	if got := e.Error(); got != w.msg {
		t.Errorf("Error() = %q, want %q", got, w.msg)
	}
	if got := e.Code(); got != w.code {
		t.Errorf("Code() = %q, want %q", got, w.code)
	}
	if got := e.Kind(); got != w.kind {
		t.Errorf("Kind() = %v, want %v", got, w.kind)
	}
	if got := e.FieldErrors(); !maps.EqualFunc(got, w.fields, slices.Equal) {
		t.Errorf("FieldErrors() = %v, want %v", got, w.fields)
	}
	if got := e.Details(); !maps.Equal(got, w.details) {
		t.Errorf("Details() = %v, want %v", got, w.details)
	}
}

func TestNew(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		err := errx.New("boom")
		check(t, err, want{msg: "boom", kind: errx.KindInternal})
		if errors.Unwrap(err) != nil {
			t.Errorf("Unwrap() = %v, want nil", errors.Unwrap(err))
		}
	})

	t.Run("options", func(t *testing.T) {
		err := errx.New("boom",
			errx.WithCode("C"),
			errx.WithKind(errx.KindValidation),
			errx.WithFieldErrors(errx.FieldErrors{"email": {"invalid"}}),
			errx.WithDetails(errx.Details{"n": 1}),
			nil, // ignored
		)
		check(t, err, want{
			msg:     "boom",
			code:    "C",
			kind:    errx.KindValidation,
			fields:  errx.FieldErrors{"email": {"invalid"}},
			details: errx.Details{"n": 1},
		})
	})
}

func TestNewf(t *testing.T) {
	t.Run("without %w", func(t *testing.T) {
		err := errx.Newf("user %d", 42)
		check(t, err, want{msg: "user 42", kind: errx.KindInternal})
		if errors.Unwrap(err) != nil {
			t.Errorf("Unwrap() = %v, want nil", errors.Unwrap(err))
		}
	})

	t.Run("with %w keeps chain and properties", func(t *testing.T) {
		err := errx.Newf("load user: %w", errSentinel)
		w := sentinelWant
		w.msg = "load user: sentinel"
		check(t, err, w)
		if !errors.Is(err, errSentinel) {
			t.Error("errors.Is(err, errSentinel) = false")
		}
	})

	t.Run("with many %w the first *Error wins", func(t *testing.T) {
		first, atFirst := errx.New("first", errx.WithCode("FIRST")), loc()
		second := errx.New("second", errx.WithCode("SECOND"))
		err, atNewf := errx.Newf("%w, %w and %w", io.EOF, first, second), loc()
		for _, target := range []error{io.EOF, first, second} {
			if !errors.Is(err, target) {
				t.Errorf("errors.Is(err, %v) = false", target)
			}
		}
		if got := errx.CodeOf(err); got != "FIRST" {
			t.Errorf("CodeOf = %q, want FIRST", got)
		}
		checkTrace(t, err, atFirst, atNewf)
	})
}

func TestWrap(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if err := errx.Wrap(nil, errx.WithCode("C")); err != nil {
			t.Errorf("Wrap(nil) = %v, want nil", err)
		}
	})

	t.Run("typed nil", func(t *testing.T) {
		var e *errx.Error
		if err := errx.Wrap(e); err != nil {
			t.Errorf("Wrap((*Error)(nil)) = %v, want nil", err)
		}
	})

	t.Run("plain error", func(t *testing.T) {
		err := errx.Wrap(io.EOF)
		check(t, err, want{msg: "EOF", kind: errx.KindInternal})
		if !errors.Is(err, io.EOF) {
			t.Error("errors.Is(err, io.EOF) = false")
		}
	})

	t.Run("context error", func(t *testing.T) {
		check(t, errx.Wrap(context.Canceled), want{msg: "context canceled", kind: errx.KindCanceled})
	})

	t.Run("keeps properties", func(t *testing.T) {
		check(t, errx.Wrap(errSentinel), sentinelWant)
	})

	t.Run("options override and merge", func(t *testing.T) {
		err := errx.Wrap(errSentinel,
			errx.WithCode("NEW"),
			errx.WithKind(errx.KindConflict),
			errx.WithFieldErrors(errx.FieldErrors{"id": {"taken"}, "name": {"empty"}}),
			errx.WithDetails(errx.Details{"user_id": 7}),
		)
		check(t, err, want{
			msg:     "sentinel",
			code:    "NEW",
			kind:    errx.KindConflict,
			fields:  errx.FieldErrors{"id": {"unknown", "taken"}, "name": {"empty"}},
			details: errx.Details{"table": "users", "user_id": 7},
		})
	})

	t.Run("does not change the wrapped error", func(t *testing.T) {
		_ = errx.Wrap(errSentinel,
			errx.WithCode("NEW"),
			errx.WithKind(errx.KindConflict),
			errx.WithFieldErrors(errx.FieldErrors{"id": {"taken"}}),
			errx.WithDetails(errx.Details{"table": "orders"}),
		)
		check(t, errSentinel, sentinelWant)
	})
}

// TestTypedNil checks that a nil *Error inside an error value does not
// make errx panic.
func TestTypedNil(t *testing.T) {
	var e *errx.Error
	if got := errx.KindOf(e); got != errx.KindInternal {
		t.Errorf("KindOf = %v, want internal", got)
	}
	if got := errx.CodeOf(e); got != "" {
		t.Errorf("CodeOf = %q, want empty", got)
	}
	if got := errx.KindOf(errx.Newf("x: %w", e)); got != errx.KindInternal {
		t.Errorf("KindOf(Newf) = %v, want internal", got)
	}
	if got := errx.KindOf(errx.Wrap(fmt.Errorf("x: %w", e))); got != errx.KindInternal {
		t.Errorf("KindOf(Wrap(fmt.Errorf)) = %v, want internal", got)
	}
}

// TestChain checks that errx errors and standard wrapping mix in any order.
func TestChain(t *testing.T) {
	pathErr := &fs.PathError{Op: "open", Path: "x", Err: fs.ErrNotExist}

	tests := []struct {
		name   string
		err    error
		target error
	}{
		{"sentinel through Wrap", errx.Wrap(errx.Wrap(errSentinel)), errSentinel},
		{"sentinel through fmt.Errorf", errx.Wrap(fmt.Errorf("ctx: %w", errSentinel)), errSentinel},
		{"std error through fmt.Errorf", errx.Wrap(fmt.Errorf("ctx: %w", io.EOF)), io.EOF},
		{"std error inside custom type", errx.Wrap(pathErr), fs.ErrNotExist},
		{"errx inside errors.Join", errx.Wrap(errors.Join(io.EOF, errSentinel)), errSentinel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.err, tt.target) {
				t.Errorf("errors.Is(%v, %v) = false", tt.err, tt.target)
			}
		})
	}

	t.Run("errors.As finds custom type", func(t *testing.T) {
		var got *fs.PathError
		if !errors.As(errx.Wrap(pathErr), &got) || got != pathErr {
			t.Errorf("errors.As = %v, want %v", got, pathErr)
		}
	})

	t.Run("different errors do not match", func(t *testing.T) {
		if errors.Is(errx.Wrap(io.EOF), io.ErrUnexpectedEOF) {
			t.Error("errors.Is matched a different error")
		}
	})
}

func TestCodeOfKindOf(t *testing.T) {
	validation := errx.New("invalid", errx.WithKind(errx.KindValidation))

	tests := []struct {
		name string
		err  error
		code string
		kind errx.Kind
	}{
		{"nil", nil, "", errx.KindInternal},
		{"plain error", io.EOF, "", errx.KindInternal},
		{"context.Canceled", fmt.Errorf("ctx: %w", context.Canceled), "", errx.KindCanceled},
		{"context.DeadlineExceeded", context.DeadlineExceeded, "", errx.KindTimeout},
		{"errx error", errSentinel, "SENTINEL", errx.KindNotFound},
		{"errx inside fmt.Errorf", fmt.Errorf("ctx: %w", errSentinel), "SENTINEL", errx.KindNotFound},
		{"outer errx wins", errx.Wrap(fmt.Errorf("ctx: %w", errSentinel), errx.WithCode("OUTER")), "OUTER", errx.KindNotFound},
		{"errx wins over context error", errors.Join(context.Canceled, errSentinel), "SENTINEL", errx.KindNotFound},
		{"first errx in errors.Join", errors.Join(io.EOF, validation, errSentinel), "", errx.KindValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errx.CodeOf(tt.err); got != tt.code {
				t.Errorf("CodeOf = %q, want %q", got, tt.code)
			}
			if got := errx.KindOf(tt.err); got != tt.kind {
				t.Errorf("KindOf = %v, want %v", got, tt.kind)
			}
		})
	}
}

func TestFieldErrors(t *testing.T) {
	t.Run("messages for one field add up", func(t *testing.T) {
		err := errx.New("bad input",
			errx.WithFieldErrors(errx.FieldErrors{"password": {"too short"}}),
			errx.WithFieldErrors(errx.FieldErrors{"password": {"needs a digit"}, "email": {"required"}}),
		)
		err = errx.Wrap(err, errx.WithFieldErrors(errx.FieldErrors{"password": {"was used before"}}))
		check(t, err, want{msg: "bad input", kind: errx.KindInternal, fields: errx.FieldErrors{
			"password": {"too short", "needs a digit", "was used before"},
			"email":    {"required"},
		}})
	})

	t.Run("empty lists are left out", func(t *testing.T) {
		err := errx.New("bad input",
			errx.WithFieldErrors(errx.FieldErrors{"email": {}, "name": nil}),
			errx.WithFieldErrors(nil),
			errx.WithDetails(nil),
		)
		check(t, err, want{msg: "bad input", kind: errx.KindInternal})
	})

	// Three options leave spare capacity in the list of "id", so appending
	// to it in place would let one branch overwrite the other.
	t.Run("two wraps of one error do not share messages", func(t *testing.T) {
		base := errx.New("bad input",
			errx.WithFieldErrors(errx.FieldErrors{"id": {"1"}}),
			errx.WithFieldErrors(errx.FieldErrors{"id": {"2"}}),
			errx.WithFieldErrors(errx.FieldErrors{"id": {"3"}}),
		)
		a := errx.Wrap(base, errx.WithFieldErrors(errx.FieldErrors{"id": {"a"}}))
		b := errx.Wrap(base, errx.WithFieldErrors(errx.FieldErrors{"id": {"b"}}))

		check(t, a, want{msg: "bad input", kind: errx.KindInternal, fields: errx.FieldErrors{"id": {"1", "2", "3", "a"}}})
		check(t, b, want{msg: "bad input", kind: errx.KindInternal, fields: errx.FieldErrors{"id": {"1", "2", "3", "b"}}})
		check(t, base, want{msg: "bad input", kind: errx.KindInternal, fields: errx.FieldErrors{"id": {"1", "2", "3"}}})
	})
}

// TestImmutable checks that no map or list given to or returned by errx
// can change an error after it is created.
func TestImmutable(t *testing.T) {
	fields := errx.FieldErrors{"a": {"1"}}
	details := errx.Details{"a": 1}
	err := errx.New("boom", errx.WithFieldErrors(fields), errx.WithDetails(details))

	fields["a"][0] = "changed"
	fields["b"] = []string{"2"}
	details["b"] = 2

	var e *errx.Error
	errors.As(err, &e)
	e.FieldErrors()["a"][0] = "changed"
	e.FieldErrors()["c"] = []string{"3"}
	e.Details()["c"] = 3

	check(t, err, want{
		msg:     "boom",
		kind:    errx.KindInternal,
		fields:  errx.FieldErrors{"a": {"1"}},
		details: errx.Details{"a": 1},
	})
}
