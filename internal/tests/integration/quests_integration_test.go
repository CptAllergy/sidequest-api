package integration

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	db "github.com/cptallergy/sidequest-api/internal/db/sqlc"
	"github.com/cptallergy/sidequest-api/internal/lib/auth"
	"github.com/cptallergy/sidequest-api/internal/lib/pagination"
	"github.com/cptallergy/sidequest-api/internal/quests"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestCreateQuest(t *testing.T) {
	t.Run("create a new quest", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		createQuestRequest := quests.CreateQuestRequest{
			Title:  "Test",
			Type:   quests.Game,
			Status: quests.Started,
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests",
			createQuestRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedQuest quests.QuestResponse
		require.NoError(t, json.Unmarshal(body, &receivedQuest))

		require.NotEmpty(t, receivedQuest.Id)
		require.NotEmpty(t, receivedQuest.UserId)
		require.NotZero(t, receivedQuest.CreatedAt)
		require.NotZero(t, receivedQuest.UpdatedAt)
		require.Equal(t, createQuestRequest.Title, receivedQuest.Title)
		require.Equal(t, createQuestRequest.Description, receivedQuest.Description)
		require.Equal(t, createQuestRequest.Type, receivedQuest.Type)
		require.Equal(t, createQuestRequest.Status, receivedQuest.Status)
	})
	t.Run("create a new quest with description", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		createQuestRequest := quests.CreateQuestRequest{
			Title:       "Test",
			Description: new("description"),
			Type:        quests.Game,
			Status:      quests.Started,
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests",
			createQuestRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedQuest quests.QuestResponse
		require.NoError(t, json.Unmarshal(body, &receivedQuest))

		require.NotEmpty(t, receivedQuest.Id)
		require.NotEmpty(t, receivedQuest.UserId)
		require.NotZero(t, receivedQuest.CreatedAt)
		require.NotZero(t, receivedQuest.UpdatedAt)
		require.Equal(t, createQuestRequest.Title, receivedQuest.Title)
		require.Equal(t, *createQuestRequest.Description, *receivedQuest.Description)
		require.Equal(t, createQuestRequest.Type, receivedQuest.Type)
		require.Equal(t, createQuestRequest.Status, receivedQuest.Status)
	})
	t.Run("create a new quest with an image", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		// Upload an image
		tmpKey := uploadTestImage(t, srv, "")

		createQuestRequest := quests.CreateQuestRequest{
			Title:    "Test",
			Type:     quests.Game,
			Status:   quests.Started,
			ImageKey: &tmpKey,
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests",
			createQuestRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedQuest quests.QuestResponse
		require.NoError(t, json.Unmarshal(body, &receivedQuest))

		require.NotEmpty(t, receivedQuest.Id)
		require.NotEmpty(t, receivedQuest.UserId)
		require.NotZero(t, receivedQuest.CreatedAt)
		require.NotZero(t, receivedQuest.UpdatedAt)
		require.Equal(t, createQuestRequest.Title, receivedQuest.Title)
		require.Equal(t, createQuestRequest.Description, receivedQuest.Description)
		require.Equal(t, createQuestRequest.Type, receivedQuest.Type)
		require.Equal(t, createQuestRequest.Status, receivedQuest.Status)

		require.NotNil(t, receivedQuest.ImageUrl)
		require.NotEmpty(t, *receivedQuest.ImageUrl)

		// Check stored key
		quest, err := store.GetQuest(t.Context(), toUUID(t, receivedQuest.Id))
		require.NoError(t, err)
		require.NotNil(t, quest.ImageKey)
		require.NotEmpty(t, *quest.ImageKey)
		require.NotEqual(t, tmpKey, *quest.ImageKey)

		_, err = objStorage.HeadObject(t.Context(), *quest.ImageKey)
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

		createQuestRequest := quests.CreateQuestRequest{
			Title:    "Test",
			Type:     quests.Game,
			Status:   quests.Started,
			ImageKey: &aliceKey,
		}

		status, _ := doRequestAs(t, srv,
			"bob",
			http.MethodPost,
			"/api/v1/quests",
			createQuestRequest)

		require.Equal(t, http.StatusNotFound, status)
	})
	t.Run("create quest whitespace fields", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		createQuestRequest := quests.CreateQuestRequest{
			Title:       "   Test   ",
			Description: new("   description   "),
			Type:        quests.Game,
			Status:      quests.Started,
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests",
			createQuestRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedQuest quests.QuestResponse
		require.NoError(t, json.Unmarshal(body, &receivedQuest))

		require.NotEmpty(t, receivedQuest.Id)
		require.Equal(t, "Test", receivedQuest.Title)
		require.Equal(t, "description", *receivedQuest.Description)
	})
}

func TestGetQuest(t *testing.T) {
	t.Run("get a quest by id", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		createdQuest := createQuest(t, srv, "title1")

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+createdQuest.Id,
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedQuest quests.QuestResponse
		require.NoError(t, json.Unmarshal(body, &receivedQuest))

		require.NotEmpty(t, receivedQuest.Id)
		require.NotEmpty(t, receivedQuest.UserId)
		require.NotZero(t, receivedQuest.CreatedAt)
		require.NotZero(t, receivedQuest.UpdatedAt)
		require.Equal(t, createdQuest.Title, receivedQuest.Title)
		require.Equal(t, createdQuest.Description, receivedQuest.Description)
		require.Equal(t, createdQuest.Type, receivedQuest.Type)
		require.Equal(t, createdQuest.Status, receivedQuest.Status)
		require.Equal(t, createdQuest.Status, receivedQuest.Status)
		require.Nil(t, createdQuest.ImageUrl)
	})
	t.Run("get a quest by id with an image", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		createdQuest := createQuestWithImage(t, srv, "title1")

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+createdQuest.Id,
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedQuest quests.QuestResponse
		require.NoError(t, json.Unmarshal(body, &receivedQuest))

		require.NotEmpty(t, receivedQuest.Id)
		require.NotEmpty(t, receivedQuest.UserId)
		require.NotZero(t, receivedQuest.CreatedAt)
		require.NotZero(t, receivedQuest.UpdatedAt)
		require.Equal(t, createdQuest.Title, receivedQuest.Title)
		require.Equal(t, createdQuest.Description, receivedQuest.Description)
		require.Equal(t, createdQuest.Type, receivedQuest.Type)
		require.Equal(t, createdQuest.Status, receivedQuest.Status)
		require.NotNil(t, createdQuest.ImageUrl)
		require.NotEmpty(t, *createdQuest.ImageUrl)
	})
	t.Run("quest with invalid type returns 500", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		q := db.CreateQuestParams{
			ID:     toUUID(t, uuid.New().String()),
			UserID: "id",
			Title:  "Quest title",
			Type:   "invalid",
			Status: string(quests.Started),
		}

		_, err := store.CreateQuest(t.Context(), q)
		require.NoError(t, err)

		status, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+q.ID.String(),
			nil)

		require.Equal(t, http.StatusInternalServerError, status)
	})
	t.Run("quest with invalid status returns 500", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		q := db.CreateQuestParams{
			ID:     toUUID(t, uuid.New().String()),
			UserID: "id",
			Title:  "Quest title",
			Type:   string(quests.Book),
			Status: "invalid",
		}

		_, err := store.CreateQuest(t.Context(), q)
		require.NoError(t, err)

		status, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+q.ID.String(),
			nil)

		require.Equal(t, http.StatusInternalServerError, status)
	})
	t.Run("getting another user's quest returns 404", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up 2 users
		for _, u := range []db.CreateUserParams{
			{ID: "alice", Username: "alice", DisplayName: "Alice"},
			{ID: "bob", Username: "bob", DisplayName: "Bob"},
		} {
			_, err := store.CreateUser(t.Context(), u)
			require.NoError(t, err)
		}

		// Create quest for alice
		quest := createQuestAs(t, srv, "alice", "title")

		status, _ := doRequestAs(t, srv,
			"bob",
			http.MethodGet,
			"/api/v1/quests/"+quest.Id,
			nil)

		require.Equal(t, http.StatusNotFound, status)
	})
}

func TestListMyQuests(t *testing.T) {
	t.Run("create 3 quests and list them for the owner", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		// Create 3 quests
		for i := range 3 {
			createQuest(t, srv, "title"+strconv.Itoa(i))
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests",
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedPage pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body, &receivedPage))

		require.Equal(t, 3, len(receivedPage.Items))
		require.Nil(t, receivedPage.NextCursor)

		for _, quest := range receivedPage.Items {
			require.NotEmpty(t, quest.Id)
		}
	})
	t.Run("create 3 quests and list them for the owner, without listing other user's quests", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up 2 users
		for _, u := range []db.CreateUserParams{
			{ID: "alice", Username: "alice", DisplayName: "Alice"},
			{ID: "bob", Username: "bob", DisplayName: "Bob"},
		} {
			_, err := store.CreateUser(t.Context(), u)
			require.NoError(t, err)
		}

		// Create 3 quests for alice and bob
		for i := range 3 {
			createQuestAs(t, srv, "bob", "title"+strconv.Itoa(i))
			createQuestAs(t, srv, "alice", "title"+strconv.Itoa(i))
		}

		// Get Alice's quests
		status, body := doRequestAs(t, srv,
			"alice",
			http.MethodGet,
			"/api/v1/quests",
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedPage pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body, &receivedPage))

		// Should only have the quests for alice
		require.Equal(t, 3, len(receivedPage.Items))
		require.Nil(t, receivedPage.NextCursor)
		for _, quest := range receivedPage.Items {
			require.NotEmpty(t, quest.Id)
		}
	})
	t.Run("invalid quests are filtered from the page", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		// Create 3 quests
		for i := range 2 {
			createQuest(t, srv, "title"+strconv.Itoa(i))
		}

		// Save invalid quests directly to the store
		_, err := store.CreateQuest(t.Context(), db.CreateQuestParams{
			ID:     toUUID(t, uuid.New().String()),
			UserID: "id",
			Title:  "Quest title",
			Type:   string(quests.Book),
			Status: "invalid",
		})
		require.NoError(t, err)

		_, err = store.CreateQuest(t.Context(), db.CreateQuestParams{
			ID:     toUUID(t, uuid.New().String()),
			UserID: "id",
			Title:  "Quest title",
			Type:   "invalid",
			Status: string(quests.Started),
		})
		require.NoError(t, err)

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests",
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedPage pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body, &receivedPage))

		require.Equal(t, 2, len(receivedPage.Items))
		require.Nil(t, receivedPage.NextCursor)

		for _, quest := range receivedPage.Items {
			require.NotEmpty(t, quest.Id)
		}
	})
	t.Run("get a mixed result of quests with and without images", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		// Create 4 quests (2 without, 2 with images)
		for range 2 {
			createQuest(t, srv, "no_image")
			createQuestWithImage(t, srv, "image")
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests",
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedPage pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body, &receivedPage))

		require.Equal(t, 4, len(receivedPage.Items))
		require.Nil(t, receivedPage.NextCursor)

		for _, quest := range receivedPage.Items {
			require.NotEmpty(t, quest.Id)
			if quest.Title == "no_image" {
				require.Nil(t, quest.ImageUrl)
			}
			if quest.Title == "image" {
				require.NotNil(t, quest.ImageUrl)
				require.NotEmpty(t, *quest.ImageUrl)
			}
		}
	})
}

func TestListMyQuestsCursor(t *testing.T) {
	t.Run("get a single page without a next cursor", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		createQuest(t, srv, "title")

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests",
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedPage pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body, &receivedPage))

		require.Equal(t, 1, len(receivedPage.Items))
		require.Nil(t, receivedPage.NextCursor)
	})
	t.Run("get a single page with a limit of 1 has a next cursor", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		for range 2 {
			createQuest(t, srv, "title")
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests?limit=1",
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedPage pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body, &receivedPage))

		require.Equal(t, 1, len(receivedPage.Items))
		require.NotNil(t, receivedPage.NextCursor)
	})
	t.Run("default limit is used when no limit is set", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		// Create a lot of quests
		for range 100 {
			createQuest(t, srv, "title")
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests",
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedPage pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body, &receivedPage))

		// Page has default limit and a next cursor
		require.Equal(t, pagination.DefaultLimit, len(receivedPage.Items))
		require.NotNil(t, receivedPage.NextCursor)
	})
	t.Run("max limit is used when a value too large is used", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		// Create a lot of quests
		for range 100 {
			createQuest(t, srv, "title")
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests?limit=100",
			nil)

		require.Equal(t, http.StatusOK, status)

		var receivedPage pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body, &receivedPage))

		// Page has max limit and a next cursor
		require.Equal(t, pagination.MaxLimit, len(receivedPage.Items))
		require.NotNil(t, receivedPage.NextCursor)
	})
	t.Run("next cursor returns the following page", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		// Create 10 quests
		for i := range 10 {
			createQuest(t, srv, strconv.Itoa(i))
		}

		// Fetch 5
		status1, body1 := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests?limit=5",
			nil)

		require.Equal(t, http.StatusOK, status1)

		var receivedPage1 pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body1, &receivedPage1))

		// Page has 5 elements and a next cursor
		require.Equal(t, 5, len(receivedPage1.Items))
		require.NotNil(t, receivedPage1.NextCursor)

		// Fetch next 5
		status2, body2 := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests?cursor="+*receivedPage1.NextCursor,
			nil)

		require.Equal(t, http.StatusOK, status2)

		var receivedPage2 pagination.PageResponse[quests.QuestResponse]
		require.NoError(t, json.Unmarshal(body2, &receivedPage2))

		// Last 5 element and nil cursor
		require.Equal(t, 5, len(receivedPage2.Items))
		require.Nil(t, receivedPage2.NextCursor)

		// Check if we got all 10 created quests
		seen := make(map[string]struct{})
		for _, v := range receivedPage1.Items {
			seen[v.Title] = struct{}{}
		}
		for _, v := range receivedPage2.Items {
			seen[v.Title] = struct{}{}
		}

		require.Equal(t, 10, len(seen))
	})
	t.Run("cursor has an invalid id", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		createQuest(t, srv, "title")
		invalidCursor, err := pagination.Encode(quests.QuestCursor{
			Id:        "not-a-uuid",
			UpdatedAt: time.Date(2026, time.December, 30, 22, 0, 0, 0, time.UTC)})
		require.NoError(t, err)

		status, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests?cursor="+invalidCursor,
			nil)

		require.Equal(t, http.StatusBadRequest, status)
	})
}

func TestDeleteQuest(t *testing.T) {
	t.Run("delete a quest", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		// Create a quest
		quest := createQuest(t, srv, "title")

		statusDelete, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id,
			nil)

		require.Equal(t, http.StatusNoContent, statusDelete)

		// Can no longer fetch the quest
		statusGet, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id,
			nil)

		require.Equal(t, http.StatusNotFound, statusGet)
	})
	t.Run("delete a quest with an image, image is removed from storage", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		quest := createQuestWithImage(t, srv, "title")

		// Find the internal imageKey
		savedQuest, err := store.GetQuest(t.Context(), toUUID(t, quest.Id))
		require.NoError(t, err)
		imageKey := savedQuest.ImageKey

		statusDelete, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id,
			nil)
		require.Equal(t, http.StatusNoContent, statusDelete)

		// Can no longer fetch the quest
		statusGet, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id,
			nil)
		require.Equal(t, http.StatusNotFound, statusGet)

		// Removed from storage
		requireObjectDeleted(t, objStorage, *imageKey)
	})
	t.Run("delete a quest with an image and entries, all associated images are removed from storage", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		quest := createQuestWithImage(t, srv, "title")
		for range 2 {
			createEntry(t, srv, quest.Id, quests.Image)
		}

		// Find the internal imageKey for the quest
		savedQuest, err := store.GetQuest(t.Context(), toUUID(t, quest.Id))
		require.NoError(t, err)
		questImageKey := savedQuest.ImageKey

		// Find the image keys for the entries
		savedEntries, err := store.ListQuestEntriesFirst(t.Context(), db.ListQuestEntriesFirstParams{
			QuestID: toUUID(t, quest.Id),
			Lim:     5,
		})
		require.NoError(t, err)
		entryImageKeys := make([]string, 0, len(savedEntries))
		for _, v := range savedEntries {
			var imageContent quests.EntryImageContent
			require.NoError(t, json.Unmarshal(v.Content, &imageContent))
			entryImageKeys = append(entryImageKeys, imageContent.ImageKey)
		}

		statusDelete, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id,
			nil)
		require.Equal(t, http.StatusNoContent, statusDelete)

		// Can no longer fetch the entries
		statusGetEntries, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)
		require.Equal(t, http.StatusNotFound, statusGetEntries)

		// Can no longer fetch the quest
		statusGet, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id,
			nil)
		require.Equal(t, http.StatusNotFound, statusGet)

		// All objects removed from storage
		requireObjectDeleted(t, objStorage, *questImageKey)
		for _, v := range entryImageKeys {
			requireObjectDeleted(t, objStorage, v)
		}
	})
	t.Run("delete a quest with entries, all associated images are removed from storage", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		quest := createQuest(t, srv, "title")
		for range 2 {
			createEntry(t, srv, quest.Id, quests.Image)
		}

		// Find the image keys for the entries
		savedEntries, err := store.ListQuestEntriesFirst(t.Context(), db.ListQuestEntriesFirstParams{
			QuestID: toUUID(t, quest.Id),
			Lim:     5,
		})
		require.NoError(t, err)
		entryImageKeys := make([]string, 0, len(savedEntries))
		for _, v := range savedEntries {
			var imageContent quests.EntryImageContent
			require.NoError(t, json.Unmarshal(v.Content, &imageContent))
			entryImageKeys = append(entryImageKeys, imageContent.ImageKey)
		}

		statusDelete, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id,
			nil)
		require.Equal(t, http.StatusNoContent, statusDelete)

		// Can no longer fetch the entries
		statusGetEntries, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)
		require.Equal(t, http.StatusNotFound, statusGetEntries)

		// Can no longer fetch the quest
		statusGet, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id,
			nil)
		require.Equal(t, http.StatusNotFound, statusGet)

		// All objects removed from storage
		for _, v := range entryImageKeys {
			requireObjectDeleted(t, objStorage, v)
		}
	})
	t.Run("deleting another user's quest returns 404", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up 2 users
		for _, u := range []db.CreateUserParams{
			{ID: "alice", Username: "alice", DisplayName: "Alice"},
			{ID: "bob", Username: "bob", DisplayName: "Bob"},
		} {
			_, err := store.CreateUser(t.Context(), u)
			require.NoError(t, err)
		}

		// Create quest for alice
		quest := createQuestAs(t, srv, "alice", "title")

		status, _ := doRequestAs(t, srv,
			"bob",
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id,
			nil)

		require.Equal(t, http.StatusNotFound, status)
	})
	t.Run("delete a quest that doesn't exist", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		statusDelete, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+uuid.NewString(),
			nil)

		require.Equal(t, http.StatusNotFound, statusDelete)
	})
}
func TestCreateEntry(t *testing.T) {
	t.Run("create a new text entry", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")

		entry := quests.EntryTextContent{
			Title:       "Title",
			Description: "Description",
		}
		raw, err := json.Marshal(entry)
		require.NoError(t, err)

		createEntryRequest := quests.CreateEntryRequest{
			Type:    quests.Text,
			Content: raw,
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests/"+quest.Id+"/entries",
			createEntryRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedEntryJson entryResponseJson
		require.NoError(t, json.Unmarshal(body, &receivedEntryJson))

		receivedEntry := decodeEntry(t, receivedEntryJson)

		require.NotEmpty(t, receivedEntry.Id)
		require.NotEmpty(t, receivedEntry.QuestId)
		require.NotEmpty(t, receivedEntry.UserId)
		require.NotZero(t, receivedEntry.CreatedAt)
		require.NotZero(t, receivedEntry.UpdatedAt)
		require.Equal(t, createEntryRequest.Type, receivedEntry.Type)

		require.Equal(t, entry.Title, receivedEntry.Content.(quests.EntryTextContent).Title)
		require.Equal(t, entry.Description, receivedEntry.Content.(quests.EntryTextContent).Description)
	})
	t.Run("create a new link entry", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")

		entry := quests.EntryLinkContent{
			Title:       "Title",
			Description: "Description",
			Url:         "https://someurl.com",
		}
		raw, err := json.Marshal(entry)
		require.NoError(t, err)

		createEntryRequest := quests.CreateEntryRequest{
			Type:    quests.Link,
			Content: raw,
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests/"+quest.Id+"/entries",
			createEntryRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedEntryJson entryResponseJson
		require.NoError(t, json.Unmarshal(body, &receivedEntryJson))

		receivedEntry := decodeEntry(t, receivedEntryJson)

		require.NotEmpty(t, receivedEntry.Id)
		require.NotEmpty(t, receivedEntry.QuestId)
		require.NotEmpty(t, receivedEntry.UserId)
		require.NotZero(t, receivedEntry.CreatedAt)
		require.NotZero(t, receivedEntry.UpdatedAt)
		require.Equal(t, createEntryRequest.Type, receivedEntry.Type)

		require.Equal(t, entry.Title, receivedEntry.Content.(quests.EntryLinkContent).Title)
		require.Equal(t, entry.Description, receivedEntry.Content.(quests.EntryLinkContent).Description)
		require.Equal(t, entry.Url, receivedEntry.Content.(quests.EntryLinkContent).Url)
	})
	t.Run("create a new link entry without description", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")

		entry := quests.EntryLinkContent{
			Title: "Title",
			Url:   "https://someurl.com",
		}
		raw, err := json.Marshal(entry)
		require.NoError(t, err)

		createEntryRequest := quests.CreateEntryRequest{
			Type:    quests.Link,
			Content: raw,
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests/"+quest.Id+"/entries",
			createEntryRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedEntryJson entryResponseJson
		require.NoError(t, json.Unmarshal(body, &receivedEntryJson))

		receivedEntry := decodeEntry(t, receivedEntryJson)

		require.NotEmpty(t, receivedEntry.Id)
		require.NotEmpty(t, receivedEntry.QuestId)
		require.NotEmpty(t, receivedEntry.UserId)
		require.NotZero(t, receivedEntry.CreatedAt)
		require.NotZero(t, receivedEntry.UpdatedAt)
		require.Equal(t, createEntryRequest.Type, receivedEntry.Type)

		require.Equal(t, entry.Title, receivedEntry.Content.(quests.EntryLinkContent).Title)
		require.Equal(t, entry.Url, receivedEntry.Content.(quests.EntryLinkContent).Url)
		require.Equal(t, "", receivedEntry.Content.(quests.EntryLinkContent).Description)
	})
	t.Run("create a new image entry", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")

		// Upload an image
		tmpKey := uploadTestImage(t, srv, "")

		entry := quests.EntryImageContent{
			Title:       "Title",
			ImageKey:    tmpKey,
			Description: "Description",
		}
		raw, err := json.Marshal(entry)
		require.NoError(t, err)

		createEntryRequest := quests.CreateEntryRequest{
			Type:    quests.Image,
			Content: raw,
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests/"+quest.Id+"/entries",
			createEntryRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedEntryJson entryResponseJson
		require.NoError(t, json.Unmarshal(body, &receivedEntryJson))

		receivedEntry := decodeEntry(t, receivedEntryJson)

		require.NotEmpty(t, receivedEntry.Id)
		require.NotEmpty(t, receivedEntry.QuestId)
		require.NotEmpty(t, receivedEntry.UserId)
		require.NotZero(t, receivedEntry.CreatedAt)
		require.NotZero(t, receivedEntry.UpdatedAt)
		require.Equal(t, createEntryRequest.Type, receivedEntry.Type)

		require.NotEmpty(t, receivedEntry.Content.(quests.EntryImageContentResponse).ImageUrl)

		// Check stored key
		e, err := store.GetQuestEntry(t.Context(), db.GetQuestEntryParams{
			ID:      toUUID(t, receivedEntry.Id),
			QuestID: toUUID(t, quest.Id),
		})
		eContent := decodeJSON[quests.EntryImageContent](t, e.Content)
		require.NoError(t, err)
		require.NotEmpty(t, eContent.ImageKey)
		require.NotEqual(t, tmpKey, eContent.ImageKey)

		_, err = objStorage.HeadObject(t.Context(), eContent.ImageKey)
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

		quest := createQuestAs(t, srv, "bob", "title")

		entry := quests.EntryImageContent{
			Title:       "Title",
			ImageKey:    aliceKey,
			Description: "Description",
		}
		raw, err := json.Marshal(entry)
		require.NoError(t, err)

		createEntryRequest := quests.CreateEntryRequest{
			Type:    quests.Image,
			Content: raw,
		}

		status, _ := doRequestAs(t, srv,
			"bob",
			http.MethodPost,
			"/api/v1/quests/"+quest.Id+"/entries",
			createEntryRequest)

		require.Equal(t, http.StatusNotFound, status)
	})
	t.Run("creating a status change entry fails", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")

		entry := quests.EntryStatusChangeContent{
			OldStatus: "state1",
			NewStatus: "state2",
		}
		raw, err := json.Marshal(entry)
		require.NoError(t, err)

		createEntryRequest := quests.CreateEntryRequest{
			Type:    quests.StatusChange,
			Content: raw,
		}

		status, _ := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests/"+quest.Id+"/entries",
			createEntryRequest)

		require.Equal(t, http.StatusBadRequest, status)
	})
	t.Run("create text entry whitespace fields", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")

		entry := quests.EntryTextContent{
			Title:       "  Title     ",
			Description: "     Description ",
		}
		raw, err := json.Marshal(entry)
		require.NoError(t, err)

		createEntryRequest := quests.CreateEntryRequest{
			Type:    quests.Text,
			Content: raw,
		}

		status, body := doRequest(t, srv,
			http.MethodPost,
			"/api/v1/quests/"+quest.Id+"/entries",
			createEntryRequest)

		require.Equal(t, http.StatusOK, status)

		var receivedEntryJson entryResponseJson
		require.NoError(t, json.Unmarshal(body, &receivedEntryJson))

		receivedEntry := decodeEntry(t, receivedEntryJson)

		require.NotEmpty(t, receivedEntry.Id)
		require.NotEmpty(t, receivedEntry.QuestId)
		require.NotEmpty(t, receivedEntry.UserId)
		require.NotZero(t, receivedEntry.CreatedAt)
		require.NotZero(t, receivedEntry.UpdatedAt)
		require.Equal(t, createEntryRequest.Type, receivedEntry.Type)

		require.Equal(t, "Title", receivedEntry.Content.(quests.EntryTextContent).Title)
		require.Equal(t, "Description", receivedEntry.Content.(quests.EntryTextContent).Description)
	})
	t.Run("cannot add entry to other user's quest", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up 2 users
		for _, u := range []db.CreateUserParams{
			{ID: "alice", Username: "alice", DisplayName: "Alice"},
			{ID: "bob", Username: "bob", DisplayName: "Bob"},
		} {
			_, err := store.CreateUser(t.Context(), u)
			require.NoError(t, err)
		}

		// Create quest for alice
		quest := createQuestAs(t, srv, "alice", "title")

		entry := quests.EntryTextContent{
			Title:       "  Title     ",
			Description: "     Description ",
		}
		raw, err := json.Marshal(entry)
		require.NoError(t, err)

		createEntryRequest := quests.CreateEntryRequest{
			Type:    quests.Text,
			Content: raw,
		}

		status, _ := doRequestAs(t, srv,
			"bob",
			http.MethodPost,
			"/api/v1/quests/"+quest.Id+"/entries",
			createEntryRequest)

		require.Equal(t, http.StatusNotFound, status)
	})
}

func TestListQuestEntries(t *testing.T) {
	t.Run("create 3 entries and list them for the quest", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")

		// Create 3 entries
		for range 3 {
			createEntry(t, srv, quest.Id, quests.Text)
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)

		require.Equal(t, http.StatusOK, status)
		pageRes := decodeEntryPage(t, body)

		require.Equal(t, 3, len(pageRes.Items))
		for _, entry := range pageRes.Items {
			require.NotEmpty(t, entry.Id)
			require.Equal(t, quests.Text, entry.Type)
		}
	})
	t.Run("get a status change entry saved directly to the store", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")
		content := quests.EntryStatusChangeContent{
			OldStatus: string(quests.Started),
			NewStatus: string(quests.Completed),
		}
		raw, err := json.Marshal(content)
		require.NoError(t, err)

		createdEntry, err := store.CreateQuestEntry(t.Context(), db.CreateQuestEntryParams{
			QuestID: toUUID(t, quest.Id),
			UserID:  quest.UserId,
			Type:    string(quests.StatusChange),
			Content: raw,
		})
		require.NoError(t, err)

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)
		require.Equal(t, http.StatusOK, status)
		page := decodeEntryPage(t, body)
		require.Len(t, page.Items, 1)
		require.Equal(t, createdEntry.ID.String(), page.Items[0].Id)
		require.Equal(t, quests.StatusChange, page.Items[0].Type)
	})
	t.Run("create multiple quests and entries, response only contains the entries for the chosen quest", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		// Create 2 quests
		quest1 := createQuest(t, srv, "title1")
		quest2 := createQuest(t, srv, "title2")

		// Create 3 entries for each
		for range 3 {
			createEntry(t, srv, quest1.Id, quests.Text)
			createEntry(t, srv, quest2.Id, quests.Link)
		}

		// Get entries for quest1
		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest1.Id+"/entries",
			nil)

		require.Equal(t, http.StatusOK, status)
		pageRes := decodeEntryPage(t, body)

		// Validate entries are as expected
		require.Equal(t, 3, len(pageRes.Items))
		for _, entry := range pageRes.Items {
			require.NotEmpty(t, entry.Id)
			require.Equal(t, quests.Text, entry.Type)
		}
	})
	t.Run("getting another user's quest entries should fail", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})

		// Set up 2 users
		for _, u := range []db.CreateUserParams{
			{ID: "alice", Username: "alice", DisplayName: "Alice"},
			{ID: "bob", Username: "bob", DisplayName: "Bob"},
		} {
			_, err := store.CreateUser(t.Context(), u)
			require.NoError(t, err)
		}

		// Create quest for alice
		quest := createQuestAs(t, srv, "alice", "title1")

		// Create 3 entries for Alice's quest
		for range 3 {
			createEntryAs(t, srv, "alice", quest.Id, quests.Text)
		}

		// Try to get Alice's quests as bob
		status, _ := doRequestAs(t, srv,
			"bob",
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)

		require.Equal(t, http.StatusNotFound, status)
	})
	// TODO consider changing to entry with unknown type (page of entries returns the page without the entry)
	t.Run("invalid entry fails the whole page", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")
		// Save a regular entry
		createEntry(t, srv, quest.Id, quests.Text)

		// Save entry with invalid type directly to the store
		entry := quests.EntryTextContent{
			Title:       "Title",
			Description: "Description",
		}
		raw, err := json.Marshal(entry)
		require.NoError(t, err)

		_, err = store.CreateQuestEntry(t.Context(), db.CreateQuestEntryParams{
			QuestID: toUUID(t, quest.Id),
			UserID:  quest.UserId,
			Type:    "invalid",
			Content: raw,
		})
		require.NoError(t, err)

		status, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)

		require.Equal(t, http.StatusInternalServerError, status)
	})
	t.Run("get a mixed result of entry types", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")

		// Create 2 entries of each type
		for range 2 {
			createEntry(t, srv, quest.Id, quests.Text)
			createEntry(t, srv, quest.Id, quests.Link)
			createEntry(t, srv, quest.Id, quests.Image)
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)

		require.Equal(t, http.StatusOK, status)
		pageRes := decodeEntryPage(t, body)

		require.Equal(t, 6, len(pageRes.Items))
		entryCounter := make(map[quests.EntryType]int)
		for _, entry := range pageRes.Items {
			require.NotEmpty(t, entry.Id)

			entryCounter[entry.Type]++
		}

		// Ensure we have 2 entries of each of the 3 types
		require.Equal(t, 3, len(entryCounter))
		for _, v := range entryCounter {
			require.Equal(t, 2, v)
		}
	})
}

// TODO deleting a user deletes all quests and quest images

func TestListQuestEntriesCursor(t *testing.T) {
	t.Run("get a single page without a next cursor", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		quest := createQuest(t, srv, "title")
		createEntry(t, srv, quest.Id, quests.Text)

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)

		require.Equal(t, http.StatusOK, status)
		receivedPage := decodeEntryPage(t, body)

		require.Equal(t, 1, len(receivedPage.Items))
		require.Nil(t, receivedPage.NextCursor)
	})
	t.Run("get a single page with a limit of 1 has a next cursor", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		quest := createQuest(t, srv, "title")
		for range 2 {
			createEntry(t, srv, quest.Id, quests.Text)
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries?limit=1",
			nil)

		require.Equal(t, http.StatusOK, status)
		receivedPage := decodeEntryPage(t, body)

		require.Equal(t, 1, len(receivedPage.Items))
		require.NotNil(t, receivedPage.NextCursor)
	})
	t.Run("default limit is used when no limit is set", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		quest := createQuest(t, srv, "title")
		for range 100 {
			createEntry(t, srv, quest.Id, quests.Text)
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)

		require.Equal(t, http.StatusOK, status)
		receivedPage := decodeEntryPage(t, body)

		// Page has default limit and a next cursor
		require.Equal(t, pagination.DefaultLimit, len(receivedPage.Items))
		require.NotNil(t, receivedPage.NextCursor)
	})
	t.Run("max limit is used when a value too large is used", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		quest := createQuest(t, srv, "title")
		for range 100 {
			createEntry(t, srv, quest.Id, quests.Text)
		}

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries?limit=100",
			nil)

		require.Equal(t, http.StatusOK, status)
		receivedPage := decodeEntryPage(t, body)

		// Page has max limit and a next cursor
		require.Equal(t, pagination.MaxLimit, len(receivedPage.Items))
		require.NotNil(t, receivedPage.NextCursor)
	})
	t.Run("next cursor returns the following page", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")

		quest := createQuest(t, srv, "title")
		// Create 10 entries
		for range 10 {
			createEntry(t, srv, quest.Id, quests.Text)
		}

		// Fetch 5
		status1, body1 := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries?limit=5",
			nil)

		require.Equal(t, http.StatusOK, status1)
		receivedPage1 := decodeEntryPage(t, body1)

		// Page has 5 elements and a next cursor
		require.Equal(t, 5, len(receivedPage1.Items))
		require.NotNil(t, receivedPage1.NextCursor)

		// Fetch next 5
		status2, body2 := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries?cursor="+*receivedPage1.NextCursor,
			nil)

		require.Equal(t, http.StatusOK, status2)
		receivedPage2 := decodeEntryPage(t, body2)

		// Last 5 element and nil cursor
		require.Equal(t, 5, len(receivedPage2.Items))
		require.Nil(t, receivedPage2.NextCursor)

		// Check if we got all 10 created entries
		seen := make(map[string]struct{})
		for _, v := range receivedPage1.Items {
			seen[v.Id] = struct{}{}
		}
		for _, v := range receivedPage2.Items {
			seen[v.Id] = struct{}{}
		}

		require.Equal(t, 10, len(seen))
	})
	t.Run("cursor has an invalid id", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")
		createEntry(t, srv, quest.Id, quests.Text)
		invalidCursor, err := pagination.Encode(quests.EntryCursor{
			Id:        "not-a-uuid",
			CreatedAt: time.Date(2026, time.December, 30, 22, 0, 0, 0, time.UTC)})
		require.NoError(t, err)

		status, _ := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries?cursor="+invalidCursor,
			nil)

		require.Equal(t, http.StatusBadRequest, status)
	})
}

func TestDeleteEntry(t *testing.T) {
	t.Run("delete a text entry", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")
		entry := createEntry(t, srv, quest.Id, quests.Text)

		status, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id+"/entries/"+entry.Id,
			nil)
		require.Equal(t, http.StatusNoContent, status)

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)
		require.Equal(t, http.StatusOK, status)
		require.Empty(t, decodeEntryPage(t, body).Items)
	})
	t.Run("delete a link entry", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")
		entry := createEntry(t, srv, quest.Id, quests.Link)

		status, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id+"/entries/"+entry.Id,
			nil)
		require.Equal(t, http.StatusNoContent, status)

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)
		require.Equal(t, http.StatusOK, status)
		require.Empty(t, decodeEntryPage(t, body).Items)
	})
	t.Run("deleting an image entry removes its image from storage", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")
		entry := createEntry(t, srv, quest.Id, quests.Image)

		savedEntry, err := store.GetQuestEntry(t.Context(), db.GetQuestEntryParams{
			ID:      toUUID(t, entry.Id),
			QuestID: toUUID(t, quest.Id),
		})
		require.NoError(t, err)
		imageContent := decodeJSON[quests.EntryImageContent](t, savedEntry.Content)

		status, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id+"/entries/"+entry.Id,
			nil)
		require.Equal(t, http.StatusNoContent, status)
		requireObjectDeleted(t, objStorage, imageContent.ImageKey)
	})
	t.Run("delete a status change entry saved directly to the store", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")
		raw, err := json.Marshal(quests.EntryStatusChangeContent{
			OldStatus: string(quests.Started),
			NewStatus: string(quests.Completed),
		})
		require.NoError(t, err)

		createdEntry, err := store.CreateQuestEntry(t.Context(), db.CreateQuestEntryParams{
			QuestID: toUUID(t, quest.Id),
			UserID:  quest.UserId,
			Type:    string(quests.StatusChange),
			Content: raw,
		})
		require.NoError(t, err)

		status, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id+"/entries/"+createdEntry.ID.String(),
			nil)
		require.Equal(t, http.StatusNoContent, status)

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)
		require.Equal(t, http.StatusOK, status)
		require.Empty(t, decodeEntryPage(t, body).Items)
	})
	t.Run("deleting an entry leaves other quest entries intact", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")
		entryToDelete := createEntry(t, srv, quest.Id, quests.Text)
		entryToKeep := createEntry(t, srv, quest.Id, quests.Link)

		status, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id+"/entries/"+entryToDelete.Id,
			nil)
		require.Equal(t, http.StatusNoContent, status)

		status, body := doRequest(t, srv,
			http.MethodGet,
			"/api/v1/quests/"+quest.Id+"/entries",
			nil)
		require.Equal(t, http.StatusOK, status)
		remainingEntries := decodeEntryPage(t, body).Items
		require.Len(t, remainingEntries, 1)
		require.Equal(t, entryToKeep.Id, remainingEntries[0].Id)
	})
	t.Run("deleting another user's entry returns 404", func(t *testing.T) {
		srv, store := newTestServer(t, auth.Identity{Id: "id"})
		for _, user := range []db.CreateUserParams{
			{ID: "alice", Username: "alice", DisplayName: "Alice"},
			{ID: "bob", Username: "bob", DisplayName: "Bob"},
		} {
			_, err := store.CreateUser(t.Context(), user)
			require.NoError(t, err)
		}
		quest := createQuestAs(t, srv, "alice", "title")
		entry := createEntryAs(t, srv, "alice", quest.Id, quests.Text)

		status, _ := doRequestAs(t, srv,
			"bob",
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id+"/entries/"+entry.Id,
			nil)
		require.Equal(t, http.StatusNotFound, status)
	})
	t.Run("deleting an entry through a different quest returns 404", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")
		otherQuest := createQuest(t, srv, "other title")
		entry := createEntry(t, srv, quest.Id, quests.Text)

		status, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+otherQuest.Id+"/entries/"+entry.Id,
			nil)
		require.Equal(t, http.StatusNotFound, status)
	})
	t.Run("deleting a nonexistent entry returns 404", func(t *testing.T) {
		srv, _ := newTestServer(t, auth.Identity{Id: "id"})
		createUser(t, srv, "tester")
		quest := createQuest(t, srv, "title")

		status, _ := doRequest(t, srv,
			http.MethodDelete,
			"/api/v1/quests/"+quest.Id+"/entries/"+uuid.NewString(),
			nil)
		require.Equal(t, http.StatusNotFound, status)
	})
}
