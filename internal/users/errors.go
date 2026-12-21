package users

import (
	"errors"
	"net/http"

	"github.com/cptallergy/sidequest-api/internal/lib/httpx"
	"github.com/cptallergy/sidequest-api/internal/media"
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
	case errors.Is(err, media.ErrForbidden):
		httpx.Error(w, http.StatusNotFound, "image not found")
	case errors.Is(err, media.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "image not found")
	case errors.Is(err, media.ErrInvalidImage):
		httpx.Error(w, http.StatusBadRequest, "invalid image")
	case errors.Is(err, media.ErrUnsupportedMediaType):
		httpx.Error(w, http.StatusBadRequest, "unsupported media type")
	default:
		httpx.InternalError(w, r, err)
	}
}
