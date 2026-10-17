package errx_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"reflect"
	"strings"
	"testing"

	"github.com/code19m/errx"
)

// logJSON logs attr with a JSON handler and returns the decoded value of
// the "err" key.
func logJSON(t *testing.T, attr slog.Attr) any {
	t.Helper()
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Error("failed", attr)
	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("invalid JSON %q: %v", buf.String(), err)
	}
	return record["err"]
}

func TestLogValue(t *testing.T) {
	t.Run("all parts", func(t *testing.T) {
		opts := []errx.Option{
			errx.WithCode("USER_NOT_FOUND"),
			errx.WithKind(errx.KindNotFound),
			errx.WithFieldErrors(errx.FieldErrors{"name": {"empty"}, "id": {"unknown", "taken"}}),
			errx.WithDetails(errx.Details{"user_id": 42}),
		}
		err, at1 := errx.New("user not found", opts...), loc()
		err, at2 := errx.Wrap(err), loc()

		want := map[string]any{
			"message":      "user not found",
			"kind":         "not_found",
			"code":         "USER_NOT_FOUND",
			"field_errors": map[string]any{"id": []any{"unknown", "taken"}, "name": []any{"empty"}},
			"details":      map[string]any{"user_id": float64(42)},
			"trace":        []any{at1.String(), at2.String()},
		}
		if got := logJSON(t, slog.Any("err", err)); !reflect.DeepEqual(got, want) {
			t.Errorf("logged %v, want %v", got, want)
		}
	})

	t.Run("empty parts are left out", func(t *testing.T) {
		got := logJSON(t, slog.Any("err", errx.New("boom"))).(map[string]any)
		for _, key := range []string{"code", "field_errors", "details"} {
			if _, ok := got[key]; ok {
				t.Errorf("logged %q for an error without it: %v", key, got)
			}
		}
	})

	t.Run("JSON output keeps HTML characters", func(t *testing.T) {
		err := errx.New("boom", errx.WithFieldErrors(errx.FieldErrors{"age": {"must be <= 120"}}))
		var buf bytes.Buffer
		slog.New(slog.NewJSONHandler(&buf, nil)).Error("failed", "err", err)
		if !strings.Contains(buf.String(), `"age":["must be <= 120"]`) {
			t.Errorf("logged %s, want the field error as written", buf.String())
		}
	})

	t.Run("text output", func(t *testing.T) {
		fields := errx.FieldErrors{"b": {"2", "two"}, "a": {"1"}, "c": {"3"}}
		err, at1 := errx.New("boom", errx.WithFieldErrors(fields)), loc()
		err, at2 := errx.Wrap(err), loc()

		var buf bytes.Buffer
		slog.New(slog.NewTextHandler(&buf, nil)).Error("failed", "err", err)
		want := fmt.Sprintf(`err.message=boom err.kind=internal `+
			`err.field_errors.a=1 err.field_errors.b="2; two" err.field_errors.c=3 err.trace="%s <- %s"`, at1, at2)
		if got := buf.String(); !strings.Contains(got, want) {
			t.Errorf("logged\n%s\nwant it to contain\n%s", got, want)
		}
	})
}

// loggingError is an error from another package that implements
// slog.LogValuer.
type loggingError struct{}

func (loggingError) Error() string        { return "other" }
func (loggingError) LogValue() slog.Value { return slog.GroupValue(slog.Int("id", 7)) }

func TestAttr(t *testing.T) {
	t.Run("errx error inside fmt.Errorf", func(t *testing.T) {
		err := fmt.Errorf("handler: %w", errSentinel)
		got := logJSON(t, errx.Attr("err", err)).(map[string]any)
		if got["message"] != "handler: sentinel" || got["code"] != "SENTINEL" || got["kind"] != "not_found" {
			t.Errorf("logged %v, want the outer message and the sentinel's properties", got)
		}
	})

	t.Run("plain error", func(t *testing.T) {
		if got := logJSON(t, errx.Attr("err", io.EOF)); got != "EOF" {
			t.Errorf("logged %v, want %q", got, "EOF")
		}
	})

	t.Run("error that logs itself", func(t *testing.T) {
		got := logJSON(t, errx.Attr("err", fmt.Errorf("ctx: %w", loggingError{})))
		if got != "ctx: other" {
			t.Errorf("logged %v, want the message of the outer error", got)
		}
		got = logJSON(t, errx.Attr("err", loggingError{}))
		if want := map[string]any{"id": float64(7)}; !reflect.DeepEqual(got, want) {
			t.Errorf("logged %v, want %v", got, want)
		}
	})

	t.Run("nil", func(t *testing.T) {
		var e *errx.Error
		for _, err := range []error{nil, e} {
			if got := logJSON(t, errx.Attr("err", err)); got != nil {
				t.Errorf("Attr(%#v) logged %v, want null", err, got)
			}
		}
	})
}
