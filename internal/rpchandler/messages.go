package rpchandler

// userError is an error whose text is shown to the user as it is. The texts
// are sentences in the user's language that say what to do next; details for
// the operator go to the log instead.
type userError string

func (e userError) Error() string { return string(e) }

// Texts of the errors the forms show. An unknown user and a wrong current
// password share msgChangeFailed, so the text of the response does not reveal
// which accounts exist. The response time still can; see msgChangeFailed.
const (
	msgUsernameRequired = "Enter your username."
	// #nosec G101 -- prompt text, not a credential
	msgCurrentPasswordEmpty = "Enter your current password."
	msgNewPasswordEmpty     = "Enter a new password."
	// #nosec G101 -- prompt text, not a credential
	msgPasswordUnchanged   = "Choose a new password that is different from your current one."
	msgPasswordHasUsername = "The new password must not contain your username."
	msgBadRequest          = "The request was incomplete. Reload the page and try again."
	msgUnknownMethod       = "The request was not understood. Reload the page and try again."
	msgResetDisabled       = "Password reset is not available here. Contact your administrator."
	msgResetUnavailable    = "Password reset is not set up correctly on this server. " +
		"Contact your administrator."
	msgResetFailed = "We could not reset your password. " +
		"The new password may not meet your organization's password rules; " +
		"choose a different one, or contact your administrator if this keeps happening."
	// MsgResetButLocked is exported because the reset page renders it to
	// recognize this outcome, which uses up the link.
	MsgResetButLocked = "Your password has been reset, but your account is still locked. " +
		"Contact your administrator to unlock it."
	msgChangeRateLimited = "Too many password change attempts from your network. Try again later."
	msgResetRateLimited  = "Too many password reset attempts from your network. Try again later."
)
