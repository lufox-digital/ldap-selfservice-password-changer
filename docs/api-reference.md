# API Reference

## JSON-RPC API

### Endpoint

```
POST /api/rpc
Content-Type: application/json
```

### Request Format

```typescript
{
  "method": string,         // RPC method name
  "params": string[],       // Method parameters
  "turnstileToken"?: string // Cloudflare Turnstile token when Turnstile is enabled
}
```

### Response Format

```typescript
{
  "success": boolean,  // Operation success status
  "data": string[]     // Response data or error messages
}
```

## Available Methods

### change-password

Changes a user's password in the LDAP/ActiveDirectory server.

#### Request

```json
{
  "method": "change-password",
  "params": [
    "username", // sAMAccountName
    "currentPassword", // Current password for authentication
    "newPassword" // New password to set
  ],
  "turnstileToken": "<turnstile-token>" // Cloudflare Turnstile token when Turnstile is enabled
}
```

#### Successful Response

```json
{
  "success": true,
  "data": ["password changed successfully"]
}
```

**HTTP Status**: 200 OK

#### Error Responses

##### Validation Errors

```json
{
  "success": false,
  "data": ["error message"]
}
```

**HTTP Status**: 422 Unprocessable Content

**Common Validation Errors**:

- `"Enter your username."`
- `"Enter your current password."`
- `"Enter a new password."`
- `"Choose a new password that is different from your current one."`
- `"The new password must be at least {N} characters long."`
- `"The new password must not be longer than 128 characters."`
- `"The new password must contain at least {N} number(s)."`
- `"The new password must contain at least {N} symbol(s)."`
- `"The new password must contain at least {N} uppercase letter(s)."`
- `"The new password must contain at least {N} lowercase letter(s)."`
- `"The new password must not contain your username."`
- `"Choose a new password that is not in the hint."`

##### Rate Limit Error

The per-IP limiter answers before the request is processed.

```json
{
  "success": false,
  "data": ["Too many password change attempts from your network. Try again later."]
}
```

**HTTP Status**: 429 Too Many Requests

##### Turnstile Verification Error

When Cloudflare Turnstile protection is enabled, a missing or invalid `turnstileToken`, or a failure to verify the token with Cloudflare, causes the request to fail closed.

```json
{
  "success": false,
  "data": ["The security check failed. Reload the page and try again."]
}
```

**HTTP Status**: 403 Forbidden

##### Directory Errors

```json
{
  "success": false,
  "data": [
    "We could not change your password. Check your username and current password and try again. If they are correct, the new password may not meet your organization's password rules, or the service may be unavailable; contact your administrator if this keeps happening."
  ]
}
```

**HTTP Status**: 422 Unprocessable Content, or 503 Service Unavailable when the directory could not be reached

Every error of the directory change returns this one text: a wrong current password, an unknown user, a policy violation on the server, a misconfigured directory and an unreachable one. Several of these can only occur after the user was found, so a separate text for them would reveal which accounts exist. The status is 422 for everything the directory answered, in the user lookup and in the change, including refusals caused by its configuration (for example "unwilling to perform" without a TLS layer). It is 503 only when no answer came: the connection was refused or its dial timed out, the TLS handshake failed (for example an expired or untrusted certificate), the connection closed before the answer, or a packet could not be read (go-ldap result code 200, `ErrorNetwork`, or a network error from Go's `net` package). Any other failure of the change, including one on the application side such as Active Directory configured without LDAPS, answers 422; its cause is only in the log. Neither the text nor the status reveals whether the user exists; the response time still can, because an unknown user fails at the directory lookup and a known one goes on to the change. A directory outage between the lookup and the change gives a known user 503. The cause is logged as `password_change_failed`. A reset that the directory refuses answers the same way with its own text, logged as `password_reset_failed`.

##### Invalid Method

```json
{
  "success": false,
  "data": ["The request was not understood. Reload the page and try again."]
}
```

**HTTP Status**: 400 Bad Request

##### Malformed Request

A body that is not valid JSON, or a call with the wrong number of parameters, returns:

```json
{
  "success": false,
  "data": ["The request was incomplete. Reload the page and try again."]
}
```

**HTTP Status**: 400 Bad Request

## Implementation Details

### Backend Validation Flow

**Location**: internal/rpchandler/change_password.go:18-72

```go
func (c *Handler) changePassword(params []string) ([]string, error) {
  // 1. Validate parameter count
  if len(params) != 3 {
    return nil, ErrInvalidArgumentCount
  }

  // 2. Extract parameters
  sAMAccountName := params[0]
  currentPassword := params[1]
  newPassword := params[2]

  // 3. Empty field validation
  // 4. Password match validation
  // 5. Length validation (c.opts.MinLength)
  // 6. Number validation (validators.MinNumbersInString)
  // 7. Symbol validation (validators.MinSymbolsInString)
  // 8. Uppercase validation (validators.MinUppercaseLettersInString)
  // 9. Lowercase validation (validators.MinLowercaseLettersInString)
  // 10. Username inclusion check (optional, based on c.opts.PasswordCanIncludeUsername)
  // 11. Hint check (c.opts.PasswordHint)
  // 12. LDAP password change operation

  return []string{"password changed successfully"}, nil
}
```

### Frontend Implementation

**Location**: internal/web/static/js/app.ts:134-188

```typescript
form.onsubmit = async (e) => {
  e.preventDefault();

  // 1. Collect form values
  const [username, oldPassword, newPassword] = fields.map((f) => f.getValue());

  // 2. Validate all fields
  const hasErrors = fields.map(({ validate }) => validate()).some((e) => e === true);
  if (hasErrors) return;

  // 3. Disable form during submission
  toggleFields(false);

  // 4. Make RPC request
  const res = await fetch("/api/rpc", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      method: "change-password",
      params: [username, oldPassword, newPassword],
      turnstileToken
    })
  });

  // 5. Handle response
  if (!res.ok) {
    // Display error
  } else {
    // Show success state
    form.style.display = "none";
    successContainer.style.display = "block";
  }
};
```

## Validation Rules

### Password Requirements

All validation rules are configurable via environment variables or command-line flags:

| Requirement        | Config Variable                                                     | Default | Backend Validator                                                         | Frontend Validator                     |
| ------------------ | ------------------------------------------------------------------- | ------- | ------------------------------------------------------------------------- | -------------------------------------- |
| Minimum Length     | `MIN_LENGTH` / `--min-length`                                       | 8       | `len(utf16.Encode([]rune(password))) >= minLength`                        | `mustBeLongerThan(n)`                  |
| Minimum Numbers    | `MIN_NUMBERS` / `--min-numbers`                                     | 1       | `MinNumbersInString`                                                      | `mustIncludeNumbers(n)`                |
| Minimum Symbols    | `MIN_SYMBOLS` / `--min-symbols`                                     | 1       | `MinSymbolsInString`                                                      | `mustIncludeSymbols(n)`                |
| Minimum Uppercase  | `MIN_UPPERCASE` / `--min-uppercase`                                 | 1       | `MinUppercaseLettersInString`                                             | `mustIncludeUppercase(n)`              |
| Minimum Lowercase  | `MIN_LOWERCASE` / `--min-lowercase`                                 | 1       | `MinLowercaseLettersInString`                                             | `mustIncludeLowercase(n)`              |
| Username Exclusion | `PASSWORD_CAN_INCLUDE_USERNAME` / `--password-can-include-username` | false   | `!strings.Contains(strings.ToLower(password), strings.ToLower(username))` | `mustNotIncludeUsername` (conditional) |
| Hint Exclusion     | `PASSWORD_HINT` / `--password-hint`                                 | empty   | `!containsFold(hint, password)`                                           | none, the server answers               |

### Symbol Character Set

**ASCII Ranges** (matching implementation in validators.go:14-23 and validators.ts:1-23):

- `!` to `/` (ASCII 33-47): `! " # $ % & ' ( ) * + , - . /`
- `:` to `@` (ASCII 58-64): `: ; < = > ? @`
- `[` to `` ` `` (ASCII 91-96): `[ \ ] ^ \_ \``
- `{` to `~` (ASCII 123-126): `{ | } ~`

**Total Special Characters**: 32 symbols

### Cross-Field Validations

**Frontend Only**:

- `mustMatchNewPassword`: Ensures password confirmation matches new password
- `mustNotMatchCurrentPassword`: Prevents reusing current password

**Backend**:

- Implicitly validates via LDAP authentication (current password must be correct)

## Error Handling

### Client-Side Error Display

**Location**: internal/web/static/js/app.ts:76-91

Errors are displayed below each input field in real-time:

- Red border around input container
- Error messages in 14px red text (`text-sm text-error-dark`, `dark:text-error-light` in dark mode)
- Submitting with errors is blocked: every field shows its errors, and the error summary at the top of the form lists them and receives focus

### Server-Side Error Response

**Location**: internal/rpchandler/handler.go (`respond`, `statusFor`)

All errors are wrapped in the same JSON-RPC response format, with the message as the only element of `data`:

```go
return sendErrorResponse(c, statusFor(err), err.Error())
```

`statusFor` answers 400 for a call with the wrong number of parameters, 422 for an input error (an empty field, a new password that breaks a rule, an invalid or expired reset link) and for every failure of the directory change or reset that is not a network failure, 503 when the directory could not be reached for that change or reset, and 500 for everything else (for example a reset whose service account cannot connect at all).

## Security Considerations

### Authentication

- Current password required for all password change operations
- LDAP server performs authentication (no password storage in application)
- Password transmitted via HTTPS (enforced by LDAPS requirement)

### Authorization

- Users can only change their own password
- Readonly LDAP user has minimal permissions (read-only access)
- No administrative privileges exposed via API

### Input Validation

- Request body size limited to 4KB (main.go:31)
- All parameters validated before LDAP operation
- No SQL injection risk (LDAP-based, not SQL)
- XSS protection via proper input handling

### Transport Security

- LDAPS (LDAP over SSL/TLS) required for ActiveDirectory
- HTTPS recommended for web frontend
- Credentials never logged or stored

## Performance Considerations

### Compression

**Location**: main.go:34-36

All responses compressed with Brotli:

```go
app.Use(compress.New(compress.Config{
  Level: compress.LevelBestSpeed,
}))
```

### Caching

**Location**: `buildApp` in main.go, `internal/web/static/version.go`

Scripts and stylesheets (`js/*.js`, `*.css`, the companion files) are referenced as `/static/v/<version>/<file>`, where `<version>` is a hash of their embedded content. Requests under the running build's version get `Cache-Control: public, max-age=31536000, immutable`. Requests under any other version get the current file with `Cache-Control: no-cache`, so a page from another build during a rolling deploy still loads. All other files under `/static/` get `Cache-Control: public, max-age=86400`.

The first rolling deploy of a build that introduces `/static/v/` needs sticky sessions or a single instance: an older instance has no versioned route and answers 404, and the page's submit button then stays disabled.

### Body Limits

**Location**: main.go:29-32

Request size limited to prevent abuse:

```go
app := fiber.New(fiber.Config{
  BodyLimit: 4 * 1024, // 4KB
})
```

## Testing

### Manual Testing

```bash
# Successful password change
curl -X POST http://localhost:3000/api/rpc \
  -H "Content-Type: application/json" \
  -d '{
    "method": "change-password",
    "params": ["testuser", "OldPass123!", "NewPass456!"]
  }'

# Expected response:
# {"success":true,"data":["password changed successfully"]}

# Validation error (password too short)
curl -X POST http://localhost:3000/api/rpc \
  -H "Content-Type: application/json" \
  -d '{
    "method": "change-password",
    "params": ["testuser", "OldPass123!", "short"]
  }'

# Expected response:
# {"success":false,"data":["The new password must be at least 8 characters long."]}

# Method not found
curl -X POST http://localhost:3000/api/rpc \
  -H "Content-Type: application/json" \
  -d '{
    "method": "invalid-method",
    "params": []
  }'

# Expected response:
# {"success":false,"data":["The request was not understood. Reload the page and try again."]}
```

### Integration Testing

No integration tests currently implemented. See [Testing Guide](testing-guide.md) for recommendations.

## Related Documentation

- [Architecture Patterns](architecture-patterns.md) - Design decisions and patterns
- [Development Guide](development-guide.md) - Setup and workflow
- [Testing Guide](testing-guide.md) - Testing strategies
- [Component Reference](component-reference.md) - Detailed component documentation

---

_Generated by /sc:index on 2025-10-04_
