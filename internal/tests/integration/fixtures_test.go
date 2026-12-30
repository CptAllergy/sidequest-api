package integration

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cptallergy/sidequest-api/internal/lib/storage"
	"github.com/cptallergy/sidequest-api/internal/media"
	"github.com/cptallergy/sidequest-api/internal/quests"
	"github.com/cptallergy/sidequest-api/internal/users"
	"github.com/stretchr/testify/require"
)

func getUser(t *testing.T, srv *httptest.Server, username string) users.UserResponse {
	t.Helper()

	status, body := doRequest(t, srv,
		http.MethodGet,
		fmt.Sprintf("/api/v1/users/%s", username),
		nil)

	require.Equal(t, http.StatusOK, status)

	return decodeJSON[users.UserResponse](t, body)
}

func createUser(t *testing.T, srv *httptest.Server, username string) users.UserResponse {
	t.Helper()

	createUserRequest := users.CreateUserRequest{
		Username: username,
	}

	status, body := doRequest(t, srv,
		http.MethodPost,
		"/api/v1/users",
		createUserRequest)
	require.Equal(t, http.StatusOK, status)

	return decodeJSON[users.UserResponse](t, body)
}

func createQuest(t *testing.T, srv *httptest.Server, title string) quests.QuestResponse {
	t.Helper()
	return createQuestAs(t, srv, "", title)
}

func createQuestAs(t *testing.T, srv *httptest.Server, userId string, title string) quests.QuestResponse {
	t.Helper()

	createQuestRequest := quests.CreateQuestRequest{
		Title:       title,
		Description: nil,
		Type:        quests.Game,
		Status:      quests.Started,
	}

	status, body := doRequestAs(t, srv,
		userId,
		http.MethodPost,
		"/api/v1/quests",
		createQuestRequest)
	require.Equal(t, http.StatusOK, status)

	return decodeJSON[quests.QuestResponse](t, body)
}

func createQuestWithImage(t *testing.T, srv *httptest.Server, title string) quests.QuestResponse {
	t.Helper()
	return createQuestWithImageAs(t, srv, "", title)
}

func createQuestWithImageAs(t *testing.T, srv *httptest.Server, userId string, title string) quests.QuestResponse {
	t.Helper()

	tmpKey := uploadTestImage(t, srv, "")

	createQuestRequest := quests.CreateQuestRequest{
		Title:       title,
		Description: nil,
		Type:        quests.Game,
		Status:      quests.Started,
		ImageKey:    &tmpKey,
	}

	status, body := doRequestAs(t, srv,
		userId,
		http.MethodPost,
		"/api/v1/quests",
		createQuestRequest)
	require.Equal(t, http.StatusOK, status)

	return decodeJSON[quests.QuestResponse](t, body)
}

func createEntry(t *testing.T, srv *httptest.Server, questId string, eType quests.EntryType) quests.EntryResponse {
	t.Helper()
	return createEntryAs(t, srv, "", questId, eType)
}

func createEntryAs(t *testing.T, srv *httptest.Server, userId string, questId string, eType quests.EntryType) quests.EntryResponse {
	t.Helper()

	var content quests.EntryContentUserInput
	switch eType {
	case quests.Text:
		content = quests.EntryTextContent{
			Title:       "Tit, userId stringle",
			Description: "Description",
		}
	case quests.Link:
		content = quests.EntryLinkContent{
			Title:       "Tit, userId stringle",
			Description: "Description",
			Url:         "https://example.com",
		}
	case quests.Image:
		tmpKey := uploadTestImage(t, srv, "")
		content = quests.EntryImageContent{
			Title:       "Title",
			ImageKey:    tmpKey,
			Description: "Description",
		}

	}

	contentJson, err := json.Marshal(content)
	require.NoError(t, err)

	createEntryRequest := quests.CreateEntryRequest{
		Type:    eType,
		Content: contentJson,
	}

	status, body := doRequestAs(t, srv,
		userId,
		http.MethodPost,
		"/api/v1/quests/"+questId+"/entries",
		createEntryRequest)
	require.Equal(t, http.StatusOK, status)

	var receivedEntryJson entryResponseJson
	require.NoError(t, json.Unmarshal(body, &receivedEntryJson))

	return decodeEntry(t, receivedEntryJson)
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
		ImageKey string            `json:"imageKey"`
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
	require.NotEmpty(t, presign.URL)
	require.NotEmpty(t, presign.ImageKey)
	return presign.ImageKey
}

func requireObjectDeleted(t *testing.T, objStorage storage.Storage, key string) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		_, err := objStorage.HeadObject(t.Context(), key)
		if errors.Is(err, storage.ErrObjectNotFound) {
			return
		}
		if err != nil {
			t.Fatalf("head object %q: %v", key, err)
		}

		time.Sleep(100 * time.Millisecond)
	}

	t.Fatalf("object %q still exists after 5s", key)
}
