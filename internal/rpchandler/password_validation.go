package rpchandler

import (
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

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

func errPasswordTooLong() error {
	return inputError(fmt.Sprintf(
		"The new password must not be longer than %d characters.",
		MaxPasswordLength,
	))
}

// containsFold reports whether part stands in text, in any upper or lower case.
// A comparison of strings.ToLower results misses letters with two lower-case
// forms, such as the Greek sigma.
func containsFold(text, part string) bool {
	runes, length := []rune(text), utf8.RuneCountInString(part)
	for start := 0; start+length <= len(runes); start++ {
		if strings.EqualFold(string(runes[start:start+length]), part) {
			return true
		}
	}

	return false
}

// ValidateNewPassword validates a new password against configured requirements.
func ValidateNewPassword(password, username string, opts *options.Opts) error {
	// Lengths count UTF-16 code units, as the browser's minimum-length check
	// does (String length in validators.ts), so a password that meets the
	// checklist's minimum is not refused here for being too short. That equals
	// the character count except for characters outside the Basic Multilingual
	// Plane, such as emoji, which count twice. The browser has no maximum.
	//
	// A UTF-16 code unit takes at most 3 bytes of UTF-8 (a surrogate pair, two
	// units, takes 4; an invalid byte becomes U+FFFD, one unit per byte), so
	// more than 3*MaxPasswordLength bytes means more than MaxPasswordLength
	// units. Such input is refused before the conversion, which allocates in
	// proportion to it.
	if len(password) > 3*MaxPasswordLength {
		return errPasswordTooLong()
	}
	length := len(utf16.Encode([]rune(password)))

	// Check minimum length.
	if uint(length) < opts.MinLength {
		return inputError(fmt.Sprintf(
			"The new password must be at least %d characters long.",
			opts.MinLength,
		))
	}

	// Check maximum length.
	if length > MaxPasswordLength {
		return errPasswordTooLong()
	}

	// Check minimum numbers.
	if !validators.MinNumbersInString(password, opts.MinNumbers) {
		return inputError(fmt.Sprintf(
			"The new password must contain at least %d %s.",
			opts.MinNumbers,
			pluralize("number", opts.MinNumbers),
		))
	}

	// Check minimum symbols.
	if !validators.MinSymbolsInString(password, opts.MinSymbols) {
		return inputError(fmt.Sprintf(
			"The new password must contain at least %d %s.",
			opts.MinSymbols,
			pluralize("symbol", opts.MinSymbols),
		))
	}

	// Check minimum uppercase letters.
	if !validators.MinUppercaseLettersInString(password, opts.MinUppercase) {
		return inputError(fmt.Sprintf(
			"The new password must contain at least %d uppercase %s.",
			opts.MinUppercase,
			pluralize("letter", opts.MinUppercase),
		))
	}

	// Check minimum lowercase letters.
	if !validators.MinLowercaseLettersInString(password, opts.MinLowercase) {
		return inputError(fmt.Sprintf(
			"The new password must contain at least %d lowercase %s.",
			opts.MinLowercase,
			pluralize("letter", opts.MinLowercase),
		))
	}

	// Check username inclusion if configured.
	if !opts.PasswordCanIncludeUsername &&
		username != "" &&
		strings.Contains(strings.ToLower(password), strings.ToLower(username)) {
		return inputError(msgPasswordHasUsername)
	}

	// Everybody can read the hint, so an example in it is no secret.
	if password != "" && containsFold(opts.PasswordHint, password) {
		return inputError(msgTakenFromHint)
	}

	return nil
}
