package users

import (
	"errors"
	"net/http"

	"github.com/cptallergy/sidequest-api/internal/lib/httpx"
)

var (
	ErrNotFound      = errors.New("user not found")
	ErrUsernameTaken = errors.New("username already taken")
	ErrEmptyUpdate   = errors.New("empty update provided")
)

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "user not found")
	case errors.Is(err, ErrUsernameTaken):
		httpx.Error(w, http.StatusConflict, "username already in use")
	case errors.Is(err, ErrEmptyUpdate):
		httpx.Error(w, http.StatusBadRequest, "empty update provided")
	default:
		httpx.InternalError(w, r, err)
	}
}
