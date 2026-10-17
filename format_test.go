package errx_test

import (
	"fmt"
	"testing"

	"github.com/code19m/errx"
)

func TestFormat(t *testing.T) {
	plain, atPlain := errx.New("boom"), loc()
	opts := []errx.Option{
		errx.WithCode("C"),
		errx.WithKind(errx.KindValidation),
		errx.WithFieldErrors(errx.FieldErrors{"name": {""}, "email": {"invalid", "too long"}}),
		errx.WithDetails(errx.Details{"note": "two words", "n": 1, "eq": "a=b", "nl": "a\nb", "bad": "\xff"}),
	}
	full, atFull := errx.New("bad input", opts...), loc()
	frame := func(f errx.Frame) string {
		return fmt.Sprintf("\n%s\n\t%s:%d", f.Function, f.File, f.Line)
	}

	tests := []struct {
		format string
		err    error
		want   string
	}{
		{"%s", plain, "boom"},
		{"%v", plain, "boom"},
		{"%q", plain, `"boom"`},
		{"%x", plain, "626f6f6d"},
		{"%#v", plain, `"boom"`},
		{"%6s", plain, "  boom"},
		{"%-6v|", plain, "boom  |"},
		{"%+v", plain, "boom\nkind=internal" + frame(atPlain)},
		{"%+v", full, "bad input\n" +
			`kind=validation code=C field_errors.email="invalid; too long" field_errors.name="" ` +
			`details.bad="\xff" details.eq="a=b" details.n=1 details.nl="a\nb" details.note="two words"` +
			frame(atFull)},
	}
	for _, tt := range tests {
		if got := fmt.Sprintf(tt.format, tt.err); got != tt.want {
			t.Errorf("Sprintf(%q) =\n%s\nwant\n%s", tt.format, got, tt.want)
		}
	}
}
