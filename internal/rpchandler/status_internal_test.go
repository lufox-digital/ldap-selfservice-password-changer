package rpchandler

import (
	"errors"
	"net/http"
	"strings"
	"testing"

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

// TestRPCInputErrorsAreNotServerErrors pins the status each kind of failure
// answers with (#756). A mistake in what the user typed or sent is the
// client's: 422 when the values are rejected, 400 when the call itself is
// malformed. A failure on the server side stays 500. msgChangeFailed shares
// one text for a wrong password, an unknown user and an outage, and also one
// status, so the status reveals no more than the text does.
func TestRPCInputErrorsAreNotServerErrors(t *testing.T) {
	t.Parallel()

	tooLongNewPassword := `{"method":"change-password","params":["testuser","OldPass123!","A1!` +
		strings.Repeat("a", MaxPasswordLength) + `"]}`
	resetFails := &mockResetLDAPClient{resetPasswordError: errors.New("insufficient access")}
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
		// change-password: one text and one status for every directory failure.
		{
			"change: wrong current password", handlerWithDirectory(ldap.ErrInvalidCredentials),
			`{"method":"change-password","params":["testuser","WrongPass1!","NewPass456!"]}`,
			http.StatusInternalServerError, msgChangeFailed,
		},
		{
			"change: unknown user", handlerWithDirectory(ldap.ErrUserNotFound),
			`{"method":"change-password","params":["nosuchuser","OldPass123!","NewPass456!"]}`,
			http.StatusInternalServerError, msgChangeFailed,
		},
		{
			"change: directory unreachable", handlerWithDirectory(errors.New("dial tcp: connection refused")),
			`{"method":"change-password","params":["testuser","OldPass123!","NewPass456!"]}`,
			http.StatusInternalServerError, msgChangeFailed,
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
		// reset-password: failures on the server side.
		{
			"reset: directory refuses the reset", resetHandlerWithToken(resetFails, false),
			`{"method":"reset-password","params":["validtoken","NewPass456!"]}`,
			http.StatusInternalServerError, msgResetFailed,
		},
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
