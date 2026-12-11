package user

import (
	"context"
	"testing"

	"github.com/nevinmanoj/bhavana-backend/internal/auth"

	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

func TestCheckPasswordSettable(t *testing.T) {
	tests := []struct {
		role rbac.UserRole
		want error
	}{
		{rbac.UserRoleAdmin, ErrCannotResetAdminPassword},
		{rbac.UserRoleJudge, nil},
		{rbac.UserRoleSchoolAdmin, nil},
		{rbac.UserRoleCoordinator, nil},
	}
	for _, tt := range tests {
		if got := checkPasswordSettable(&User{Role: tt.role}); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.role, got, tt.want)
		}
	}
}

func TestCheckDeletable(t *testing.T) {
	const actor = 1
	tests := []struct {
		name         string
		target       User
		activeAdmins int
		want         error
	}{
		{"yourself", User{ID: actor, Role: rbac.UserRoleAdmin}, 3, ErrCannotDeleteSelf},
		{"last admin", User{ID: 2, Role: rbac.UserRoleAdmin}, 1, ErrLastAdmin},
		{"another admin", User{ID: 2, Role: rbac.UserRoleAdmin}, 2, nil},
		{"judge", User{ID: 3, Role: rbac.UserRoleJudge}, 0, nil},
		{"school admin", User{ID: 4, Role: rbac.UserRoleSchoolAdmin}, 0, nil},
	}
	for _, tt := range tests {
		if got := checkDeletable(actor, &tt.target, tt.activeAdmins); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestEventLinkStaysAssigned(t *testing.T) {
	for status, want := range map[core.EventStatus]bool{
		core.EventStatusDraft:              false,
		core.EventStatusPreparing:          false,
		core.EventStatusRegistrationOpen:   true,
		core.EventStatusRegistrationClosed: true,
		core.EventStatusOpen:               true,
		core.EventStatusClosed:             true,
		core.EventStatusFinalized:          true,
	} {
		if got := (EventLink{Status: status}).StaysAssigned(); got != want {
			t.Errorf("%s: got %v, want %v", status, got, want)
		}
	}
}

// /users/register is public, so every role needs an admin's token. The
// refusals all come before the repository is touched, so none is needed here.
func TestCreateUserNeedsAdminToken(t *testing.T) {
	secret := []byte("test-secret")
	svc := &userService{jwtSecret: secret}
	token := func(role rbac.UserRole) string {
		tok, err := auth.GenerateToken(role, 1, "someone@example.com", secret)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	roles := []rbac.UserRole{rbac.UserRoleAdmin, rbac.UserRoleJudge, rbac.UserRoleSchoolAdmin, rbac.UserRoleCoordinator}
	callers := map[string]string{
		"anonymous":    "",
		"bad token":    "not-a-token",
		"coordinator":  token(rbac.UserRoleCoordinator),
		"school admin": token(rbac.UserRoleSchoolAdmin),
		"judge":        token(rbac.UserRoleJudge),
	}
	for _, role := range roles {
		for caller, tok := range callers {
			err := svc.CreateUser(context.Background(), &User{Email: "new@example.com", Role: role}, "password", tok)
			if err != ErrUnauthorized {
				t.Errorf("%s creating %s: got %v, want ErrUnauthorized", caller, role, err)
			}
		}
	}
}
