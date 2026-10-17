// Package errx gives errors the parts that their readers need: a kind and
// a code for your program, a message and field errors for clients, and
// details and a short trace for logs. It has no dependencies outside the
// standard library.
//
// Errors from this package are ordinary errors: [errors.Is], [errors.As]
// and [errors.Unwrap] see through them.
//
// # Creating and wrapping
//
// [New] creates an error, and options set its parts:
//
//	var ErrUserNotFound = errx.New("user not found",
//		errx.WithCode("USER_NOT_FOUND"),
//		errx.WithKind(errx.KindNotFound),
//	)
//
// On the way up, [Wrap] records where the error passed and keeps its parts.
// [Newf] with %w does the same and also adds words to the message:
//
//	return errx.Wrap(err, errx.WithDetails(errx.Details{"user_id": id}))
//	return errx.Newf("load profile %d: %w", id, err)
//
// Prefer them to fmt.Errorf: when an error from fmt.Errorf is on the
// outside, %+v and logs show only its message.
//
// # Checking
//
// [KindOf] and [CodeOf] find the first [*Error] in a chain, so programs can
// decide what to do. To read every part, use [errors.As]:
//
//	var e *errx.Error
//	if errors.As(err, &e) {
//		fmt.Println(e.Code(), e.FieldErrors())
//	}
//
// # Field errors and details
//
// [FieldErrors] tell clients what is wrong with each input field. [Details]
// and the trace are for logs only; do not send them to clients.
//
// # Logging
//
// [*Error] implements [slog.LogValuer], so slog.Any("err", err) logs every
// part as a group. [Attr] does the same for an error that other code
// wrapped with fmt.Errorf. The %+v verb prints every part for people.
//
// # Sending errors to clients and other services
//
// errx has no transport code. Send the message, code, kind and field errors
// in your own format, and rebuild the error with [New] on the other side.
// A [Kind] encodes as text, such as "not_found". Send the message only for
// client errors, such as [KindValidation] or [KindNotFound]: the messages
// of other errors may contain private data.
package errx
