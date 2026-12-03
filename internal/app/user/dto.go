package user

import (
	user "github.com/nevinmanoj/bhavana-backend/internal/domain/user"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

type LoginUserRequest struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type CreateUserRequest struct {
	Email    string        `json:"email" validate:"required,email"`
	Password string        `json:"password" validate:"required,min=6"`
	Name     string        `json:"name" validate:"required"`
	Role     rbac.UserRole `json:"role" validate:"required,user_role"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6"`
}

type SetUserPasswordRequest struct {
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

type UserSchoolLinkResponse struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type UserEventLinkResponse struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	// true when the event is past setup, so deleting the judge leaves them on it
	StaysAssigned bool `json:"stays_assigned"`
}

type UserLinksResponse struct {
	School *UserSchoolLinkResponse `json:"school"`
	Events []UserEventLinkResponse `json:"events"`
}

func ToUserLinksResponse(l *user.UserLinks) UserLinksResponse {
	resp := UserLinksResponse{Events: make([]UserEventLinkResponse, len(l.Events))}
	if l.School != nil {
		resp.School = &UserSchoolLinkResponse{ID: l.School.ID, Name: l.School.Name, Status: string(l.School.Status)}
	}
	for i, e := range l.Events {
		resp.Events[i] = UserEventLinkResponse{ID: e.ID, Title: e.Title, Status: string(e.Status), StaysAssigned: e.StaysAssigned()}
	}
	return resp
}

type LoginUserResponse struct {
	UserResponse
	Token string `json:"token"`
}

type UserResponse struct {
	ID    int64         `json:"id"`
	Email string        `json:"email"`
	Name  string        `json:"name"`
	Role  rbac.UserRole `json:"role"`
	// false for a registered school admin still waiting for acceptance;
	// the hash itself is never serialized
	HasPassword bool `json:"has_password"`
}

func ToUserResponse(u *user.User) UserResponse {
	return UserResponse{
		ID:          u.ID,
		Email:       u.Email,
		Name:        u.Name,
		Role:        u.Role,
		HasPassword: u.PasswordHash != "",
	}
}
func ToLoginUserResponse(u *user.User, token string) LoginUserResponse {
	return LoginUserResponse{
		UserResponse: ToUserResponse(u),
		Token:        token,
	}
}
