package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cptallergy/sidequest-api/internal/lib/pagination"
	"github.com/cptallergy/sidequest-api/internal/quests"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

const testUserHeader = "X-Test-User-Id"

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

func toUUID(t *testing.T, str string) pgtype.UUID {
	t.Helper()

	var uuid pgtype.UUID
	require.NoError(t, uuid.Scan(str))
	return uuid
}

func decodeJSON[T any](t *testing.T, raw []byte) T {
	t.Helper()

	var v T
	require.NoError(t, json.Unmarshal(raw, &v))
	return v
}

type entryResponseJson struct {
	quests.EntryResponse
	Content json.RawMessage `json:"content"`
}

func decodeEntry(t *testing.T, raw entryResponseJson) quests.EntryResponse {
	t.Helper()

	entry := raw.EntryResponse

	switch entry.Type {
	case quests.Text:
		var c quests.EntryTextContent
		require.NoError(t, json.Unmarshal(raw.Content, &c))
		entry.Content = c
	case quests.StatusChange:
		var c quests.EntryStatusChangeContent
		require.NoError(t, json.Unmarshal(raw.Content, &c))
		entry.Content = c
	case quests.Link:
		var c quests.EntryLinkContent
		require.NoError(t, json.Unmarshal(raw.Content, &c))
		entry.Content = c
	case quests.Image:
		var c quests.EntryImageContentResponse
		require.NoError(t, json.Unmarshal(raw.Content, &c))
		entry.Content = c
	}

	return entry
}

func decodeEntryPage(t *testing.T, body []byte) pagination.PageResponse[quests.EntryResponse] {
	t.Helper()

	var raw pagination.PageResponse[entryResponseJson]
	require.NoError(t, json.Unmarshal(body, &raw))

	items := make([]quests.EntryResponse, 0, len(raw.Items))
	for _, item := range raw.Items {
		items = append(items, decodeEntry(t, item))
	}

	return pagination.PageResponse[quests.EntryResponse]{
		Items:      items,
		NextCursor: raw.NextCursor,
	}
}
