package rpchandler

import (
	"log/slog"
	"strings"

	ldap "github.com/netresearch/simple-ldap-go"
)

// MsgInvalidResetLink is shown for every token failure: unknown, expired,
// already used. One text for all of them keeps the response from telling an
// attacker which tokens exist, and it names the way out for the user. It is
// exported because the reset page shows the same text for a link without a
// token.
const MsgInvalidResetLink = "This reset link is invalid or has expired. Request a new link."

// errInvalidResetLink is returned for every token failure; see MsgInvalidResetLink.
var errInvalidResetLink error = inputError(MsgInvalidResetLink)

// MsgPasswordReset is the success message returned after a password reset. It
// is exported because the reset page renders the same text for its success
// state.
const MsgPasswordReset = "Your password has been reset. You can now sign in with your new password."

// resetPassword handles completing a password reset with a valid token.
func (h *Handler) resetPassword(params []string) ([]string, error) {
	// Validate parameter count
	if len(params) != 2 {
		return nil, ErrInvalidArgumentCount
	}

	tokenString := params[0]
	newPassword := params[1]

	// Validate new password is not empty
	if newPassword == "" {
		return nil, inputError(msgNewPasswordEmpty)
	}

	// Get token from store
	token, err := h.tokenStore.Get(tokenString)
	if err != nil {
		// Safely log token prefix (handle tokens shorter than 8 chars and
		// user-supplied bytes: the byte slice may split a multi-byte rune,
		// so strip any resulting invalid UTF-8 before logging)
		prefix := strings.ToValidUTF8(tokenString[:min(8, len(tokenString))], "")
		slog.Warn("password_reset_invalid_token", "token_prefix", prefix)
		return nil, errInvalidResetLink
	}

	// Check if token is expired
	if token.IsExpired() {
		slog.Warn("password_reset_expired_token", "username", token.Username)
		return nil, errInvalidResetLink
	}

	// Check if token is already used
	if token.Used {
		slog.Warn("password_reset_reused_token", "username", token.Username)
		return nil, errInvalidResetLink
	}

	// Validate password against policy requirements.
	if err := ValidateNewPassword(newPassword, token.Username, h.opts); err != nil {
		return nil, err
	}

	// Validate username is present in token
	if token.Username == "" {
		return nil, errInvalidResetLink
	}

	resetLDAP, err := h.resetClient(token.Username)
	if err != nil {
		return nil, err
	}

	// Reset password in LDAP using dedicated reset client
	// IMPORTANT: This uses ResetPasswordForSAMAccountName (administrative reset, no old password)
	// This operation requires the LDAP service account to have:
	//   - Active Directory: "Reset password" permission on user objects
	//   - OpenLDAP: Write access to userPassword attribute
	//
	// Configuration notes:
	//   - For AD: Grant "Reset password" permission to the service account
	//   - For OpenLDAP: Ensure service account has appropriate ACL permissions
	//   - Connection must use LDAPS (ldaps://) for security
	//   - Best practice: Use dedicated LDAP_RESET_USER with minimal permissions
	//   - Fallback: Uses LDAP_READONLY_USER if LDAP_RESET_USER not configured
	err = resetLDAP.ResetPasswordForSAMAccountName(token.Username, newPassword)
	if err != nil {
		// Generic error to user, detailed error in logs
		slog.Error("password_reset_failed", "username", token.Username, "error", err)
		return nil, directoryFailure(msgResetFailed, err)
	}

	// Mark token as used
	err = h.tokenStore.MarkUsed(tokenString)
	if err != nil {
		// Log error but proceed (password was already changed)
		slog.Warn("password_reset_token_mark_used_failed", "username", token.Username, "error", err)
	}

	if err := h.unlockAccountAfterPasswordReset(resetLDAP, token.Username); err != nil {
		return nil, err
	}

	slog.Info("password_reset_completed", "username", token.Username, "email", token.Email)

	// Return success message
	return []string{MsgPasswordReset}, nil
}

// resetClient returns the reset LDAP client, creating it on first use. Lazy
// creation prevents startup failures if reset account credentials are
// invalid. The field is read and stored under the mutex, but ldap.New (a dial
// and bind) runs outside it, so one slow or failing dial does not queue every
// other reset. If two first resets both create a client, the first one stored
// wins and the other is closed. A failed creation stores nothing, so the next
// request tries again.
func (h *Handler) resetClient(username string) (LDAPClient, error) {
	h.resetLDAPMu.Lock()
	stored := h.resetLDAP
	h.resetLDAPMu.Unlock()
	if stored != nil {
		return stored, nil
	}

	if h.opts.ResetUser == "" || h.opts.ResetPassword == "" {
		// Should never happen due to handler initialization logic
		slog.Error("password_reset_not_configured", "username", username)
		return nil, userError(msgResetUnavailable)
	}

	created, err := ldap.New(h.opts.LDAP, h.opts.ResetUser, h.opts.ResetPassword)
	if err != nil {
		slog.Error("password_reset_ldap_init_failed", "username", username, "error", err)
		return nil, userError(msgResetUnavailable)
	}

	h.resetLDAPMu.Lock()
	stored = h.resetLDAP
	if stored == nil {
		h.resetLDAP = created
	}
	h.resetLDAPMu.Unlock()

	if stored != nil {
		// Closing may wait on the network, so it runs outside the mutex.
		if closeErr := created.Close(); closeErr != nil {
			slog.Warn("password_reset_ldap_close_failed", "error", closeErr)
		}
		return stored, nil
	}

	return created, nil
}

func (h *Handler) unlockAccountAfterPasswordReset(resetLDAP LDAPClient, username string) error {
	if !h.opts.UnlockAccountOnPasswordReset {
		return nil
	}

	if err := resetLDAP.UnlockUserForSAMAccountName(username); err != nil {
		slog.Error("password_reset_account_unlock_failed", "username", username, "error", err)
		return userError(msgResetUnlockFailed)
	}

	slog.Info("password_reset_account_unlocked", "username", username)

	return nil
}
