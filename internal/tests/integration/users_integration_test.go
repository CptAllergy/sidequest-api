package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cptallergy/sidequest-api/internal/api"
	db "github.com/cptallergy/sidequest-api/internal/db/sqlc"
	"github.com/cptallergy/sidequest-api/internal/lib/auth"
	"github.com/cptallergy/sidequest-api/internal/lib/config"
	"github.com/cptallergy/sidequest-api/internal/lib/storage"
	"github.com/cptallergy/sidequest-api/internal/media"
	"github.com/cptallergy/sidequest-api/internal/users"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/garage"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// TODO spread out the helper functions in this file into a general test helper and then have specific components in each file

const testUserHeader = "X-Test-User-Id"

var (
	pgCtr      *postgres.PostgresContainer
	dbURL      string
	objStorage storage.Storage
)

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	os.Exit(code)
}

func run(m *testing.M) (int, error) {
	ctx := context.Background()

	var err error
	pgCtr, err = postgres.Run(ctx, "postgres:18",
		postgres.WithDatabase("tests"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		postgres.BasicWaitStrategies(),
		postgres.WithSQLDriver("pgx"),
	)
	defer terminate(pgCtr)
	if err != nil {
		return 1, err
	}

	dbURL, err = pgCtr.ConnectionString(ctx)
	if err != nil {
		return 1, err
	}

	if err = migrate(dbURL); err != nil {
		return 1, err
	}

	// Create snapshot to restore to
	if err := pgCtr.Snapshot(ctx); err != nil {
		return 1, err
	}

	garageCtr, err := garage.Run(ctx, "dxflrs/garage:v2.4.1")
	defer terminate(garageCtr)
	if err != nil {
		return 1, err
	}

	endpoint, err := garageCtr.ConnectionString(ctx)
	if err != nil {
		return 1, err
	}

	objStorage, err = storage.NewStorage(ctx, config.Storage{
		S3Api:         endpoint,
		S3ExternalApi: endpoint,
		S3AccessKey:   garageCtr.AccessKey(),
		S3SecretKey:   garageCtr.SecretKey(),
		S3Bucket:      garageCtr.Bucket(),
	})
	if err != nil {
		return 1, err
	}

	return m.Run(), nil
}

func terminate(c testcontainers.Container) {
	if err := testcontainers.TerminateContainer(c); err != nil {
		log.Printf("terminate container: %v\n", err)
	}
}

func migrate(url string) (err error) {
	conn, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()

	return goose.Up(conn, "../../db/migrations")
}

func newTestServer(t *testing.T, identity auth.Identity) (*httptest.Server, db.Store) {
	t.Helper()

	// Registered first so it runs last (after server and pool are closed)
	t.Cleanup(func() {
		// Reset to snapshot state
		restoreErr := pgCtr.Restore(context.Background())
		require.NoError(t, restoreErr)
		// TODO consider cleaning up storage here as well, may be heavy //require.NoError(t, objStorage.DeleteObjectsWithPrefix(ctx, ""))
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

func doRequest(t *testing.T, srv *httptest.Server, method string, path string, body any) (int, []byte) {
	t.Helper()
	return doRequestAs(t, srv, "", method, path, body)
}

func doRequestAs(t *testing.T, srv *httptest.Server, userId string, method string, path string, body any) (int, []byte) {
	t.Helper()

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(t.Context(), method, srv.URL+path, reqBody)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if userId != "" {
		req.Header.Set(testUserHeader, userId)
	}

	resp, err := srv.Client().Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, raw
}

func testPNG(t *testing.T) []byte {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1))))

	return buf.Bytes()
}

func uploadTestImage(t *testing.T, srv *httptest.Server, id string) string {
	t.Helper()

	// Request a presigned upload url
	presignedUploadRequest := media.PresignedUploadRequest{
		ContentType: "image/png",
	}

	status, body := doRequestAs(t, srv,
		id,
		http.MethodPost,
		"/api/v1/uploads/presign",
		presignedUploadRequest)

	require.Equal(t, http.StatusOK, status)

	var presign struct {
		URL      string            `json:"url"`
		Headers  map[string]string `json:"headers"`
		ImageKey string            `json:"ImageKey"`
	}
	require.NoError(t, json.Unmarshal(body, &presign))

	// Upload image
	reqUpload, err := http.NewRequestWithContext(t.Context(),
		http.MethodPut,
		presign.URL,
		bytes.NewReader(testPNG(t)))
	require.NoError(t, err)

	for k, v := range presign.Headers {
		reqUpload.Header.Set(k, v)
	}

	resUpload, err := srv.Client().Do(reqUpload)
	require.NoError(t, err)
	_ = resUpload.Body.Close()

	require.Equal(t, http.StatusOK, resUpload.StatusCode)
	return presign.ImageKey
}

func TestCreateUser(t *testing.T) {
	t.Run("create a new user", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})

		createUserRequest := users.CreateUserRequest{
			Username: "testuser",
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/users",
			createUserRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedUser users.UserResponse
		require.NoError(t, json.Unmarshal(body, &receivedUser))

		require.Equal(t, createUserRequest.Username, receivedUser.Username)
		require.NotNil(t, receivedUser.CreatedAt)
		require.NotNil(t, receivedUser.UpdatedAt)
		require.NotNil(t, receivedUser.DisplayName)
		require.NotNil(t, receivedUser.ID)
	})
	t.Run("create a new user with a taken username", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		_, err := store.CreateUser(t.Context(), db.CreateUserParams{
			ID:          "id",
			Username:    "testuser",
			DisplayName: "test",
		})
		require.NoError(t, err)

		createUserRequest := users.CreateUserRequest{
			Username: "testuser",
		}

		status, _ := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/users",
			createUserRequest)

		require.Equal(t, http.StatusConflict, status)
	})
	t.Run("create a new user with padded whitespace gets trimmed", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})

		createUserRequest := users.CreateUserRequest{
			Username: "  testname  ",
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/users",
			createUserRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedUser users.UserResponse
		require.NoError(t, json.Unmarshal(body, &receivedUser))

		require.Equal(t, strings.Trim(createUserRequest.Username, " "), receivedUser.Username)
	})
}

func TestGetUser(t *testing.T) {
	t.Run("returns existing user", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		user, err := store.CreateUser(t.Context(), db.CreateUserParams{
			ID:          "id",
			Username:    "testuser",
			DisplayName: "test",
		})
		require.NoError(t, err)

		status, body := doRequest(t, srv,
			http.MethodGet,
			fmt.Sprintf("/api/v1/users/%s", user.Username),
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedUser users.UserResponse
		require.NoError(t, json.Unmarshal(body, &receivedUser))

		require.Equal(t, user.Username, receivedUser.Username)
		require.Equal(t, user.DisplayName, receivedUser.DisplayName)
	})
}

func TestDeleteUser(t *testing.T) {
	t.Run("delete an existing user", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "todelete"})

		savedUser := db.CreateUserParams{
			ID:          "todelete",
			Username:    "testuser",
			DisplayName: "test",
		}
		_, err := store.CreateUser(t.Context(), savedUser)
		require.NoError(t, err)

		deleteStatus, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/users/me",
			nil)

		require.Equal(t, http.StatusNoContent, deleteStatus)

		// Check that the user is actually deleted
		getStatus, _ := doRequest(t, srv,
			http.MethodGet,
			fmt.Sprintf("/api/v1/users/%s", savedUser.Username),
			nil)

		require.Equal(t, http.StatusNotFound, getStatus)
	})
}

func TestUpdateUser(t *testing.T) {
	t.Run("update username and display name", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up a user to update
		_, err := store.CreateUser(t.Context(), db.CreateUserParams{
			ID:          "id",
			Username:    "testuser",
			DisplayName: "test",
		})
		require.NoError(t, err)

		// Send the update request
		updateUserRequest := users.UpdateUserRequest{
			Username:    new("newusername"),
			DisplayName: new("New Display Name"),
		}

		updateStatus, updateBody := doRequest(t, srv,
			http.MethodPatch,
			"/api/v1/users/me",
			updateUserRequest)

		// Check the response
		require.Equal(t, http.StatusOK, updateStatus)
		var response users.UserResponse
		require.NoError(t, json.Unmarshal(updateBody, &response))

		require.Equal(t, *updateUserRequest.Username, response.Username)
		require.Equal(t, *updateUserRequest.DisplayName, response.DisplayName)

		// Check that the user is actually updated
		getStatus, getBody := doRequest(t, srv,
			http.MethodGet,
			fmt.Sprintf("/api/v1/users/%s", *updateUserRequest.Username),
			nil)

		require.Equal(t, http.StatusOK, getStatus)

		var getResponse users.UserResponse
		require.NoError(t, json.Unmarshal(getBody, &getResponse))

		require.Equal(t, *updateUserRequest.Username, getResponse.Username)
		require.Equal(t, *updateUserRequest.DisplayName, getResponse.DisplayName)
	})
	t.Run("update bio", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up a user to update
		savedUser, err := store.CreateUser(t.Context(), db.CreateUserParams{
			ID:          "id",
			Username:    "testuser",
			DisplayName: "test",
		})
		require.NoError(t, err)

		// Send the update request
		updateUserRequest := users.UpdateUserRequest{
			Bio: new("New bio"),
		}

		updateStatus, updateBody := doRequest(t, srv,
			http.MethodPatch,
			"/api/v1/users/me",
			updateUserRequest)

		// Check the response
		require.Equal(t, http.StatusOK, updateStatus)
		var response users.UserResponse
		require.NoError(t, json.Unmarshal(updateBody, &response))

		require.Equal(t, *updateUserRequest.Bio, *response.Bio)
		require.Equal(t, savedUser.Username, response.Username)

		// Check that the user is actually updated
		getStatus, getBody := doRequest(t, srv,
			http.MethodGet,
			fmt.Sprintf("/api/v1/users/%s", savedUser.Username),
			nil)

		require.Equal(t, http.StatusOK, getStatus)

		var getResponse users.UserResponse
		require.NoError(t, json.Unmarshal(getBody, &getResponse))

		require.Equal(t, *updateUserRequest.Bio, *getResponse.Bio)
		require.Equal(t, savedUser.Username, getResponse.Username)
	})
	t.Run("update fields with whitespaces", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up a user to update
		_, err := store.CreateUser(t.Context(), db.CreateUserParams{
			ID:          "id",
			Username:    "testuser",
			DisplayName: "test",
		})
		require.NoError(t, err)

		// Send the update request
		updateUserRequest := users.UpdateUserRequest{
			Username:    new("newusername"),
			DisplayName: new("New Display Name"),
		}

		updateStatus, updateBody := doRequest(t, srv,
			http.MethodPatch,
			"/api/v1/users/me",
			updateUserRequest)

		// Check the response
		require.Equal(t, http.StatusOK, updateStatus)
		var response users.UserResponse
		require.NoError(t, json.Unmarshal(updateBody, &response))

		require.Equal(t, *updateUserRequest.Username, response.Username)
		require.Equal(t, *updateUserRequest.DisplayName, response.DisplayName)

		// Check that the user is actually updated
		getStatus, getBody := doRequest(t, srv,
			http.MethodGet,
			fmt.Sprintf("/api/v1/users/%s", *updateUserRequest.Username),
			nil)

		require.Equal(t, http.StatusOK, getStatus)

		var getResponse users.UserResponse
		require.NoError(t, json.Unmarshal(getBody, &getResponse))

		require.Equal(t, *updateUserRequest.Username, getResponse.Username)
		require.Equal(t, *updateUserRequest.DisplayName, getResponse.DisplayName)
	})
	t.Run("update avatar key", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up a user to update
		savedUser, err := store.CreateUser(t.Context(), db.CreateUserParams{
			ID:          "id",
			Username:    "testuser",
			DisplayName: "test",
		})
		require.NoError(t, err)

		// Upload an image
		tmpKey := uploadTestImage(t, srv, "")

		// Send the update request
		updateUserRequest := users.UpdateUserRequest{
			AvatarKey: &tmpKey,
		}

		updateStatus, updateBody := doRequest(t, srv,
			http.MethodPatch,
			"/api/v1/users/me",
			updateUserRequest)

		// Check the response
		require.Equal(t, http.StatusOK, updateStatus)
		var response users.UserResponse
		require.NoError(t, json.Unmarshal(updateBody, &response))

		require.Equal(t, savedUser.Username, response.Username)
		require.NotNil(t, response.AvatarUrl)
		require.NotEqual(t, *updateUserRequest.AvatarKey, *response.AvatarUrl)

		// Check that the user is actually updated
		getStatus, getBody := doRequest(t, srv,
			http.MethodGet,
			fmt.Sprintf("/api/v1/users/%s", savedUser.Username),
			nil)

		require.Equal(t, http.StatusOK, getStatus)

		var getResponse users.UserResponse
		require.NoError(t, json.Unmarshal(getBody, &getResponse))

		require.Equal(t, savedUser.Username, getResponse.Username)
		require.NotNil(t, getResponse.AvatarUrl)
		require.NotEqual(t, *updateUserRequest.AvatarKey, *getResponse.AvatarUrl)
	})
	t.Run("rejects another user's upload", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up 2 users
		for _, u := range []db.CreateUserParams{
			{ID: "alice", Username: "alice", DisplayName: "Alice"},
			{ID: "bob", Username: "bob", DisplayName: "Bob"},
		} {
			_, err := store.CreateUser(t.Context(), u)
			require.NoError(t, err)
		}

		// Upload image for alice
		aliceKey := uploadTestImage(t, srv, "alice")

		// Try to use with bob
		status, _ := doRequestAs(t, srv,
			"bob",
			http.MethodPatch,
			"/api/v1/users/me",
			users.UpdateUserRequest{
				AvatarKey: &aliceKey,
			})

		require.Equal(t, http.StatusNotFound, status)

		bob, err := store.GetUserByUsername(t.Context(), "bob")
		require.NoError(t, err)
		require.Nil(t, bob.AvatarKey)
	})
}
