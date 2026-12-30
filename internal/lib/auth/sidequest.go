package auth

import (
	"errors"
	"log/slog"
	"net/http"

	db "github.com/cptallergy/sidequest-api/internal/db/sqlc"
	"github.com/jackc/pgx/v5"
)

// TODO Add a cache for the "me" checks to reduce database calls

// NewAccountMiddleware returns a middleware that checks if the user has a full account and returns 403 if he doesn't
func NewAccountMiddleware(store db.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identity, ok := IdentityFromContext(r.Context())
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			user, err := store.GetUserById(r.Context(), identity.Id)
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			if err != nil {
				slog.Error("failed to check Sidequest account", "err", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			identity.HasSidequestAccount = true
			identity.Username = user.Username
			ctx := SetIdentityToContext(r.Context(), identity)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
