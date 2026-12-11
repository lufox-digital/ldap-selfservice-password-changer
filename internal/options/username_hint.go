package options

// DefaultUsernameExample is the username the hints of the username fields
// give as an example when BRANDING_USERNAME_EXAMPLE is unset.
const DefaultUsernameExample = "firstname.lastname"

// usernameExample returns the configured example, or DefaultUsernameExample
// for an Opts that never went through ParseArgs.
func (o *Opts) usernameExample() string {
	if o.UsernameExample == nil {
		return DefaultUsernameExample
	}

	return *o.UsernameExample
}

// UsernameHint is the hint below a field that takes a username. Without an
// example it only names what the field takes: a directory whose usernames
// follow no single pattern is better served by no example than a wrong one.
func (o *Opts) UsernameHint() string {
	example := o.usernameExample()
	if example == "" {
		return "Your network username."
	}

	return "Your network username, for example " + example + "."
}

// UsernameOrEmailHint is the hint below a field that takes an email address
// or a username.
func (o *Opts) UsernameOrEmailHint() string {
	example := o.usernameExample()
	if example == "" {
		return "Your email address, or your network username."
	}

	return "Your email address, or your network username, for example " + example + "."
}
