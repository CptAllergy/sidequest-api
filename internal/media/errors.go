package media

import (
	"errors"
	"net/http"

	"github.com/cptallergy/sidequest-api/internal/lib/httpx"
)

var (
	ErrUnsupportedMediaType = errors.New("unsupported or invalid image content type")
	ErrInvalidImage         = errors.New("image is too large, too small or has an invalid mime type")
	ErrForbidden            = errors.New("image does not belong to user")
	ErrNotFound             = errors.New("image was not found")
)

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrUnsupportedMediaType):
		httpx.Error(w, http.StatusBadRequest, "unsupported media type")
	case errors.Is(err, ErrInvalidImage):
		httpx.Error(w, http.StatusBadRequest, "invalid image")
	case errors.Is(err, ErrForbidden):
		httpx.Error(w, http.StatusNotFound, "image not found")
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "image not found")
	default:
		httpx.InternalError(w, r, err)
	}
}
