package user

import (
	"strings"
	"testing"

	user "github.com/nevinmanoj/bhavana-backend/internal/domain/user"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

func TestBuildUserQueryAlwaysSkipsDeletedUsers(t *testing.T) {
	for name, f := range map[string]user.UserFilter{
		"no filter":   {},
		"role filter": {Roles: []rbac.UserRole{rbac.UserRoleJudge}},
	} {
		q, args, err := buildUserQuery(`SELECT * FROM users u`, f)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.Contains(q, "u.deleted_at IS NULL") {
			t.Errorf("%s: query %q does not skip deleted users", name, q)
		}
		if len(args) != len(f.Roles) {
			t.Errorf("%s: got %d args, want %d", name, len(args), len(f.Roles))
		}
	}
}
