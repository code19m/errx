package errx

import "strconv"

// Kind is the category of an error. It tells callers how to react, for
// example which HTTP status to return. The zero value is [KindInternal].
//
// The names from [Kind.String] and the numeric values are stable, so they
// are safe to store, to send to other services and to use as metric
// labels. New kinds may be added in minor releases, so a switch on Kind
// should have a default case. Values other than the constants below are
// reserved.
type Kind uint8

const (
	// KindInternal means an unexpected failure inside the program.
	KindInternal Kind = iota

	// KindValidation means the input is invalid. Field errors often say why.
	KindValidation

	// KindNotFound means the requested resource does not exist.
	KindNotFound

	// KindConflict means the request conflicts with the current state,
	// for example because the resource already exists.
	KindConflict

	// KindAuthentication means the caller's identity is missing or invalid.
	KindAuthentication

	// KindForbidden means the caller is known but not allowed to do this.
	KindForbidden

	// KindThrottling means the caller sent too many requests.
	KindThrottling

	// KindUnavailable means the service or one of its dependencies is
	// unavailable for now. The caller may retry later.
	KindUnavailable

	// KindTimeout means the operation did not finish in time.
	// [Wrap], [Newf] and [KindOf] use it for [context.DeadlineExceeded].
	KindTimeout

	// KindCanceled means the caller canceled the operation.
	// [Wrap], [Newf] and [KindOf] use it for [context.Canceled].
	KindCanceled
)

var kindNames = [...]string{
	KindInternal:       "internal",
	KindValidation:     "validation",
	KindNotFound:       "not_found",
	KindConflict:       "conflict",
	KindAuthentication: "authentication",
	KindForbidden:      "forbidden",
	KindThrottling:     "throttling",
	KindUnavailable:    "unavailable",
	KindTimeout:        "timeout",
	KindCanceled:       "canceled",
}

// String returns the kind in snake_case, such as "not_found".
func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "Kind(" + strconv.Itoa(int(k)) + ")"
}

// MarshalText implements [encoding.TextMarshaler]. It returns the name from
// [Kind.String], so a Kind is written as a string in JSON.
func (k Kind) MarshalText() ([]byte, error) {
	return []byte(k.String()), nil
}

// UnmarshalText implements [encoding.TextUnmarshaler]. It accepts the names
// returned by [Kind.String], such as "not_found". An unknown name decodes
// as [KindInternal] without an error, so a service on a newer version of
// errx can send kinds that this version does not know.
func (k *Kind) UnmarshalText(text []byte) error {
	*k = KindInternal
	for i, name := range kindNames {
		if string(text) == name {
			*k = Kind(i)
			break
		}
	}
	return nil
}
