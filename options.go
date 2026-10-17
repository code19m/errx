package errx

import (
	"maps"
	"slices"
)

// An Option sets a property of an error created by [New] or [Wrap].
// A nil Option is ignored.
type Option interface {
	apply(*Error)
}

type optionFunc func(*Error)

func (f optionFunc) apply(e *Error) { f(e) }

// WithCode sets the error code: a stable, machine-readable name such as
// "USER_NOT_FOUND". Programs can check it with [CodeOf]. [New] sets no code
// by default, and [Wrap] keeps the code of the wrapped error.
func WithCode(code string) Option {
	return optionFunc(func(e *Error) {
		e.code = code
	})
}

// WithKind sets the error kind. [New] uses [KindInternal] by default, and
// [Wrap] keeps the kind of the wrapped error.
func WithKind(kind Kind) Option {
	return optionFunc(func(e *Error) {
		e.kind = kind
	})
}

// WithFieldErrors adds validation messages for input fields. If a field
// already has messages, the new ones are added after them. Fields with no
// messages are ignored.
func WithFieldErrors(fields FieldErrors) Option {
	return optionFunc(func(e *Error) {
		e.fields = appendFieldErrors(e.fields, fields)
	})
}

// WithDetails adds debugging details.
// For a key that is already set, the new value wins.
func WithDetails(details Details) Option {
	return optionFunc(func(e *Error) {
		e.details = mergeDetails(e.details, details)
	})
}

// WithCallerSkip makes [New] or [Wrap] record a location n frames further
// up the call stack. Use it in your own helpers that create or wrap errors,
// so the trace shows the code that called the helper, not the helper:
//
//	// dbError wraps an error from the database driver.
//	func dbError(err error) error {
//		if errors.Is(err, sql.ErrNoRows) {
//			return errx.Wrap(err, errx.WithCallerSkip(1), errx.WithKind(errx.KindNotFound))
//		}
//		return errx.Wrap(err, errx.WithCallerSkip(1))
//	}
//
// Skips add up when the option is given more than once, so a helper that
// calls another helper adds its own WithCallerSkip(1). A negative total
// counts as zero.
func WithCallerSkip(n int) Option {
	return callerSkip(n)
}

// maxSkip limits each WithCallerSkip value. Real call stacks are much
// shorter, and the limit keeps the sum of skips from overflowing.
const maxSkip = 1 << 16

// callerSkip is handled directly by [Error.applyOptions].
type callerSkip int

func (callerSkip) apply(*Error) {}

// The helpers below never change their arguments: dst may be shared with
// other errors, and src belongs to the caller.

// appendFieldErrors returns the messages of dst followed by those of src.
func appendFieldErrors(dst, src FieldErrors) FieldErrors {
	if len(src) == 0 {
		return dst
	}
	out := make(FieldErrors, len(dst)+len(src))
	maps.Copy(out, dst)
	for field, msgs := range src {
		if len(msgs) > 0 {
			// Clip makes append copy, so neither slice is changed.
			out[field] = append(slices.Clip(out[field]), msgs...)
		}
	}
	return out
}

// mergeDetails returns the entries of dst and then src.
func mergeDetails(dst, src Details) Details {
	if len(src) == 0 {
		return dst
	}
	out := make(Details, len(dst)+len(src))
	maps.Copy(out, dst)
	maps.Copy(out, src)
	return out
}
