package options

// UsernameHint is the hint below a field that takes a username. Without an
// example (BRANDING_USERNAME_EXAMPLE unset or empty, the default) it only names
// what the field takes: a directory whose usernames follow no single pattern is
// better served by no example than a wrong one.
func (o *Opts) UsernameHint() string {
	if o.UsernameExample == "" {
		return "Your network username."
	}

	return "Your network username, for example " + o.UsernameExample + "."
}

// UsernameOrEmailHint is the hint below a field that takes an email address
// or a username.
func (o *Opts) UsernameOrEmailHint() string {
	if o.UsernameExample == "" {
		return "Your email address, or your network username."
	}

	return "Your email address, or your network username, for example " + o.UsernameExample + "."
}
