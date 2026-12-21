package users

import (
	"context"
	"net/http"

	"github.com/cptallergy/sidequest-api/internal/lib/auth"
	"github.com/cptallergy/sidequest-api/internal/lib/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/mold/v4"
	"github.com/go-playground/validator/v10"
)

type Service interface {
	Create(ctx context.Context, userId string, user CreateUserRequest) (User, error)
	GetByUsername(ctx context.Context, username string) (User, error)
	GetById(ctx context.Context, userId string) (User, error)
	Delete(ctx context.Context, id string) error
	Update(ctx context.Context, userId string, user UpdateUserRequest) (User, error)
}

type Handler struct {
	srv       Service
	validate  *validator.Validate
	transform *mold.Transformer
}

func NewHandler(srv Service, validate *validator.Validate, transform *mold.Transformer) *Handler {
	return &Handler{
		srv,
		validate,
		transform,
	}
}

func (h *Handler) GetByUsername(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")

	user, err := h.srv.GetByUsername(r.Context(), username)
	if err != nil {
		writeError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusOK, toUserResponse(user))
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.srv.GetById(r.Context(), userId)
	if err != nil {
		writeError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusOK, toUserResponse(user))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var createUser CreateUserRequest
	if ok = httpx.Read(w, r, &createUser); !ok {
		return
	}

	err := h.transform.Struct(r.Context(), &createUser)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err = h.validate.Struct(createUser)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	createdUser, err := h.srv.Create(r.Context(), userId, createUser)
	if err != nil {
		writeError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusOK, toUserResponse(createdUser))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	err := h.srv.Delete(r.Context(), userId)
	if err != nil {
		writeError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusNoContent, nil)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var updatedUser UpdateUserRequest
	if ok = httpx.Read(w, r, &updatedUser); !ok {
		return
	}

	err := h.transform.Struct(r.Context(), &updatedUser)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err = h.validate.Struct(updatedUser)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	createdUser, err := h.srv.Update(r.Context(), userId, updatedUser)
	if err != nil {
		writeError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusOK, toUserResponse(createdUser))
}
