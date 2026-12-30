package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	db "github.com/cptallergy/sidequest-api/internal/db/sqlc"
	"github.com/cptallergy/sidequest-api/internal/lib/auth"
	"github.com/cptallergy/sidequest-api/internal/users"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
)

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
		require.NotZero(t, receivedUser.CreatedAt)
		require.NotZero(t, receivedUser.UpdatedAt)
		require.NotEmpty(t, receivedUser.DisplayName)
		require.NotEmpty(t, receivedUser.Id)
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

		require.Equal(t, "testname", receivedUser.Username)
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

		receivedUser := getUser(t, srv, user.Username)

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
	t.Run("delete an existing user with an image, also deletes the image", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "todelete"})

		savedUser := db.CreateUserParams{
			ID:          "todelete",
			Username:    "testuser",
			DisplayName: "test",
		}
		_, err := store.CreateUser(t.Context(), savedUser)
		require.NoError(t, err)

		// Update user image
		tmpKey := uploadTestImage(t, srv, "")
		updateUserRequest := users.UpdateUserRequest{
			AvatarKey: &tmpKey,
		}
		updateStatus, _ := doRequest(t, srv,
			http.MethodPatch,
			"/api/v1/users/me",
			updateUserRequest)
		require.Equal(t, http.StatusOK, updateStatus)

		// Find the avatar key
		updatedUser, err := store.GetUserByUsername(t.Context(), "testuser")
		require.NoError(t, err)
		avatarKey := *updatedUser.AvatarKey

		// Delete user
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

		// Check the avatar key is also deleted
		requireObjectDeleted(t, objStorage, avatarKey)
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
		getResponse := getUser(t, srv, *updateUserRequest.Username)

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
		getResponse := getUser(t, srv, savedUser.Username)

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
			Username:    new("   newusername  "),
			DisplayName: new("  New Display Name "),
		}

		updateStatus, updateBody := doRequest(t, srv,
			http.MethodPatch,
			"/api/v1/users/me",
			updateUserRequest)

		// Check the response
		require.Equal(t, http.StatusOK, updateStatus)
		var response users.UserResponse
		require.NoError(t, json.Unmarshal(updateBody, &response))

		require.Equal(t, strings.Trim(*updateUserRequest.Username, " "), response.Username)
		require.Equal(t, strings.Trim(*updateUserRequest.DisplayName, " "), response.DisplayName)

		// Check that the user is actually updated
		getResponse := getUser(t, srv, strings.Trim(*updateUserRequest.Username, " "))

		require.Equal(t, "newusername", getResponse.Username)
		require.Equal(t, "New Display Name", getResponse.DisplayName)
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
		require.NotEmpty(t, *response.AvatarUrl)
		require.NotEqual(t, *updateUserRequest.AvatarKey, *response.AvatarUrl)

		// Check that the user is actually updated
		getResponse := getUser(t, srv, savedUser.Username)

		require.Equal(t, savedUser.Username, getResponse.Username)
		require.NotNil(t, getResponse.AvatarUrl)
		require.NotEmpty(t, *getResponse.AvatarUrl)

		// Check stored key
		user, err := store.GetUserByUsername(t.Context(), savedUser.Username)
		require.NoError(t, err)
		require.NotNil(t, user.AvatarKey)
		require.NotEmpty(t, *user.AvatarKey)
		require.NotEqual(t, tmpKey, *user.AvatarKey)

		_, err = objStorage.HeadObject(t.Context(), *user.AvatarKey)
		require.NoError(t, err)

		requireObjectDeleted(t, objStorage, tmpKey)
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
