package errx

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Format implements [fmt.Formatter]. The %+v verb prints everything useful
// for debugging: the message, a line with the kind, code, field errors and
// details, and the trace in the layout of a Go stack trace:
//
//	load profile 42: user not found
//	kind=not_found code=USER_NOT_FOUND details.user_id=42
//	example.com/app/repo.(*Repo).Get
//		/src/app/repo/repo.go:19
//	example.com/app/service.(*Service).Profile
//		/src/app/service/service.go:13
//
// The %+v layout is meant for people and may change. All other verbs
// format only the message, as a string.
func (e *Error) Format(s fmt.State, verb rune) {
	switch {
	case verb == 'v' && s.Flag('+'):
		e.formatVerbose(s)
	case (verb == 'v' || verb == 's') && isPlain(s):
		_, _ = io.WriteString(s, e.Error())
	default:
		fmt.Fprintf(s, fmt.FormatString(s, verb), e.Error())
	}
}

// isPlain reports whether s has no width, precision or '#' flag, so the
// message can be written as it is.
func isPlain(s fmt.State) bool {
	_, hasWidth := s.Width()
	_, hasPrec := s.Precision()
	return !hasWidth && !hasPrec && !s.Flag('#')
}

func (e *Error) formatVerbose(w io.Writer) {
	fmt.Fprintf(w, "%s\nkind=%s", e.Error(), e.kind)
	if e.code != "" {
		fmt.Fprintf(w, " code=%s", quote(e.code))
	}
	writePairs(w, "field_errors.", e.fields, joinMessages)
	writePairs(w, "details.", e.details, func(v any) string { return fmt.Sprint(v) })
	for _, f := range e.Trace() {
		fmt.Fprintf(w, "\n%s\n\t%s:%d", f.Function, f.File, f.Line)
	}
}

// writePairs writes m as " prefix.key=value" pairs in sorted key order.
func writePairs[M ~map[string]V, V any](w io.Writer, prefix string, m M, text func(V) string) {
	for _, k := range slices.Sorted(maps.Keys(m)) {
		fmt.Fprintf(w, " %s%s=%s", prefix, quote(k), quote(text(m[k])))
	}
}

// joinMessages joins the messages of one field for text output.
func joinMessages(msgs []string) string {
	return strings.Join(msgs, "; ")
}

// quote quotes s when it would be unclear in key=value output,
// following the rules of [slog.TextHandler].
func quote(s string) string {
	unclear := s == "" || strings.ContainsFunc(s, func(r rune) bool {
		return r == '=' || r == '"' || r == utf8.RuneError || unicode.IsSpace(r) || !unicode.IsPrint(r)
	})
	if unclear {
		return strconv.Quote(s)
	}
	return s
}
