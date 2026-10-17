package errx

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// Error is the error type returned by [New], [Newf] and [Wrap].
//
// An Error never changes after it is created: options are applied once,
// and the accessor methods return copies. (Details returns a copy of the
// map, but its values are shared.) So it is safe for concurrent use and
// can be stored in a package-level variable as a sentinel error. Always use it as a pointer;
// do not copy or assign Error values.
//
// Use [errors.As] to get an *Error from an error chain.
type Error struct {
	msg     string
	cause   error
	code    string
	kind    Kind
	fields  FieldErrors
	details Details
	pc      uintptr // where this error was created or wrapped
	prev    *Error  // the wrapped error that holds the earlier trace frames
}

// FieldErrors holds validation messages for input fields, such as
// {"password": {"too short", "needs a digit"}}. A field can have more than
// one message, so a client can show every problem at once.
//
// Keys are the field names that clients know, such as JSON names, or paths
// such as "address.city" or "items[0].name". Clients show the messages to
// people, so write them for your users.
type FieldErrors map[string][]string

// Details holds debugging context, such as {"user_id": 42}. Details are
// meant for logs: do not send them to clients, for example in an HTTP body
// or in gRPC status details.
//
// [New] and [Wrap] copy the map, but not the values in it, so do not
// change a value after you create the error.
type Details map[string]any

// New returns a new error with the given message and options.
func New(msg string, opts ...Option) error {
	e := &Error{msg: msg}
	skip := e.applyOptions(opts)
	e.pc = caller(skip)
	return e
}

// Newf returns a new error with a message formatted as by [fmt.Errorf].
//
// If the format has %w verbs, the result wraps those errors, so
// [errors.Is] and [errors.As] still find them. Like [Wrap], it also keeps
// the code, kind, field errors, details and trace of the first [*Error]
// among them. Use Newf rather than fmt.Errorf to add context to a message.
//
// Newf takes no options. To set some, wrap the result:
// Wrap(Newf(...), opts...) adds no extra frame to the trace, because both
// calls are on the same line. In a helper, use
// Wrap(fmt.Errorf(...), WithCallerSkip(1)) instead.
func Newf(format string, args ...any) error {
	pc := caller(0)
	err := fmt.Errorf(format, args...)
	var e *Error
	switch err.(type) { //nolint:errorlint // checks what fmt.Errorf returned, not a chain
	case interface{ Unwrap() error }, interface{ Unwrap() []error }:
		e = inherit(err)
	default:
		e = &Error{msg: err.Error()}
	}
	e.pc = pc
	return e
}

// Wrap returns an error that wraps err and adds the caller's location to
// the trace. It returns nil if err is nil, including a nil *Error.
//
// The result has the same message as err. It keeps the code, kind, field
// errors and details of the first [*Error] in err's chain, and options
// change them. Otherwise the result has no code and the kind that [KindOf]
// reports for err.
func Wrap(err error, opts ...Option) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok && e == nil { //nolint:errorlint // only a typed nil, not a chain
		return nil
	}
	e := inherit(err)
	skip := e.applyOptions(opts)
	e.pc = caller(skip)
	return e
}

// inherit returns an error that wraps err and has the properties of the
// first *Error in err's chain.
func inherit(err error) *Error {
	e := &Error{cause: err}
	inner := find(err)
	if inner == nil {
		e.kind = stdKind(err)
		return e
	}
	// Sharing is safe: errors and their maps never change after creation.
	e.code = inner.code
	e.kind = inner.kind
	e.fields = inner.fields
	e.details = inner.details
	e.prev = inner
	return e
}

// Error returns the error message.
func (e *Error) Error() string {
	if e.cause != nil {
		return e.cause.Error()
	}
	return e.msg
}

// Unwrap returns the wrapped error, or nil if there is none.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// Code returns the error code, or "" if it has none.
func (e *Error) Code() string {
	return e.code
}

// Kind returns the error kind.
func (e *Error) Kind() Kind {
	return e.kind
}

// FieldErrors returns a copy of the field errors, or nil if there are none.
func (e *Error) FieldErrors() FieldErrors {
	if len(e.fields) == 0 {
		return nil
	}
	out := make(FieldErrors, len(e.fields))
	for field, msgs := range e.fields {
		out[field] = slices.Clone(msgs)
	}
	return out
}

// Details returns a copy of the debugging details, or nil if there are none.
func (e *Error) Details() Details {
	return maps.Clone(e.details)
}

// CodeOf returns the code of the first [*Error] in err's chain,
// or "" if there is none.
func CodeOf(err error) string {
	if e := find(err); e != nil {
		return e.code
	}
	return ""
}

// KindOf returns the kind of the first [*Error] in err's chain. For an
// [errors.Join] error, that is the first *Error in the joined list.
//
// If the chain has no *Error, KindOf returns [KindCanceled] for
// [context.Canceled], [KindTimeout] for [context.DeadlineExceeded], and
// [KindInternal] for all other errors: an error that errx knows nothing
// about is treated as unexpected. KindOf(nil) also returns KindInternal,
// so check err != nil first.
func KindOf(err error) Kind {
	if e := find(err); e != nil {
		return e.kind
	}
	return stdKind(err)
}

// stdKind returns the kind of an error chain that has no *Error.
func stdKind(err error) Kind {
	switch {
	case errors.Is(err, context.Canceled):
		return KindCanceled
	case errors.Is(err, context.DeadlineExceeded):
		return KindTimeout
	default:
		return KindInternal
	}
}

// find returns the first *Error in err's chain, or nil.
func find(err error) *Error {
	if e, ok := err.(*Error); ok { //nolint:errorlint // fast path; errors.As below handles chains
		return e
	}
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return nil
}

// applyOptions applies opts to e. It returns the number of extra frames to
// skip when recording the caller, which is not a property of the error.
func (e *Error) applyOptions(opts []Option) (skip int) {
	for _, opt := range opts {
		switch opt := opt.(type) {
		case nil:
		case callerSkip:
			// Each skip is at most maxSkip, so the sum cannot overflow.
			skip += min(max(int(opt), -maxSkip), maxSkip)
		default:
			opt.apply(e)
		}
	}
	return skip
}
