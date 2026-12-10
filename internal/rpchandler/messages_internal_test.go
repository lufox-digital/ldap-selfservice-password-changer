package rpchandler

import (
	"errors"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

// userFacingMessages lists every error text the forms show.
var userFacingMessages = []string{
	msgUsernameRequired,
	msgCurrentPasswordEmpty,
	msgNewPasswordEmpty,
	msgPasswordUnchanged,
	msgPasswordHasUsername,
	msgBadRequest,
	msgUnknownMethod,
	msgResetDisabled,
	msgResetUnavailable,
	msgResetFailed,
	msgResetButLocked,
	msgChangeRateLimited,
	msgResetRateLimited,
	msgChangeFailed,
	msgDirectoryUnavailable,
	msgInvalidResetLink,
	msgTurnstileVerificationFailed,
}

// assertSentence checks that a text reads as a sentence for the user rather
// than as a log line: a capital first letter and a final full stop.
func assertSentence(t *testing.T, msg string) {
	t.Helper()

	if msg == "" {
		t.Fatal("empty message")
	}

	if first, _ := utf8.DecodeRuneInString(msg); !unicode.IsUpper(first) {
		t.Errorf("%q does not start with a capital letter", msg)
	}

	if msg[len(msg)-1] != '.' {
		t.Errorf("%q does not end with a full stop", msg)
	}
}

func TestUserFacingMessagesAreSentences(t *testing.T) {
	t.Parallel()

	for _, msg := range userFacingMessages {
		assertSentence(t, msg)
	}
}

func TestPasswordRuleMessagesAreSentences(t *testing.T) {
	t.Parallel()

	opts := &options.Opts{
		MinLength:    8,
		MinNumbers:   1,
		MinSymbols:   1,
		MinUppercase: 1,
		MinLowercase: 1,
	}

	for _, password := range []string{
		"Sh1!",
		string(make([]byte, MaxPasswordLength+1)),
		"Password!",
		"Password1",
		"password1!",
		"PASSWORD1!",
		"Alice-Secret1!",
	} {
		err := ValidateNewPassword(password, "alice", opts)
		if err == nil {
			t.Fatalf("%q: expected a rule violation", password)
		}

		assertSentence(t, err.Error())
	}
}

func TestErrInvalidArgumentCountKeepsItsIdentity(t *testing.T) {
	t.Parallel()

	_, err := (&Handler{}).changePassword([]string{"only-one"})
	if !errors.Is(err, ErrInvalidArgumentCount) {
		t.Fatalf("got %v, want ErrInvalidArgumentCount", err)
	}

	if err.Error() != msgBadRequest {
		t.Errorf("got %q, want %q", err.Error(), msgBadRequest)
	}

	// Another error with the same text is not the sentinel.
	if errors.Is(userError(msgBadRequest), ErrInvalidArgumentCount) {
		t.Error("errors.Is matches ErrInvalidArgumentCount by its text, not by identity")
	}
}
