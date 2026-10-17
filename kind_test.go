package errx_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/code19m/errx"
)

// kinds lists every kind with its stable number and name. Numbers and names
// are part of the API: they are stored, sent between services and used as
// metric labels.
var kinds = []struct {
	kind errx.Kind
	num  uint8
	name string
}{
	{errx.KindInternal, 0, "internal"},
	{errx.KindValidation, 1, "validation"},
	{errx.KindNotFound, 2, "not_found"},
	{errx.KindConflict, 3, "conflict"},
	{errx.KindAuthentication, 4, "authentication"},
	{errx.KindForbidden, 5, "forbidden"},
	{errx.KindThrottling, 6, "throttling"},
	{errx.KindUnavailable, 7, "unavailable"},
	{errx.KindTimeout, 8, "timeout"},
	{errx.KindCanceled, 9, "canceled"},
}

func TestKindString(t *testing.T) {
	for _, tt := range kinds {
		if uint8(tt.kind) != tt.num {
			t.Errorf("%s = %d, want %d", tt.name, tt.kind, tt.num)
		}
		if got := tt.kind.String(); got != tt.name {
			t.Errorf("Kind(%d).String() = %q, want %q", tt.kind, got, tt.name)
		}
	}
	// The first value after the table must have no name, so a new kind
	// cannot be added without a row above.
	next := errx.Kind(len(kinds))
	if got, want := next.String(), fmt.Sprintf("Kind(%d)", len(kinds)); got != want {
		t.Errorf("Kind(%d).String() = %q, want %q", next, got, want)
	}
}

func TestKindText(t *testing.T) {
	type body struct {
		Kind errx.Kind `json:"kind"`
	}

	for _, tt := range kinds {
		data, err := json.Marshal(body{tt.kind})
		if want := `{"kind":"` + tt.name + `"}`; err != nil || string(data) != want {
			t.Errorf("Marshal(%v) = %s, %v; want %s", tt.kind, data, err, want)
		}
		var got body
		if err := json.Unmarshal(data, &got); err != nil || got.Kind != tt.kind {
			t.Errorf("Unmarshal(%s) = %v, %v; want %v", data, got.Kind, err, tt.kind)
		}
	}

	t.Run("unknown name decodes as internal", func(t *testing.T) {
		got := body{Kind: errx.KindNotFound}
		if err := json.Unmarshal([]byte(`{"kind":"from_the_future"}`), &got); err != nil || got.Kind != errx.KindInternal {
			t.Errorf("Unmarshal = %v, %v; want internal, nil", got.Kind, err)
		}
	})
}
