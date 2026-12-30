package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cptallergy/sidequest-api/internal/api"
	db "github.com/cptallergy/sidequest-api/internal/db/sqlc"
	"github.com/cptallergy/sidequest-api/internal/lib/auth"
	"github.com/cptallergy/sidequest-api/internal/lib/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T, identity auth.Identity) (*httptest.Server, db.Store) {
	t.Helper()

	// Registered first so it runs last (after server and pool are closed)
	t.Cleanup(func() {
		ctx := context.Background()
		// Reset to snapshot state
		restoreErr := pgCtr.Restore(ctx)
		require.NoError(t, restoreErr)
		require.NoError(t, objStorage.DeleteObjectsWithPrefix(ctx, ""))
	})

	pool, err := pgxpool.New(context.Background(), dbURL)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	store := db.NewStore(pool)
	app := &api.Application{
		Config: config.Config{
			Server: config.Server{
				// 15min timeout to debug issues
				MiddlewareTimeout: 15 * time.Minute,
			},
		},
		Store:             store,
		Storage:           objStorage,
		AuthMiddleware:    identityMiddleware(identity),
		AccountMiddleware: dummyMiddleware,
	}

	mux, err := app.Mount()
	require.NoError(t, err)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv, store
}

func dummyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Just pass through to the next handler
		next.ServeHTTP(w, r)
	})
}

func identityMiddleware(identity auth.Identity) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := identity
			if override := r.Header.Get(testUserHeader); override != "" {
				id.Id = override
			}
			ctx := auth.SetIdentityToContext(r.Context(), id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
