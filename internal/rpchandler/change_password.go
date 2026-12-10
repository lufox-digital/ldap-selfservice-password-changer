// Package rpchandler provides JSON-RPC 2.0 handlers for password management operations.
package rpchandler

import (
	"context"
	"errors"
	"log/slog"
	"net"

	goldap "github.com/go-ldap/ldap/v3"
	ldap "github.com/netresearch/simple-ldap-go"
)

// msgPasswordChanged is the success message returned after a password change.
const msgPasswordChanged = "password changed successfully"

// msgChangeFailed is shown when the directory refuses the change: a wrong
// username or current password, or a new password the directory's own policy
// rejects (history, minimum age, complexity). The LDAP result does not tell
// them apart reliably, so the text names both causes. An unreachable or
// misconfigured directory gets msgDirectoryUnavailable instead.
const msgChangeFailed = "We could not change your password. Check your username and current password. " +
	"If both are correct, the new password does not meet your organization's password rules, " +
	"for example because you have used it before."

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
		return nil, userError(msgUsernameRequired)
	}

	if currentPassword == "" {
		return nil, userError(msgCurrentPasswordEmpty)
	}

	if newPassword == "" {
		return nil, userError(msgNewPasswordEmpty)
	}

	if currentPassword == newPassword {
		return nil, userError(msgPasswordUnchanged)
	}

	// Validate new password requirements.
	if err := ValidateNewPassword(newPassword, sAMAccountName, c.opts); err != nil {
		return nil, err
	}

	if err := c.ldap.ChangePasswordForSAMAccountName(sAMAccountName, currentPassword, newPassword); err != nil {
		slog.Error("password_change_failed", "username", sAMAccountName, "error", err)
		if directoryUnavailable(err) {
			return nil, userError(msgDirectoryUnavailable)
		}
		// One text for an unknown user and a wrong password, so the
		// response does not reveal which accounts exist.
		return nil, userError(msgChangeFailed)
	}

	slog.Info("password_changed", "username", sAMAccountName)
	return []string{msgPasswordChanged}, nil
}

// directoryUnavailable reports whether err means the directory could not be
// reached or is set up so that no change can succeed (a network failure, a
// busy or unavailable server, Active Directory without LDAPS), rather than a
// refusal of this request. None of these depend on whether the account
// exists, so answering them with their own text reveals nothing about
// accounts.
func directoryUnavailable(err error) bool {
	for _, target := range []error{
		ldap.ErrActiveDirectoryMustBeLDAPS,
		ldap.ErrConnectionFailed,
		ldap.ErrServerUnavailable,
		ldap.ErrTimeoutExceeded,
		ldap.ErrPoolClosed,
		ldap.ErrPoolExhausted,
		ldap.ErrConnectionUnhealthy,
		ldap.ErrContextCancelled,
		ldap.ErrContextDeadlineExceeded,
		context.Canceled,
		context.DeadlineExceeded,
	} {
		if errors.Is(err, target) {
			return true
		}
	}

	if _, ok := errors.AsType[net.Error](err); ok {
		return true
	}

	if ldapErr, ok := errors.AsType[*goldap.Error](err); ok {
		switch ldapErr.ResultCode {
		case goldap.ErrorNetwork,
			goldap.LDAPResultBusy,
			goldap.LDAPResultUnavailable,
			goldap.LDAPResultServerDown,
			goldap.LDAPResultTimeLimitExceeded,
			goldap.LDAPResultConfidentialityRequired:
			return true
		}
	}

	return false
}
