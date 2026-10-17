package errx_test

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"github.com/code19m/errx"
)

// Creating and wrapping errors happens on every failure, so it must be cheap.

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = errx.New("boom")
	}
}

func BenchmarkWrap(b *testing.B) {
	err := errx.New("boom", errx.WithCode("C"), errx.WithKind(errx.KindNotFound))
	b.ReportAllocs()
	for b.Loop() {
		_ = errx.Wrap(err)
	}
}

func BenchmarkWrapPlain(b *testing.B) {
	err := errors.New("boom")
	b.ReportAllocs()
	for b.Loop() {
		_ = errx.Wrap(err)
	}
}

func BenchmarkWrapWithDetails(b *testing.B) {
	err := errx.New("boom")
	details := errx.Details{"user_id": 42}
	b.ReportAllocs()
	for b.Loop() {
		_ = errx.Wrap(err, errx.WithDetails(details))
	}
}

func BenchmarkNewf(b *testing.B) {
	err := errx.New("boom")
	b.ReportAllocs()
	for b.Loop() {
		_ = errx.Newf("load user %d: %w", 42, err)
	}
}

// BenchmarkFmtErrorf is a baseline for the benchmarks above.
func BenchmarkFmtErrorf(b *testing.B) {
	err := errors.New("boom")
	b.ReportAllocs()
	for b.Loop() {
		_ = fmt.Errorf("load user %d: %w", 42, err)
	}
}

func BenchmarkKindOf(b *testing.B) {
	err := fmt.Errorf("ctx: %w", errx.New("boom", errx.WithKind(errx.KindNotFound)))
	b.ReportAllocs()
	for b.Loop() {
		_ = errx.KindOf(err)
	}
}

// Reading the trace happens only when an error is logged or printed.

// deep returns an error wrapped four times, so its trace has five frames.
// Each call is on its own line, so no frames repeat.
func deep() error {
	err := errx.New("boom", errx.WithCode("C"), errx.WithDetails(errx.Details{"user_id": 42}))
	err = errx.Wrap(err)
	err = errx.Wrap(err)
	err = errx.Wrap(err)
	return errx.Wrap(err)
}

func BenchmarkTrace(b *testing.B) {
	var e *errx.Error
	errors.As(deep(), &e)
	b.ReportAllocs()
	for b.Loop() {
		_ = e.Trace()
	}
}

func BenchmarkFormat(b *testing.B) {
	err := deep()
	b.ReportAllocs()
	for b.Loop() {
		fmt.Fprintf(io.Discard, "%+v", err)
	}
}

func BenchmarkLogValue(b *testing.B) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	err := deep()
	b.ReportAllocs()
	for b.Loop() {
		logger.Error("failed", "err", err)
	}
}
