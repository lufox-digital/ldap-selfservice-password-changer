package rpchandler

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"syscall"
	"testing"

	goldap "github.com/go-ldap/ldap/v3"
	ldap "github.com/netresearch/simple-ldap-go"
)

// statusCase is one RPC call and the status and text it must answer with.
type statusCase struct {
	name       string
	handler    func() *Handler
	body       string
	wantStatus int
	wantBody   string
}

// handlerWithDirectory is the change-password handler with a directory that
// fails the change with err.
func handlerWithDirectory(err error) func() *Handler {
	return func() *Handler {
		h := createTestHandler()
		h.ldap = &mockResetLDAPClient{changePasswordError: err}

		return h
	}
}

// resetHandlerWithToken is a reset handler whose store holds a valid token for
// every link and whose reset client is client.
func resetHandlerWithToken(client *mockResetLDAPClient, unlock bool) func() *Handler {
	return func() *Handler {
		h := createTestHandlerWithResetEnabled()
		h.tokenStore = &mockHandlerTokenStoreWithToken{}
		h.ldap = client
		h.resetLDAP = client
		h.opts.UnlockAccountOnPasswordReset = unlock

		return h
	}
}

// The directory errors below are wrapped the way simple-ldap-go v1.18.1 wraps
// them in ChangePasswordForSAMAccountNameContext and
// ResetPasswordForSAMAccountNameContext (auth.go): the lookup error with
// "failed to find user", a refused write or user bind in an LDAPError around
// the go-ldap *Error, and a failed dial with "failed to dial LDAP server".

// lookupFailed is the error when the user lookup fails with err.
func lookupFailed(err error) error {
	return fmt.Errorf("failed to find user nosuchuser for password change: %w", err)
}

// changeRefused is the error when the directory answers the password write of
// a known user with code.
func changeRefused(code uint16) error {
	return fmt.Errorf("failed to change password for user testuser: %w",
		ldap.NewLDAPError("ChangePasswordForSAMAccountName", "ldap://dc", goldap.NewError(code, errors.New("refused"))))
}

// userBindRefused is the error when the directory refuses the bind as the user
// that proves the current password (non-AD directories).
func userBindRefused() error {
	return fmt.Errorf("failed to authenticate user testuser for password change: %w",
		ldap.NewLDAPError("ChangePasswordForSAMAccountName", "ldap://dc",
			goldap.NewError(goldap.LDAPResultInvalidCredentials, errors.New("invalid credentials"))))
}

// resetRefused is the error when the directory answers the administrative
// reset of a known user with code.
func resetRefused(code uint16) error {
	return fmt.Errorf("failed to reset password for user testuser: %w",
		ldap.NewLDAPError("ResetPasswordForSAMAccountName", "ldap://dc", goldap.NewError(code, errors.New("refused"))))
}

// unreachable is the error when no connection to the directory can be made,
// as the app logged it with the directory stopped: the user lookup dials first.
func unreachable() error {
	dial := goldap.NewError(goldap.ErrorNetwork, &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED})

	return fmt.Errorf("failed to find user testuser for password change: %w",
		fmt.Errorf("failed to get connection for SAM account search: %w",
			fmt.Errorf("failed to dial LDAP server: %w", dial)))
}

// TestRPCInputErrorsAreNotServerErrors pins the status each kind of failure
// answers with (#756, #765). A mistake in what the user typed or sent is the
// client's: 422 when the values are rejected, 400 when the call itself is
// malformed. Every answer of the directory to a change or reset is 422 as
// well, in the lookup and in the write: an unknown user fails at the lookup and
// a known one at the write, so any other status for a write refusal would
// reveal that the user exists. Only a directory that could not be reached
// answers 503. Other failures on the server side stay 500.
func TestRPCInputErrorsAreNotServerErrors(t *testing.T) {
	t.Parallel()

	tooLongNewPassword := `{"method":"change-password","params":["testuser","OldPass123!","A1!` +
		strings.Repeat("a", MaxPasswordLength) + `"]}`
	resetFails := &mockResetLDAPClient{resetPasswordError: resetRefused(goldap.LDAPResultInsufficientAccessRights)}
	unlockFails := &mockResetLDAPClient{unlockError: errors.New("insufficient access")}

	tests := []statusCase{
		// change-password: the values are rejected.
		{
			"change: empty username", createTestHandler,
			`{"method":"change-password","params":["","OldPass123!","NewPass456!"]}`,
			http.StatusUnprocessableEntity, msgUsernameRequired,
		},
		{
			"change: empty current password", createTestHandler,
			`{"method":"change-password","params":["testuser","","NewPass456!"]}`,
			http.StatusUnprocessableEntity, msgCurrentPasswordEmpty,
		},
		{
			"change: empty new password", createTestHandler,
			`{"method":"change-password","params":["testuser","OldPass123!",""]}`,
			http.StatusUnprocessableEntity, msgNewPasswordEmpty,
		},
		{
			"change: password unchanged", createTestHandler,
			`{"method":"change-password","params":["testuser","SamePass1!","SamePass1!"]}`,
			http.StatusUnprocessableEntity, msgPasswordUnchanged,
		},
		{
			"change: new password one character too short", createTestHandler,
			`{"method":"change-password","params":["testuser","OldPass123!","NewP45!"]}`,
			http.StatusUnprocessableEntity, "at least 8 characters",
		},
		{
			"change: new password over the maximum", createTestHandler,
			tooLongNewPassword,
			http.StatusUnprocessableEntity, "must not be longer than",
		},
		{
			"change: new password contains the username", createTestHandler,
			`{"method":"change-password","params":["testuser","OldPass123!","Testuser12!"]}`,
			http.StatusUnprocessableEntity, msgPasswordHasUsername,
		},
		// change-password: the call is malformed.
		{
			"change: wrong parameter count", createTestHandler,
			`{"method":"change-password","params":["testuser","OldPass123!"]}`,
			http.StatusBadRequest, msgBadRequest,
		},
		// change-password: one text for every directory failure; 422 for every
		// answer of the directory, 503 only when it could not be reached.
		{
			"change: unknown user", handlerWithDirectory(lookupFailed(ldap.ErrUserNotFound)),
			`{"method":"change-password","params":["nosuchuser","OldPass123!","NewPass456!"]}`,
			http.StatusUnprocessableEntity, msgChangeFailed,
		},
		{
			"change: wrong current password (user bind)", handlerWithDirectory(userBindRefused()),
			`{"method":"change-password","params":["testuser","WrongPass1!","NewPass456!"]}`,
			http.StatusUnprocessableEntity, msgChangeFailed,
		},
		{
			"change: directory policy refuses the new password",
			handlerWithDirectory(changeRefused(goldap.LDAPResultConstraintViolation)),
			`{"method":"change-password","params":["testuser","OldPass123!","NewPass456!"]}`,
			http.StatusUnprocessableEntity, msgChangeFailed,
		},
		{
			"change: directory unwilling to perform (no TLS layer)",
			handlerWithDirectory(changeRefused(goldap.LDAPResultUnwillingToPerform)),
			`{"method":"change-password","params":["testuser","OldPass123!","NewPass456!"]}`,
			http.StatusUnprocessableEntity, msgChangeFailed,
		},
		{
			"change: Active Directory without LDAPS", handlerWithDirectory(ldap.ErrActiveDirectoryMustBeLDAPS),
			`{"method":"change-password","params":["testuser","OldPass123!","NewPass456!"]}`,
			http.StatusUnprocessableEntity, msgChangeFailed,
		},
		{
			"change: directory unreachable", handlerWithDirectory(unreachable()),
			`{"method":"change-password","params":["testuser","OldPass123!","NewPass456!"]}`,
			http.StatusServiceUnavailable, msgChangeFailed,
		},
		{
			"change: connection closed before the answer",
			handlerWithDirectory(fmt.Errorf("failed to change password for user testuser: %w",
				goldap.NewError(goldap.ErrorNetwork, errors.New("ldap: connection closed")))),
			`{"method":"change-password","params":["testuser","OldPass123!","NewPass456!"]}`,
			http.StatusServiceUnavailable, msgChangeFailed,
		},
		{
			"change: TLS handshake fails",
			handlerWithDirectory(fmt.Errorf("failed to find user testuser for password change: %w",
				goldap.NewError(goldap.ErrorNetwork, errors.New("tls: failed to verify certificate")))),
			`{"method":"change-password","params":["testuser","OldPass123!","NewPass456!"]}`,
			http.StatusServiceUnavailable, msgChangeFailed,
		},
		{
			"change: network error without the go-ldap wrapper",
			handlerWithDirectory(fmt.Errorf("failed to change password for user testuser: %w",
				&net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET})),
			`{"method":"change-password","params":["testuser","OldPass123!","NewPass456!"]}`,
			http.StatusServiceUnavailable, msgChangeFailed,
		},

		// reset-password: the values are rejected.
		{
			"reset: empty new password", createTestHandlerWithResetEnabled,
			`{"method":"reset-password","params":["sometoken",""]}`,
			http.StatusUnprocessableEntity, msgNewPasswordEmpty,
		},
		{
			"reset: invalid link", createTestHandlerWithResetEnabled,
			`{"method":"reset-password","params":["unknowntoken","NewPass456!"]}`,
			http.StatusUnprocessableEntity, MsgInvalidResetLink,
		},
		{
			"reset: new password breaks a rule", resetHandlerWithToken(&mockResetLDAPClient{}, false),
			`{"method":"reset-password","params":["validtoken","newpass456!"]}`,
			http.StatusUnprocessableEntity, "uppercase letter",
		},
		// reset-password: the call is malformed.
		{
			"reset: wrong parameter count", createTestHandlerWithResetEnabled,
			`{"method":"reset-password","params":["validtoken"]}`,
			http.StatusBadRequest, msgBadRequest,
		},
		// reset-password: one text for every directory failure; 422 for every
		// answer of the directory, 503 only when it could not be reached.
		{
			"reset: directory refuses the reset", resetHandlerWithToken(resetFails, false),
			`{"method":"reset-password","params":["validtoken","NewPass456!"]}`,
			http.StatusUnprocessableEntity, msgResetFailed,
		},
		{
			"reset: user no longer in the directory",
			resetHandlerWithToken(&mockResetLDAPClient{resetPasswordError: lookupFailed(ldap.ErrUserNotFound)}, false),
			`{"method":"reset-password","params":["validtoken","NewPass456!"]}`,
			http.StatusUnprocessableEntity, msgResetFailed,
		},
		{
			"reset: directory unreachable",
			resetHandlerWithToken(&mockResetLDAPClient{resetPasswordError: unreachable()}, false),
			`{"method":"reset-password","params":["validtoken","NewPass456!"]}`,
			http.StatusServiceUnavailable, msgResetFailed,
		},
		// reset-password: failures on the server side.
		{
			"reset: unlock fails after the reset", resetHandlerWithToken(unlockFails, true),
			`{"method":"reset-password","params":["validtoken","NewPass456!"]}`,
			http.StatusInternalServerError, msgResetUnlockFailed,
		},
		{
			"reset: reset account not configured", func() *Handler {
				h := resetHandlerWithToken(&mockResetLDAPClient{}, false)()
				h.resetLDAP = nil

				return h
			},
			`{"method":"reset-password","params":["validtoken","NewPass456!"]}`,
			http.StatusInternalServerError, msgResetUnavailable,
		},

		// request-password-reset: the call is malformed.
		{
			"request reset: wrong parameter count", createTestHandlerWithResetEnabled,
			`{"method":"request-password-reset","params":[]}`,
			http.StatusBadRequest, msgBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := postRPC(t, newGuardApp(tt.handler()), tt.body)
			if got.status != tt.wantStatus {
				t.Errorf("status = %d, want %d (body: %s)", got.status, tt.wantStatus, got.body)
			}
			if !strings.Contains(got.body, tt.wantBody) {
				t.Errorf("body = %s, want %q", got.body, tt.wantBody)
			}
		})
	}
}
