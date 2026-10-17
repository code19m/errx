package errx_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/code19m/errx"
)

var ErrUserNotFound = errx.New("user not found",
	errx.WithCode("USER_NOT_FOUND"),
	errx.WithKind(errx.KindNotFound),
)

func findUser(id int) error {
	return errx.Wrap(ErrUserNotFound, errx.WithDetails(errx.Details{"user_id": id}))
}

// stableOutput drops the time and the trace from log records, so the
// examples have the same output on every machine.
func stableOutput(_ []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey || a.Key == "trace" {
		return slog.Attr{}
	}
	return a
}

func Example() {
	err := findUser(42)

	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrUserNotFound))
	fmt.Println(errx.KindOf(err), errx.CodeOf(err))
	// Output:
	// user not found
	// true
	// not_found USER_NOT_FOUND
}

func ExampleNew() {
	err := errx.New("email is already taken",
		errx.WithCode("EMAIL_TAKEN"),
		errx.WithKind(errx.KindConflict),
	)

	fmt.Println(err, errx.KindOf(err), errx.CodeOf(err))
	// Output: email is already taken conflict EMAIL_TAKEN
}

func ExampleNewf() {
	err := errx.Newf("load user %d: %w", 42, ErrUserNotFound)

	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrUserNotFound), errx.CodeOf(err))
	// Output:
	// load user 42: user not found
	// true USER_NOT_FOUND
}

func ExampleWrap() {
	err := errx.Wrap(sql.ErrNoRows,
		errx.WithKind(errx.KindNotFound),
		errx.WithDetails(errx.Details{"table": "users"}),
	)

	fmt.Println(err)
	fmt.Println(errors.Is(err, sql.ErrNoRows), errx.KindOf(err))
	// Output:
	// sql: no rows in result set
	// true not_found
}

func ExampleWithFieldErrors() {
	err := errx.New("invalid input",
		errx.WithKind(errx.KindValidation),
		errx.WithFieldErrors(errx.FieldErrors{
			"email":    {"invalid format"},
			"password": {"too short", "needs a digit"},
		}),
	)

	// An HTTP handler can send these parts to the client.
	var e *errx.Error
	errors.As(err, &e)
	body, _ := json.Marshal(map[string]any{
		"message":      e.Error(),
		"kind":         e.Kind(),
		"field_errors": e.FieldErrors(),
	})
	fmt.Println(string(body))
	// Output: {"field_errors":{"email":["invalid format"],"password":["too short","needs a digit"]},"kind":"validation","message":"invalid input"}
}

// notFound is a helper that many functions could use to create errors.
func notFound(what string) error {
	return errx.New(what+" not found", errx.WithKind(errx.KindNotFound), errx.WithCallerSkip(1))
}

func ExampleWithCallerSkip() {
	err := notFound("order")

	// The trace starts at the caller of notFound, not inside it.
	var e *errx.Error
	errors.As(err, &e)
	fmt.Println(e.Trace()[0].Function)
	// Output: github.com/code19m/errx_test.ExampleWithCallerSkip
}

// This example maps kinds to HTTP status codes. Transport code like this
// belongs in your application, not in errx.
func ExampleKindOf() {
	httpStatus := func(kind errx.Kind) int {
		switch kind {
		case errx.KindValidation:
			return http.StatusBadRequest
		case errx.KindNotFound:
			return http.StatusNotFound
		case errx.KindConflict:
			return http.StatusConflict
		case errx.KindAuthentication:
			return http.StatusUnauthorized
		case errx.KindForbidden:
			return http.StatusForbidden
		case errx.KindThrottling:
			return http.StatusTooManyRequests
		case errx.KindUnavailable:
			return http.StatusServiceUnavailable
		case errx.KindTimeout:
			return http.StatusGatewayTimeout
		case errx.KindCanceled:
			return 499 // "client closed request", as nginx calls it
		default:
			return http.StatusInternalServerError
		}
	}

	fmt.Println(httpStatus(errx.KindOf(findUser(7))))
	fmt.Println(httpStatus(errx.KindOf(errx.Wrap(context.Canceled))))
	fmt.Println(httpStatus(errx.KindOf(errors.New("boom"))))
	// Output:
	// 404
	// 499
	// 500
}

func ExampleError_Trace() {
	err := findUser(7)

	// The declaration of ErrUserNotFound is not part of the trace.
	var e *errx.Error
	errors.As(err, &e)
	for _, f := range e.Trace() {
		fmt.Println(f.Function)
	}
	// Output: github.com/code19m/errx_test.findUser
}

func ExampleError_LogValue() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: stableOutput}))

	logger.Error("request failed", "err", findUser(42))
	// Output:
	// {"level":"ERROR","msg":"request failed","err":{"message":"user not found","kind":"not_found","code":"USER_NOT_FOUND","details":{"user_id":42}}}
}

func ExampleAttr() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: stableOutput}))

	// Another package added context with fmt.Errorf.
	err := fmt.Errorf("handle request: %w", findUser(42))

	logger.Error("request failed", errx.Attr("err", err))
	// Output:
	// {"level":"ERROR","msg":"request failed","err":{"message":"handle request: user not found","kind":"not_found","code":"USER_NOT_FOUND","details":{"user_id":42}}}
}
