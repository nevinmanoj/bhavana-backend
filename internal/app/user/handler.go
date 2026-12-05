package user

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
	"github.com/go-playground/validator/v10"
	. "github.com/nevinmanoj/bhavana-backend/api"
	user "github.com/nevinmanoj/bhavana-backend/internal/domain/user"
	"github.com/nevinmanoj/bhavana-backend/internal/middleware"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
	"github.com/nevinmanoj/bhavana-backend/internal/util"
)

type UserHandler struct {
	service   user.UserService
	validator *validator.Validate
}

func NewUserHandler(s user.UserService, v *validator.Validate) *UserHandler {
	return &UserHandler{service: s, validator: v}
}
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")
	var resp any
	q := r.URL.Query()

	filter, errresp := parseUserFilter(q)
	if errresp != nil {
		json.NewEncoder(w).Encode(errresp)
		return
	}
	users, err := h.service.GetAllUsers(ctx, filter)
	if err != nil {
		resp = GetUserDomainErrorResponse(err)
	} else {

		userResponses := make([]UserResponse, len(users))
		for i, u := range users {
			userResponses[i] = ToUserResponse(&u)
		}
		resp = GetAllResponsePage[UserResponse]{
			StatusCode: 200,
			Message:    "Users fetched successfully",
			Data:       userResponses,
		}
	}
	json.NewEncoder(w).Encode(resp)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userIdStr := chi.URLParam(r, "userId")
	w.Header().Set("Content-Type", "application/json")
	var resp any
	userId, err := strconv.ParseInt(userIdStr, 10, 64)
	if err != nil {
		resp = GetUserDomainErrorResponse(err)
		json.NewEncoder(w).Encode(resp)
		return
	}
	result, err := h.service.GetUserByID(ctx, userId)
	if err != nil {
		resp = GetUserDomainErrorResponse(err)
	} else {
		userResponse := ToUserResponse(result)
		resp = GetResponsePage[UserResponse]{
			StatusCode: 200,
			Message:    "User fetched successfully",
			Data:       userResponse,
		}
	}

	json.NewEncoder(w).Encode(resp)
}

// GetMe returns the profile of the currently authenticated user, derived from
// the JWT rather than anything the client claims. The UI uses this to validate
// the session it persists to localStorage instead of trusting that blindly.
func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.ContextUserID).(int64)
	w.Header().Set("Content-Type", "application/json")
	var resp any
	result, err := h.service.GetUserByID(ctx, userID)
	if err != nil {
		resp = GetUserDomainErrorResponse(err)
	} else {
		resp = GetResponsePage[UserResponse]{
			StatusCode: 200,
			Message:    "Current user fetched successfully",
			Data:       ToUserResponse(result),
		}
	}
	json.NewEncoder(w).Encode(resp)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateUserRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	w.Header().Set("Content-Type", "application/json")
	if err := dec.Decode(&req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "invalid JSON body",
		})
		return
	}

	if err := h.validator.Struct(req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    err.Error(),
		})
		return
	}
	var email string = req.Email
	var password string = req.Password
	var name string = req.Name
	var role rbac.UserRole = req.Role
	var token = r.Header.Get("Authorization")
	userToCreate := &user.User{
		Email: email,
		Name:  name,
		Role:  role,
	}
	err := h.service.CreateUser(ctx, userToCreate, password, token)
	if err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusInternalServerError,
			Message:    err.Error(),
		})
		return
	}
	userResponse := ToUserResponse(userToCreate)
	json.NewEncoder(w).Encode(PostResponsePage[UserResponse]{
		Message:    "User created successfully",
		Data:       userResponse,
		StatusCode: http.StatusCreated,
	})
}
const forgotPasswordMessage = "If an account exists for this email, we've sent a link to reset your password."

// ForgotPassword answers the same way whatever the email, so it can't be used
// to find out which accounts exist. The email itself goes out in the background.
func (h *UserHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req ForgotPasswordRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "invalid JSON body",
		})
		return
	}
	req.Email = util.NormalizeEmail(req.Email)
	if err := h.validator.Struct(req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "Please enter a valid email address.",
		})
		return
	}
	h.service.ForgotPassword(req.Email)
	json.NewEncoder(w).Encode(PostResponsePage[any]{
		Message:    forgotPasswordMessage,
		StatusCode: http.StatusOK,
	})
}

func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")
	var req ResetPasswordRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "invalid JSON body",
		})
		return
	}
	if err := h.validator.Struct(req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    err.Error(),
		})
		return
	}
	if err := h.service.ResetPassword(ctx, req.Token, req.NewPassword); err != nil {
		json.NewEncoder(w).Encode(GetUserDomainErrorResponse(err))
		return
	}
	json.NewEncoder(w).Encode(PostResponsePage[any]{
		Message:    "Password changed",
		StatusCode: http.StatusOK,
	})
}

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.ContextUserID).(int64)
	w.Header().Set("Content-Type", "application/json")
	var req ChangePasswordRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "invalid JSON body",
		})
		return
	}
	if err := h.validator.Struct(req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    err.Error(),
		})
		return
	}
	if err := h.service.ChangePassword(ctx, userID, req.CurrentPassword, req.NewPassword); err != nil {
		json.NewEncoder(w).Encode(GetUserDomainErrorResponse(err))
		return
	}
	json.NewEncoder(w).Encode(PutResponsePage[any]{
		Message:    "Password changed",
		StatusCode: http.StatusOK,
	})
}

// SetUserPassword lets an admin set a new password for a judge or school admin.
func (h *UserHandler) SetUserPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")
	userID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "invalid user id",
		})
		return
	}
	var req SetUserPasswordRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "invalid JSON body",
		})
		return
	}
	if err := h.validator.Struct(req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "Password must be at least 6 characters.",
		})
		return
	}
	if err := h.service.SetUserPassword(ctx, userID, req.NewPassword); err != nil {
		json.NewEncoder(w).Encode(GetUserDomainErrorResponse(err))
		return
	}
	json.NewEncoder(w).Encode(PutResponsePage[any]{
		Message:    "Password changed",
		StatusCode: http.StatusOK,
	})
}

// GetUserLinks returns what deleting the user would touch: their school and
// the events they judge.
func (h *UserHandler) GetUserLinks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")
	userID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "invalid user id",
		})
		return
	}
	links, err := h.service.GetUserLinks(ctx, userID)
	if err != nil {
		json.NewEncoder(w).Encode(GetUserDomainErrorResponse(err))
		return
	}
	json.NewEncoder(w).Encode(GetResponsePage[UserLinksResponse]{
		StatusCode: http.StatusOK,
		Message:    "User links fetched successfully",
		Data:       ToUserLinksResponse(links),
	})
}

// DeleteUser soft-deletes a user. The acting admin comes from the token.
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")
	userID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "invalid user id",
		})
		return
	}
	actorID := ctx.Value(middleware.ContextUserID).(int64)
	if err := h.service.DeleteUser(ctx, actorID, userID); err != nil {
		json.NewEncoder(w).Encode(GetUserDomainErrorResponse(err))
		return
	}
	json.NewEncoder(w).Encode(DeleteResponsePage{
		StatusCode: http.StatusOK,
		Message:    "User deleted",
	})
}

func (h *UserHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req LoginUserRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	w.Header().Set("Content-Type", "application/json")
	if err := dec.Decode(&req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "invalid JSON body1",
		})
		return
	}
	if err := h.validator.Struct(req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    err.Error(),
		})
		return
	}

	var email string = req.Email
	var password string = req.Password

	token, user, err := h.service.LoginUser(ctx, email, password)
	if err != nil {
		resp := GetUserDomainErrorResponse(err)
		json.NewEncoder(w).Encode(resp)
		return
	}
	logingResponse := ToLoginUserResponse(user, token)

	json.NewEncoder(w).Encode(PostResponsePage[LoginUserResponse]{
		Message:    "User logged in successfully",
		Data:       logingResponse,
		StatusCode: http.StatusCreated,
	})
}
