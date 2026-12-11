package rpchandler

import (
	"errors"
	"net"

	goldap "github.com/go-ldap/ldap/v3"
)

// directoryFailure is the error for a failed password change or reset, with
// text as the message: 503 when the directory could not be reached, 422 for
// every other failure. For a change, the lookup and the write must not differ:
// an unknown user fails at the lookup and a known user at the write, so a write
// refusal with another status would reveal that the user exists (#765). Only a
// failure positively identified as a network failure answers 503; anything
// else, including a fault on this side that only the write step can hit,
// answers 422 and is visible only in the log, not in a 5xx rate. A reset is
// already tied to a user by its token and follows the same rule only so that
// both forms answer alike.
func directoryFailure(text string, err error) error {
	if directoryUnreachable(err) {
		return unavailableError(text)
	}

	return inputError(text)
}

// directoryUnreachable reports whether err means that no answer came from the
// directory. go-ldap v3.4.15 reports a failed or timed-out dial, a failed TLS
// handshake, a connection closed before the answer and an unreadable packet as
// an *Error with result code ErrorNetwork (200); simple-ldap-go v1.18.1 wraps
// it with %w. A net.Error that reaches here without that wrapper counts too.
func directoryUnreachable(err error) bool {
	var ldapErr *goldap.Error
	if errors.As(err, &ldapErr) && ldapErr.ResultCode == goldap.ErrorNetwork {
		return true
	}

	var netErr net.Error

	return errors.As(err, &netErr)
}
