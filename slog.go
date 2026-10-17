package errx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"maps"
	"slices"
	"strings"
)

// LogValue implements [slog.LogValuer], so slog.Any("err", err) logs the
// error as a group. With [slog.JSONHandler]:
//
//	"err": {
//		"message": "load profile 42: user not found",
//		"kind": "not_found",
//		"code": "USER_NOT_FOUND",
//		"details": {"user_id": 42},
//		"trace": ["repo.(*Repo).Get (repo.go:19)", "service.(*Service).Profile (service.go:13)"]
//	}
//
// With [slog.TextHandler], the trace is one value:
//
//	err.trace="repo.(*Repo).Get (repo.go:19) <- service.(*Service).Profile (service.go:13)"
//
// The keys are message, kind, code, field_errors, details and trace; they
// are stable. The code, field_errors, details and trace are left out when
// they are empty.
//
// slog calls LogValue only when the logged error itself is an *Error. Use
// [Attr] to log an error that may be wrapped by another package, for
// example with fmt.Errorf.
func (e *Error) LogValue() slog.Value {
	return e.logValue(e.Error())
}

// Attr returns a slog attribute for err. Unlike slog.Any, it finds the
// first [*Error] in err's chain, so the code, kind, field errors, details
// and trace are logged even when err was wrapped with fmt.Errorf. The
// message is err.Error(). If the chain has no *Error, Attr returns
// slog.Any(key, err). If err is nil, including a nil *Error, Attr returns
// slog.Any(key, nil).
func Attr(key string, err error) slog.Attr {
	if e, ok := err.(*Error); err == nil || ok && e == nil { //nolint:errorlint // only a typed nil, not a chain
		return slog.Any(key, nil)
	}
	e := find(err)
	if e == nil {
		return slog.Any(key, err)
	}
	return slog.Attr{Key: key, Value: e.logValue(err.Error())}
}

func (e *Error) logValue(msg string) slog.Value {
	attrs := make([]slog.Attr, 0, 6)
	attrs = append(attrs,
		slog.String("message", msg),
		slog.String("kind", e.kind.String()),
	)
	if e.code != "" {
		attrs = append(attrs, slog.String("code", e.code))
	}
	if len(e.fields) > 0 {
		attrs = append(attrs, slog.Attr{Key: "field_errors", Value: group(e.fields, func(msgs []string) slog.Value {
			return slog.AnyValue(textList{msgs, joinMessages(msgs)})
		})})
	}
	if len(e.details) > 0 {
		attrs = append(attrs, slog.Attr{Key: "details", Value: group(e.details, slog.AnyValue)})
	}
	if trace := e.Trace(); len(trace) > 0 {
		frames := make([]string, len(trace))
		for i, f := range trace {
			frames[i] = f.String()
		}
		attrs = append(attrs, slog.Any("trace", textList{frames, strings.Join(frames, " <- ")}))
	}
	return slog.GroupValue(attrs...)
}

// group returns m as a slog group with keys in sorted order,
// so log output is stable.
func group[M ~map[string]V, V any](m M, value func(V) slog.Value) slog.Value {
	attrs := make([]slog.Attr, 0, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		attrs = append(attrs, slog.Attr{Key: k, Value: value(m[k])})
	}
	return slog.GroupValue(attrs...)
}

// textList is a list of strings as LogValue logs it: a JSON array for
// handlers that encode JSON, and one line of text for handlers that print
// values with fmt, such as [slog.TextHandler].
type textList struct {
	items []string
	text  string
}

func (l textList) String() string { return l.text }

// MarshalJSON writes the list like slog writes strings, without escaping
// HTML characters such as "<".
func (l textList) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(l.items); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}
