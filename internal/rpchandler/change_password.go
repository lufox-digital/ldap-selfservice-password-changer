// Package rpchandler provides JSON-RPC 2.0 handlers for password management operations.
package rpchandler

import (
	"log/slog"
)

// msgPasswordChanged is the success message returned after a password change.
const msgPasswordChanged = "password changed successfully"

// msgChangeFailed is shown for every error of the directory change: a wrong
// username or current password, a new password the directory's own policy
// rejects (history, minimum age, complexity), or a directory that cannot be
// reached. Errors after the user lookup (an outage, a required TLS layer)
// would otherwise tell an unknown user from a known one by the text, so the
// text names all causes and asserts none. The status follows directoryFailure:
// 422 for every answer of the directory, in the lookup and in the change, and
// 503 only when it could not be reached. The response time can still tell
// them apart: an unknown user fails at the lookup, a known one goes on to the
// change.
const msgChangeFailed = "We could not change your password. " +
	"Check your username and current password and try again. " +
	"If they are correct, the new password may not meet your organization's password rules, " +
	"or the service may be unavailable; contact your administrator if this keeps happening."

// changePassword handles password change requests. The per-IP limiter and the
// Turnstile verification run ahead of it as guards; see methodPolicies.
func (c *Handler) changePassword(params []string) ([]string, error) {
	if len(params) != 3 {
		return nil, ErrInvalidArgumentCount
	}

	sAMAccountName := params[0]
	currentPassword := params[1]
	newPassword := params[2]

	if sAMAccountName == "" {
		return nil, inputError(msgUsernameRequired)
	}

	if currentPassword == "" {
		return nil, inputError(msgCurrentPasswordEmpty)
	}

	if newPassword == "" {
		return nil, inputError(msgNewPasswordEmpty)
	}

	if currentPassword == newPassword {
		return nil, inputError(msgPasswordUnchanged)
	}

	// Validate new password requirements.
	if err := ValidateNewPassword(newPassword, sAMAccountName, c.opts); err != nil {
		return nil, err
	}

	if err := c.ldap.ChangePasswordForSAMAccountName(sAMAccountName, currentPassword, newPassword); err != nil {
		slog.Error("password_change_failed", "username", sAMAccountName, "error", err)
		// One text for every cause, so the text does not reveal which
		// accounts exist; the log above keeps the cause.
		return nil, directoryFailure(msgChangeFailed, err)
	}

	slog.Info("password_changed", "username", sAMAccountName)
	return []string{msgPasswordChanged}, nil
}
