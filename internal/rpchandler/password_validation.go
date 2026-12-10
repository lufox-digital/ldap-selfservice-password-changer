package rpchandler

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
	"github.com/netresearch/ldap-selfservice-password-changer/internal/validators"
)

// MaxPasswordLength defines the maximum allowed password length for LDAP systems.
const MaxPasswordLength = 128 // LDAP typical maximum.

func pluralize(word string, amount uint) string {
	if amount == 1 {
		return word
	}

	return word + "s"
}

// ValidateNewPassword validates a new password against configured requirements.
func ValidateNewPassword(password, username string, opts *options.Opts) error {
	// Lengths count UTF-16 code units, as the browser's minimum-length check
	// does (String length in validators.ts), so a password that meets the
	// checklist's minimum is not refused here for being too short. That equals
	// the character count except for characters outside the Basic Multilingual
	// Plane, such as emoji, which count twice. The browser has no maximum.
	length := len(utf16.Encode([]rune(password)))

	// Check minimum length.
	if uint(length) < opts.MinLength {
		return userError(fmt.Sprintf(
			"The new password must be at least %d characters long.",
			opts.MinLength,
		))
	}

	// Check maximum length.
	if length > MaxPasswordLength {
		return userError(fmt.Sprintf(
			"The new password must not be longer than %d characters.",
			MaxPasswordLength,
		))
	}

	// Check minimum numbers.
	if !validators.MinNumbersInString(password, opts.MinNumbers) {
		return userError(fmt.Sprintf(
			"The new password must contain at least %d %s.",
			opts.MinNumbers,
			pluralize("number", opts.MinNumbers),
		))
	}

	// Check minimum symbols.
	if !validators.MinSymbolsInString(password, opts.MinSymbols) {
		return userError(fmt.Sprintf(
			"The new password must contain at least %d %s.",
			opts.MinSymbols,
			pluralize("symbol", opts.MinSymbols),
		))
	}

	// Check minimum uppercase letters.
	if !validators.MinUppercaseLettersInString(password, opts.MinUppercase) {
		return userError(fmt.Sprintf(
			"The new password must contain at least %d uppercase %s.",
			opts.MinUppercase,
			pluralize("letter", opts.MinUppercase),
		))
	}

	// Check minimum lowercase letters.
	if !validators.MinLowercaseLettersInString(password, opts.MinLowercase) {
		return userError(fmt.Sprintf(
			"The new password must contain at least %d lowercase %s.",
			opts.MinLowercase,
			pluralize("letter", opts.MinLowercase),
		))
	}

	// Check username inclusion if configured.
	if !opts.PasswordCanIncludeUsername &&
		username != "" &&
		strings.Contains(strings.ToLower(password), strings.ToLower(username)) {
		return userError(msgPasswordHasUsername)
	}

	return nil
}
