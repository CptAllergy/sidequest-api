package users

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cptallergy/sidequest-api/internal/lib/auth"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHandler_Create_Ok(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		user CreateUserRequest
	}{
		"generic username": {
			user: CreateUserRequest{
				Username: "username",
			},
		},
		"underscore username": {
			user: CreateUserRequest{
				Username: "a_username",
			},
		},
		"numbers username": {
			user: CreateUserRequest{
				Username: "username123",
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, service := setupHandler(t)
			service.On("Create", mock.Anything, mock.Anything, mock.Anything).
				Return(mockUser(), nil).
				Once()

			res := createRequest(t, h, true, tt.user)

			assert.Equal(t, http.StatusOK, res.Code)
			service.AssertExpectations(t)
		})
	}
}

func TestHandler_Create_BadRequest(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		user CreateUserRequest
	}{
		"missing username": {
			user: CreateUserRequest{
				Username: "",
			},
		},
		"short username": {
			user: CreateUserRequest{
				Username: "a",
			},
		},
		"long username": {
			user: CreateUserRequest{
				Username: "abcdefghijklmnopqrstuvwxyz0123456789",
			},
		},
		"hyphen username": {
			user: CreateUserRequest{
				Username: "user-name",
			},
		},
		"capitalized username": {
			user: CreateUserRequest{
				Username: "Username",
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, service := setupHandler(t)

			res := createRequest(t, h, true, tt.user)

			assert.Equal(t, http.StatusBadRequest, res.Code)
			service.AssertNotCalled(t, "Create")
		})
	}
}

func TestHandler_Create_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)

	res := createRequest(t, h,
		false,
		CreateUserRequest{
			Username: "username",
		})

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertNotCalled(t, "Create")
}

func TestHandler_Create_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Create", mock.Anything, mock.Anything, mock.Anything).
		Return(User{}, errors.New("some error")).
		Once()

	res := createRequest(t, h,
		true,
		CreateUserRequest{
			Username: "username",
		})

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_GetByUsername_Ok(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetByUsername", mock.Anything, "test_name").
		Return(mockUser(), nil).
		Once()

	res := getByUsernameRequest(t, h, true, "test_name")

	assert.Equal(t, http.StatusOK, res.Code)
	service.AssertExpectations(t)

	var userRes UserResponse
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &userRes))
	assert.Equal(t, "test_name", userRes.Username)
	assert.NotEmpty(t, userRes.Id)
}

func TestHandler_GetByUsername_NotFound(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetByUsername", mock.Anything, "test_name").
		Return(User{}, ErrNotFound).
		Once()

	res := getByUsernameRequest(t, h, true, "test_name")

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_GetByUsername_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetByUsername", mock.Anything, "test_name").
		Return(User{}, errors.New("some error")).
		Once()

	res := getByUsernameRequest(t, h, true, "test_name")

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_GetMe_Ok(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetById", mock.Anything, mock.Anything).
		Return(mockUser(), nil).
		Once()

	res := getMeRequest(t, h, true)

	assert.Equal(t, http.StatusOK, res.Code)
	service.AssertExpectations(t)

	var userRes UserResponse
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &userRes))
	assert.Equal(t, "test_name", userRes.Username)
	assert.NotEmpty(t, userRes.Id)
}

func TestHandler_GetMe_NotFound(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetById", mock.Anything, mock.Anything).
		Return(User{}, ErrNotFound).
		Once()

	res := getMeRequest(t, h, true)

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_GetMe_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)

	res := getMeRequest(t, h, false)

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertNotCalled(t, "GetById")
}

func TestHandler_GetMe_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetById", mock.Anything, mock.Anything).
		Return(User{}, errors.New("some error")).
		Once()

	res := getMeRequest(t, h, true)

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_Delete_Ok(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Delete", mock.Anything, "user-id").
		Return(nil).
		Once()

	res := deleteUserRequest(t, h, true)

	assert.Equal(t, http.StatusNoContent, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_Delete_NotFound(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Delete", mock.Anything, "user-id").
		Return(ErrNotFound).
		Once()

	res := deleteUserRequest(t, h, true)

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_Delete_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	res := deleteUserRequest(t, h, false)

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertNotCalled(t, "Delete")
}

func TestHandler_Delete_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Delete", mock.Anything, "user-id").
		Return(errors.New("some error")).
		Once()

	res := deleteUserRequest(t, h, true)

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_Update_Ok(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		user UpdateUserRequest
	}{
		"update username": {
			user: UpdateUserRequest{
				Username: new("test_username"),
			},
		},
		"update display name": {
			user: UpdateUserRequest{
				DisplayName: new("test_display_name"),
			},
		},
		"update bio": {
			user: UpdateUserRequest{
				Bio: new("test_bio"),
			},
		},
		"update avatar": {
			user: UpdateUserRequest{
				AvatarKey: new("test_avatar_key"),
			},
		},
		"remove bio": {
			user: UpdateUserRequest{
				Bio: new(""),
			},
		},
		"remove bio with space": {
			user: UpdateUserRequest{
				Bio: new(" "),
			},
		},
		"remove avatar": {
			user: UpdateUserRequest{
				AvatarKey: new(""),
			},
		},
		"remove avatar with space": {
			user: UpdateUserRequest{
				AvatarKey: new(" "),
			},
		},
		"update all fields": {
			user: UpdateUserRequest{
				Username:    new("test_username"),
				DisplayName: new("test_display_name"),
				Bio:         new("test_bio"),
				AvatarKey:   new("test_avatar_key"),
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, service := setupHandler(t)
			service.On("Update", mock.Anything, "user-id", mock.Anything).
				Return(mockUser(), nil).
				Once()

			res := updateUserRequest(t, h, true, tt.user)

			assert.Equal(t, http.StatusOK, res.Code)
			service.AssertExpectations(t)
		})
	}
}

func TestHandler_Update_BadRequest(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		user UpdateUserRequest
	}{
		"empty username": {
			user: UpdateUserRequest{
				Username: new(" "),
			},
		},
		"short username": {
			user: UpdateUserRequest{
				Username: new("a"),
			},
		},
		"long username": {
			user: UpdateUserRequest{
				Username: new("abcdefghijklmnopqrstuvwxyz0123456789"),
			},
		},
		"hyphen username": {
			user: UpdateUserRequest{
				Username: new("user-name"),
			},
		},
		"capitalized username": {
			user: UpdateUserRequest{
				Username: new("Username"),
			},
		},
		"empty display name": {
			user: UpdateUserRequest{
				DisplayName: new(" "),
			},
		},
		"empty all fields": {
			user: UpdateUserRequest{
				Username:    new(""),
				DisplayName: new(""),
				Bio:         new(""),
				AvatarKey:   new(""),
			},
		},
		"display name exceeds maximum length": {
			user: UpdateUserRequest{
				DisplayName: new(strings.Repeat("a", 51)),
			},
		},
		"avatar key exceeds maximum length": {
			user: UpdateUserRequest{
				AvatarKey: new(strings.Repeat("a", 256)),
			},
		},
		"bio exceeds maximum length": {
			user: UpdateUserRequest{
				Bio: new(strings.Repeat("a", 201)),
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, service := setupHandler(t)

			res := updateUserRequest(t, h, true, tt.user)

			assert.Equal(t, http.StatusBadRequest, res.Code)
			service.AssertNotCalled(t, "Update")
		})
	}
}

func TestHandler_Update_NotFound(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Update", mock.Anything, "user-id", mock.Anything).
		Return(User{}, ErrNotFound).
		Once()

	res := updateUserRequest(t, h, true, UpdateUserRequest{
		Bio: new("test bio"),
	})

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_Update_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	res := updateUserRequest(t, h, false, UpdateUserRequest{
		Bio: new("test bio"),
	})

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertNotCalled(t, "Update")
}

func TestHandler_Update_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Update", mock.Anything, "user-id", mock.Anything).
		Return(User{}, errors.New("some error")).
		Once()

	res := updateUserRequest(t, h, true, UpdateUserRequest{
		Bio: new("test bio"),
	})

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func createRequest(t *testing.T, h *Handler, hasIdentity bool, body any) *httptest.ResponseRecorder {
	t.Helper()

	data, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(data))

	if hasIdentity {
		ctx := auth.SetIdentityToContext(req.Context(), auth.Identity{Id: "user-id"})
		req = req.WithContext(ctx)
	}

	res := httptest.NewRecorder()

	h.Create(res, req)
	return res
}

func getByUsernameRequest(t *testing.T, h *Handler, hasIdentity bool, username string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/users/"+username, nil)

	ctx := req.Context()
	if hasIdentity {
		ctx = auth.SetIdentityToContext(ctx, auth.Identity{Id: "user-id"})
	}

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("username", username)
	ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

	req = req.WithContext(ctx)
	res := httptest.NewRecorder()

	h.GetByUsername(res, req)
	return res
}

func getMeRequest(t *testing.T, h *Handler, hasIdentity bool) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)

	if hasIdentity {
		ctx := auth.SetIdentityToContext(req.Context(), auth.Identity{Id: "user-id"})
		req = req.WithContext(ctx)
	}

	res := httptest.NewRecorder()

	h.GetMe(res, req)
	return res
}

func deleteUserRequest(t *testing.T, h *Handler, hasIdentity bool) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodDelete, "/users/me", nil)

	if hasIdentity {
		ctx := auth.SetIdentityToContext(req.Context(), auth.Identity{Id: "user-id"})
		req = req.WithContext(ctx)
	}

	res := httptest.NewRecorder()

	h.Delete(res, req)
	return res
}

func updateUserRequest(t *testing.T, h *Handler, hasIdentity bool, body any) *httptest.ResponseRecorder {
	t.Helper()

	data, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPatch, "/users/me", bytes.NewReader(data))

	if hasIdentity {
		ctx := auth.SetIdentityToContext(req.Context(), auth.Identity{Id: "user-id"})
		req = req.WithContext(ctx)
	}

	res := httptest.NewRecorder()

	h.Update(res, req)
	return res
}

func mockUser() User {
	now := time.Now().UTC()
	return User{
		ID:          "user-id",
		Username:    "test_name",
		DisplayName: "Username",
		AvatarUrl:   nil,
		Bio:         nil,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func setupValidator(t *testing.T) (*validator.Validate, error) {
	t.Helper()

	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := RegisterValidations(validate); err != nil {
		return nil, err
	}
	return validate, nil
}

func setupHandler(t *testing.T) (*Handler, *MockUserService) {
	t.Helper()

	validate, err := setupValidator(t)
	transform := modifiers.New()
	require.NoError(t, err)

	service := &MockUserService{}
	handler := NewHandler(service, validate, transform)

	return handler, service
}

type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Create(ctx context.Context, userId string, user CreateUserRequest) (User, error) {
	args := m.Called(ctx, userId, user)
	return args.Get(0).(User), args.Error(1)
}

func (m *MockUserService) GetByUsername(ctx context.Context, username string) (User, error) {
	args := m.Called(ctx, username)
	return args.Get(0).(User), args.Error(1)
}

func (m *MockUserService) GetById(ctx context.Context, id string) (User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(User), args.Error(1)
}

func (m *MockUserService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserService) Update(ctx context.Context, userId string, user UpdateUserRequest) (User, error) {
	args := m.Called(ctx, userId, user)
	return args.Get(0).(User), args.Error(1)
}
