package rpchandler

import (
	"net/http"
	"testing"

	goldap "github.com/go-ldap/ldap/v3"
	ldap "github.com/netresearch/simple-ldap-go"
)

// An unknown user fails at the lookup and a known user at the password write.
// Both must answer with the same status and the same body, or the response
// tells which accounts exist (#765).
func TestChangeFailureHidesWhetherTheUserExists(t *testing.T) {
	t.Parallel()

	body := `{"method":"change-password","params":["someone","OldPass123!","NewPass456!"]}`
	unknown := postRPC(t, newGuardApp(handlerWithDirectory(lookupFailed(ldap.ErrUserNotFound))()), body)
	known := postRPC(t, newGuardApp(handlerWithDirectory(changeRefused(goldap.LDAPResultUnwillingToPerform))()), body)

	if unknown.status != http.StatusUnprocessableEntity {
		t.Errorf("unknown user: status = %d, want %d", unknown.status, http.StatusUnprocessableEntity)
	}
	if unknown.status != known.status || unknown.body != known.body {
		t.Errorf("unknown user: %d %s; known user refused at the write: %d %s",
			unknown.status, unknown.body, known.status, known.body)
	}
}
