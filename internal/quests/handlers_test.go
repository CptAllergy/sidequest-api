package quests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cptallergy/sidequest-api/internal/lib/auth"
	"github.com/cptallergy/sidequest-api/internal/lib/pagination"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// TODO may need to close all body responses
func TestHandler_Create_Ok(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		quest CreateQuestRequest
	}{
		"all fields": {
			quest: validCreateQuestRequest(),
		},
		"missing image": {
			quest: CreateQuestRequest{
				Title:       "test title",
				Description: new("test description"),
				Type:        Book,
				Status:      Started,
			},
		},
		"nil image": {
			quest: CreateQuestRequest{
				Title:       "test title",
				Description: new("test description"),
				Type:        Book,
				Status:      Started,
				ImageKey:    nil,
			},
		},
		"missing description": {
			quest: CreateQuestRequest{
				Title:    "test title",
				Type:     Book,
				Status:   Started,
				ImageKey: new("test-image-url"),
			},
		},
		"nil description": {
			quest: CreateQuestRequest{
				Title:       "test title",
				Description: nil,
				Type:        Book,
				Status:      Started,
				ImageKey:    new("test-image-url"),
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, service := setupHandler(t)
			service.On("Create", mock.Anything, "user-id", mock.Anything).
				Return(mockQuest(), nil).
				Once()

			res := createQuestRequest(t, h, true, tt.quest)

			assert.Equal(t, http.StatusOK, res.Code)
			service.AssertExpectations(t)

			var questRes QuestResponse
			require.NoError(t, json.Unmarshal(res.Body.Bytes(), &questRes))
			assert.Equal(t, "quest-id", questRes.Id)
			assert.Equal(t, "test title", questRes.Title)
			assert.Equal(t, Book, questRes.Type)
			assert.Equal(t, Started, questRes.Status)
		})
	}
}

func TestHandler_Create_BadRequest(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		quest CreateQuestRequest
	}{
		"empty": {
			quest: CreateQuestRequest{
				Title:       "",
				Description: nil,
				Type:        "",
				Status:      "",
				ImageKey:    nil,
			},
		},
		"missing title": {
			quest: CreateQuestRequest{
				Title:       "",
				Description: new("description"),
				Type:        "BOOK",
				Status:      "STARTED",
				ImageKey:    new("test-image-url"),
			},
		},
		"title exceeds maximum length": {
			quest: CreateQuestRequest{
				Title:       strings.Repeat("a", 101),
				Description: new("description"),
				Type:        Book,
				Status:      Started,
				ImageKey:    new("test-image-url"),
			},
		},
		"description exceeds maximum length": {
			quest: CreateQuestRequest{
				Title:       "title",
				Description: new(strings.Repeat("a", 2001)),
				Type:        Book,
				Status:      Started,
				ImageKey:    new("test-image-url"),
			},
		},
		"image key exceeds maximum length": {
			quest: CreateQuestRequest{
				Title:       "title",
				Description: new("description"),
				Type:        Book,
				Status:      Started,
				ImageKey:    new(strings.Repeat("a", 256)),
			},
		},
		"invalid type": {
			quest: CreateQuestRequest{
				Title:       "title",
				Description: new("description"),
				Type:        "invalid",
				Status:      "STARTED",
				ImageKey:    new("test-image-url"),
			},
		},
		"invalid status": {
			quest: CreateQuestRequest{
				Title:       "title",
				Description: new("description"),
				Type:        "BOOK",
				Status:      "invalid",
				ImageKey:    new("test-image-url"),
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, service := setupHandler(t)

			res := createQuestRequest(t, h, true, tt.quest)

			assert.Equal(t, http.StatusBadRequest, res.Code)
			service.AssertNotCalled(t, "Create")
		})
	}
}

func TestHandler_Create_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	res := createQuestRequest(t, h, false, validCreateQuestRequest())

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertNotCalled(t, "Create")
}

func TestHandler_Create_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Create", mock.Anything, "user-id", validCreateQuestRequest()).
		Return(Quest{}, errors.New("some error")).
		Once()

	res := createQuestRequest(t, h, true, validCreateQuestRequest())

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_GetById_Ok(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetById", mock.Anything, "user-id", "quest-id").
		Return(mockQuest(), nil).
		Once()

	res := getByIdRequest(t, h, true, "quest-id")

	assert.Equal(t, http.StatusOK, res.Code)
	service.AssertExpectations(t)

	var questRes QuestResponse
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &questRes))
	assert.Equal(t, "quest-id", questRes.Id)
	assert.Equal(t, "user-id", questRes.UserId)
	assert.Equal(t, "test title", questRes.Title)
	assert.Equal(t, Book, questRes.Type)
	assert.Equal(t, Started, questRes.Status)
}

func TestHandler_GetById_NotFound(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetById", mock.Anything, "user-id", "quest-id").
		Return(Quest{}, ErrQuestNotFound).
		Once()

	res := getByIdRequest(t, h, true, "quest-id")

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_GetById_Forbidden(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetById", mock.Anything, "user-id", "quest-id").
		Return(Quest{}, ErrForbidden).
		Once()

	res := getByIdRequest(t, h, true, "quest-id")

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_GetById_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	res := getByIdRequest(t, h, false, "quest-id")

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertNotCalled(t, "GetById")
}

func TestHandler_GetById_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("GetById", mock.Anything, "user-id", "quest-id").
		Return(Quest{}, errors.New("some error")).
		Once()

	res := getByIdRequest(t, h, true, "quest-id")

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_ListMine_Ok(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		page pagination.Page[Quest]
	}{
		"1 item": {
			page: pagination.Page[Quest]{
				Items: []Quest{
					mockQuest(),
				},
				HasMore: false,
			},
		},
		"1 item with more": {
			page: pagination.Page[Quest]{
				Items: []Quest{
					mockQuest(),
				},
				HasMore: true,
			},
		},
		"empty items": {
			page: pagination.Page[Quest]{
				Items:   []Quest{},
				HasMore: false,
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h, service := setupHandler(t)
			service.On("ListByUserId", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return(tt.page, nil).
				Once()

			res := listMineRequest(t, h, true, "", "")

			assert.Equal(t, http.StatusOK, res.Code)
			service.AssertExpectations(t)

			var pageRes pagination.PageResponse[QuestResponse]
			require.NoError(t, json.Unmarshal(res.Body.Bytes(), &pageRes))

			if tt.page.HasMore {
				assert.NotNil(t, pageRes.NextCursor)
			} else {
				assert.Nil(t, pageRes.NextCursor)
			}
			assert.Equal(t, len(tt.page.Items), len(pageRes.Items))
		})
	}
}

func TestHandler_ListMine_BadRequest(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		limit  string
		cursor string
	}{
		"negative limit": {
			limit:  "?limit=-1",
			cursor: "",
		},
		"zero limit": {
			limit:  "?limit=0",
			cursor: "",
		},
		"invalid limit": {
			limit:  "?limit=notANumber",
			cursor: "",
		},
		"invalid cursor": {
			limit:  "",
			cursor: "?cursor=invalid",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h, service := setupHandler(t)
			res := listMineRequest(t, h, true, tt.limit, tt.cursor)

			assert.Equal(t, http.StatusBadRequest, res.Code)
			service.AssertNotCalled(t, "ListByUserId")
		})
	}
}

func TestHandler_ListMine_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	res := listMineRequest(t, h, false, "", "")

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_ListMine_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("ListByUserId", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(pagination.Page[Quest]{}, errors.New("some error")).
		Once()

	res := listMineRequest(t, h, true, "", "")
	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_Delete_Ok(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Delete", mock.Anything, "user-id", "quest-id").
		Return(nil).
		Once()

	res := deleteQuestRequest(t, h, true, "quest-id")

	assert.Equal(t, http.StatusNoContent, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_Delete_NotFound(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Delete", mock.Anything, "user-id", "quest-id").
		Return(ErrQuestNotFound).
		Once()

	res := deleteQuestRequest(t, h, true, "quest-id")

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_Delete_Forbidden(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Delete", mock.Anything, "user-id", "quest-id").
		Return(ErrForbidden).
		Once()

	res := deleteQuestRequest(t, h, true, "quest-id")

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_Delete_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	res := deleteQuestRequest(t, h, false, "quest-id")

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertNotCalled(t, "Delete")
}

func TestHandler_Delete_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("Delete", mock.Anything, "user-id", "quest-id").
		Return(errors.New("some error")).
		Once()

	res := deleteQuestRequest(t, h, true, "quest-id")

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_CreateEntry_Ok(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		entryType EntryType
		input     EntryContentUserInput
		returned  EntryContent
		response  EntryContentResponse
	}{
		"text": {
			entryType: Text,
			input: EntryTextContent{
				Title:       "test title",
				Description: "test description",
			},
			returned: EntryTextContent{
				Title:       "test title",
				Description: "test description",
			},
			response: EntryTextContent{
				Title:       "test title",
				Description: "test description",
			},
		},
		"link": {
			entryType: Link,
			input: EntryLinkContent{
				Title:       "test title",
				Url:         "https://example.com",
				Description: "test description",
			},
			returned: EntryLinkContent{
				Title:       "test title",
				Url:         "https://example.com",
				Description: "test description",
			},
			response: EntryLinkContent{
				Title:       "test title",
				Url:         "https://example.com",
				Description: "test description",
			},
		},
		"link without description": {
			entryType: Link,
			input: EntryLinkContent{
				Title: "test title",
				Url:   "https://example.com",
			},
			returned: EntryLinkContent{
				Title: "test title",
				Url:   "https://example.com",
			},
			response: EntryLinkContent{
				Title: "test title",
				Url:   "https://example.com",
			},
		},
		"image": {
			entryType: Image,
			input: EntryImageContent{
				Title:       "test title",
				ImageKey:    "some-key.jpg",
				Description: "test description",
			},
			returned: EntryImageContent{
				Title:       "test title",
				ImageKey:    "some-key.jpg",
				ImageUrl:    "https://cdn.example.com/some-key.jpg",
				Description: "test description",
			},
			response: EntryImageContentResponse{
				Title:       "test title",
				ImageUrl:    "https://cdn.example.com/some-key.jpg",
				Description: "test description",
			},
		},
		"image without description": {
			entryType: Image,
			input: EntryImageContent{
				Title:    "test title",
				ImageKey: "some-key.jpg",
			},
			returned: EntryImageContent{
				Title:    "test title",
				ImageKey: "some-key.jpg",
				ImageUrl: "https://cdn.example.com/some-key.jpg",
			},
			response: EntryImageContentResponse{
				Title:    "test title",
				ImageUrl: "https://cdn.example.com/some-key.jpg",
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h, service := setupHandler(t)

			input := EntryUserInput{
				Type:    tt.entryType,
				Content: tt.input,
			}

			// Mock takes the input, which checks if it is an exact match to what is decoded in the request
			service.On("CreateUserEntry", mock.Anything, "user-id", "quest-id", input).
				Return(Entry{
					Id:      "entry-id",
					QuestId: "quest-id",
					UserId:  "user-id",
					Type:    tt.entryType,
					Content: tt.returned,
				}, nil).
				Once()

			res := createEntryRequest(t, h, true, "quest-id", createEntryBody(t, input))

			assert.Equal(t, http.StatusOK, res.Code)
			service.AssertExpectations(t)

			// Parse response with json content to compare with expected returned value, avoids complex decoding
			var response struct {
				Id      string          `json:"id"`
				QuestId string          `json:"questId"`
				UserId  string          `json:"userId"`
				Type    EntryType       `json:"type"`
				Content json.RawMessage `json:"content"`
			}
			require.NoError(t, json.Unmarshal(res.Body.Bytes(), &response))

			assert.Equal(t, "entry-id", response.Id)
			assert.Equal(t, "quest-id", response.QuestId)
			assert.Equal(t, "user-id", response.UserId)
			assert.Equal(t, tt.entryType, response.Type)

			// Compare the content cleanly using JSON equality
			expectedContent, err := json.Marshal(tt.response)
			require.NoError(t, err)

			assert.JSONEq(t, string(expectedContent), string(response.Content))
		})
	}
}

func TestHandler_CreateEntry_BadRequest(t *testing.T) {
	t.Parallel()

	tests := map[string]CreateEntryRequest{
		"missing type": {
			Content: mustMarshal(t, EntryTextContent{
				Title:       "test title",
				Description: "test description",
			}),
		},
		"missing content": {
			Type: Text,
		},
		"unknown type": {
			Type:    EntryType("UNKNOWN"),
			Content: json.RawMessage(`{}`),
		},
		"unsupported status change type": {
			Type: StatusChange,
			Content: mustMarshal(t, EntryStatusChangeContent{
				OldStatus: "STARTED",
				NewStatus: "COMPLETED",
			}),
		},
		"text content has wrong shape": {
			Type:    Text,
			Content: json.RawMessage(`"not an object"`),
		},
		"text missing title": createEntryBody(t, EntryUserInput{
			Type: Text,
			Content: EntryTextContent{
				Description: "test description",
			},
		}),
		"text missing description": createEntryBody(t, EntryUserInput{
			Type: Text,
			Content: EntryTextContent{
				Title: "test title",
			},
		}),
		"text title exceeds maximum length": createEntryBody(t, EntryUserInput{
			Type: Text,
			Content: EntryTextContent{
				Title:       strings.Repeat("a", 101),
				Description: "test description",
			},
		}),
		"text description exceeds max length": createEntryBody(t, EntryUserInput{
			Type: Text,
			Content: EntryTextContent{
				Title:       "test title",
				Description: strings.Repeat("a", 2001),
			},
		}),
		"image missing image key": createEntryBody(t, EntryUserInput{
			Type: Image,
			Content: EntryImageContent{
				Title:       "test title",
				Description: "test description",
			},
		}),
		"image title exceeds maximum length": createEntryBody(t, EntryUserInput{
			Type: Image,
			Content: EntryImageContent{
				Title:    strings.Repeat("a", 101),
				ImageKey: "tmp/image-id",
			},
		}),
		"image description exceeds max length": createEntryBody(t, EntryUserInput{
			Type: Image,
			Content: EntryImageContent{
				ImageKey:    "tmp/image-id",
				Description: strings.Repeat("a", 2001),
			},
		}),
		"image key exceeds max length": createEntryBody(t, EntryUserInput{
			Type: Image,
			Content: EntryImageContent{
				ImageKey: strings.Repeat("a", 256),
			},
		}),
		"link missing url": createEntryBody(t, EntryUserInput{
			Type: Link,
			Content: EntryLinkContent{
				Title:       "test title",
				Description: "test description",
			},
		}),
		"link title exceeds maximum length": createEntryBody(t, EntryUserInput{
			Type: Link,
			Content: EntryLinkContent{
				Title: strings.Repeat("a", 101),
				Url:   "https://example.com",
			},
		}),
		"link description exceeds max length": createEntryBody(t, EntryUserInput{
			Type: Link,
			Content: EntryLinkContent{
				Url:         "https://example.com",
				Description: strings.Repeat("a", 2001),
			},
		}),
		"link url exceeds max length": createEntryBody(t, EntryUserInput{
			Type: Link,
			Content: EntryLinkContent{
				Url: "https://" + strings.Repeat("a", 2049) + "example.com",
			},
		}),
		"link invalid url": createEntryBody(t, EntryUserInput{
			Type: Link,
			Content: EntryLinkContent{
				Url: "not a url",
			},
		}),
	}

	for name, request := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h, service := setupHandler(t)
			res := createEntryRequest(t, h, true, "quest-id", request)

			assert.Equal(t, http.StatusBadRequest, res.Code)
			service.AssertNotCalled(t, "CreateUserEntry")
		})
	}
}

func TestHandler_CreateEntry_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)

	res := createEntryRequest(t, h, false, "quest-id", validCreateEntryRequest(t))

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertNotCalled(t, "CreateUserEntry")
}

func TestHandler_CreateEntry_NotFound(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("CreateUserEntry", mock.Anything, "user-id", "quest-id", mock.Anything).
		Return(Entry{}, ErrQuestNotFound).
		Once()

	res := createEntryRequest(t, h, true, "quest-id", validCreateEntryRequest(t))

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_CreateEntry_Forbidden(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("CreateUserEntry", mock.Anything, "user-id", "quest-id", mock.Anything).
		Return(Entry{}, ErrForbidden).
		Once()

	res := createEntryRequest(t, h, true, "quest-id", validCreateEntryRequest(t))

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_CreateEntry_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("CreateUserEntry", mock.Anything, "user-id", "quest-id", mock.Anything).
		Return(Entry{}, errors.New("some error")).
		Once()

	res := createEntryRequest(t, h, true, "quest-id", validCreateEntryRequest(t))

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_ListQuestEntries_Ok(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		page     pagination.Page[Entry]
		response pagination.PageResponse[EntryResponse]
	}{
		"1 item": {
			page: pagination.Page[Entry]{
				Items: []Entry{
					{
						Id:      "quest-id",
						QuestId: "quest-id",
						UserId:  "user-id",
						Type:    Text,
						Content: EntryTextContent{
							Title: "test title",
						},
						CreatedAt: time.Now().UTC(),
						UpdatedAt: time.Now().UTC(),
					},
				},
				HasMore: false,
			},
			response: pagination.PageResponse[EntryResponse]{
				Items: []EntryResponse{
					{
						Id:      "quest-id",
						QuestId: "quest-id",
						UserId:  "user-id",
						Type:    Text,
						Content: EntryTextContent{
							Title: "test title",
						},
						CreatedAt: time.Now().UTC(),
						UpdatedAt: time.Now().UTC(),
					},
				},
			},
		},
		"1 item with more": {
			page: pagination.Page[Entry]{
				Items: []Entry{
					{
						Id:      "quest-id",
						QuestId: "quest-id",
						UserId:  "user-id",
						Type:    Text,
						Content: EntryTextContent{
							Title: "test title",
						},
						CreatedAt: time.Now().UTC(),
						UpdatedAt: time.Now().UTC(),
					},
				},
				HasMore: true,
			},
			response: pagination.PageResponse[EntryResponse]{
				Items: []EntryResponse{
					{
						Id:      "quest-id",
						QuestId: "quest-id",
						UserId:  "user-id",
						Type:    Text,
						Content: EntryTextContent{
							Title: "test title",
						},
						CreatedAt: time.Now().UTC(),
						UpdatedAt: time.Now().UTC(),
					},
				},
			},
		},
		"empty items": {
			page: pagination.Page[Entry]{
				Items:   []Entry{},
				HasMore: false,
			},
			response: pagination.PageResponse[EntryResponse]{
				Items: []EntryResponse{},
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h, service := setupHandler(t)
			service.On("ListEntries", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return(tt.page, nil).
				Once()

			res := listQuestEntriesRequest(t, h, true, "quest-id", "", "")

			assert.Equal(t, http.StatusOK, res.Code)
			service.AssertExpectations(t)

			// Parse response with json content to compare with expected returned value, avoids complex decoding
			var pageResponse struct {
				Items []struct {
					Id      string          `json:"id"`
					QuestId string          `json:"questId"`
					UserId  string          `json:"userId"`
					Type    EntryType       `json:"type"`
					Content json.RawMessage `json:"content"`
				}
				NextCursor *string
			}
			require.NoError(t, json.Unmarshal(res.Body.Bytes(), &pageResponse))

			// Check cursor
			if tt.page.HasMore {
				assert.NotNil(t, pageResponse.NextCursor)
			} else {
				assert.Nil(t, pageResponse.NextCursor)
			}

			assert.Equal(t, len(tt.response.Items), len(pageResponse.Items))

			for idx := range pageResponse.Items {
				// Compare the content cleanly using JSON equality
				expectedContent, err := json.Marshal(tt.response.Items[idx].Content)
				require.NoError(t, err)
				receivedContent := pageResponse.Items[idx].Content

				assert.JSONEq(t, string(expectedContent), string(receivedContent))
			}
		})
	}
}

func TestHandler_ListQuestEntries_BadRequest(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		limit  string
		cursor string
	}{
		"negative limit": {
			limit:  "?limit=-1",
			cursor: "",
		},
		"zero limit": {
			limit:  "?limit=0",
			cursor: "",
		},
		"invalid limit": {
			limit:  "?limit=notANumber",
			cursor: "",
		},
		"invalid cursor": {
			limit:  "",
			cursor: "?cursor=invalid",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h, service := setupHandler(t)
			res := listQuestEntriesRequest(t, h, true, "quest-id", tt.limit, tt.cursor)

			assert.Equal(t, http.StatusBadRequest, res.Code)
			service.AssertNotCalled(t, "ListEntries")
		})
	}
}

func TestHandler_ListQuestEntries_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	res := listQuestEntriesRequest(t, h, false, "quest-id", "", "")

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_ListQuestEntries_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("ListEntries", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(pagination.Page[Entry]{}, errors.New("some error")).
		Once()

	res := listQuestEntriesRequest(t, h, true, "quest-id", "", "")
	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_DeleteEntry_Ok(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("DeleteEntry", mock.Anything, "user-id", "quest-id", "entry-id").
		Return(nil).
		Once()

	res := deleteEntryRequest(t, h, true, "quest-id", "entry-id")

	assert.Equal(t, http.StatusNoContent, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_DeleteEntry_NotFound(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("DeleteEntry", mock.Anything, "user-id", "quest-id", "entry-id").
		Return(ErrEntryNotFound).
		Once()

	res := deleteEntryRequest(t, h, true, "quest-id", "entry-id")

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_DeleteEntry_Forbidden(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("DeleteEntry", mock.Anything, "user-id", "quest-id", "entry-id").
		Return(ErrForbidden).
		Once()

	res := deleteEntryRequest(t, h, true, "quest-id", "entry-id")

	assert.Equal(t, http.StatusNotFound, res.Code)
	service.AssertExpectations(t)
}

func TestHandler_DeleteEntry_Unauthorized(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	res := deleteEntryRequest(t, h, false, "quest-id", "entry-id")

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	service.AssertNotCalled(t, "DeleteEntry")
}

func TestHandler_DeleteEntry_InternalError(t *testing.T) {
	t.Parallel()

	h, service := setupHandler(t)
	service.On("DeleteEntry", mock.Anything, "user-id", "quest-id", "entry-id").
		Return(errors.New("some error")).
		Once()

	res := deleteEntryRequest(t, h, true, "quest-id", "entry-id")

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	service.AssertExpectations(t)
}

func createQuestRequest(t *testing.T, h *Handler, hasIdentity bool, quest CreateQuestRequest) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(quest)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/quests", bytes.NewReader(body))
	if hasIdentity {
		ctx := auth.SetIdentityToContext(req.Context(), auth.Identity{Id: "user-id"})
		req = req.WithContext(ctx)
	}

	res := httptest.NewRecorder()
	h.Create(res, req)
	return res
}

func getByIdRequest(t *testing.T, h *Handler, hasIdentity bool, questId string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/quests/"+questId, nil)
	ctx := req.Context()
	if hasIdentity {
		ctx = auth.SetIdentityToContext(ctx, auth.Identity{Id: "user-id"})
	}

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", questId)
	ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)
	req = req.WithContext(ctx)

	res := httptest.NewRecorder()
	h.GetById(res, req)
	return res
}

func listMineRequest(t *testing.T, h *Handler, hasIdentity bool, limit string, cursor string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/quests"+limit+cursor, nil)
	if hasIdentity {
		ctx := auth.SetIdentityToContext(req.Context(), auth.Identity{Id: "user-id"})
		req = req.WithContext(ctx)
	}

	res := httptest.NewRecorder()
	h.ListMine(res, req)
	return res
}

func deleteQuestRequest(t *testing.T, h *Handler, hasIdentity bool, questId string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodDelete, "/quests/"+questId, nil)
	ctx := req.Context()
	if hasIdentity {
		ctx = auth.SetIdentityToContext(ctx, auth.Identity{Id: "user-id"})
	}

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", questId)
	ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)
	req = req.WithContext(ctx)

	res := httptest.NewRecorder()
	h.Delete(res, req)
	return res
}

func createEntryRequest(t *testing.T, h *Handler, hasIdentity bool, questId string, entry CreateEntryRequest) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(entry)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/quests/"+questId+"/entries", bytes.NewReader(body))
	ctx := req.Context()
	if hasIdentity {
		ctx = auth.SetIdentityToContext(ctx, auth.Identity{Id: "user-id"})
	}

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("questId", questId)
	ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

	req = req.WithContext(ctx)
	res := httptest.NewRecorder()

	h.CreateEntry(res, req)
	return res
}

func listQuestEntriesRequest(t *testing.T, h *Handler, hasIdentity bool, questId string, limit string, cursor string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/quests/"+questId+"/entries"+limit+cursor, nil)
	ctx := req.Context()
	if hasIdentity {
		ctx = auth.SetIdentityToContext(ctx, auth.Identity{Id: "user-id"})
	}

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", questId)
	ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

	req = req.WithContext(ctx)
	res := httptest.NewRecorder()

	h.ListQuestEntries(res, req)
	return res
}

func deleteEntryRequest(t *testing.T, h *Handler, hasIdentity bool, questId string, entryId string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodDelete, "/quests/"+questId+"/entries"+entryId, nil)
	ctx := req.Context()
	if hasIdentity {
		ctx = auth.SetIdentityToContext(ctx, auth.Identity{Id: "user-id"})
	}

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("questId", questId)
	routeCtx.URLParams.Add("entryId", entryId)
	ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)
	req = req.WithContext(ctx)

	res := httptest.NewRecorder()
	h.DeleteEntry(res, req)
	return res
}

func createEntryBody(t *testing.T, input EntryUserInput) CreateEntryRequest {
	t.Helper()

	content, err := json.Marshal(input.Content)
	require.NoError(t, err)

	return CreateEntryRequest{
		Type:    input.Type,
		Content: content,
	}
}

func validCreateQuestRequest() CreateQuestRequest {
	return CreateQuestRequest{
		Title:       "test title",
		Description: new("test description"),
		Type:        Book,
		Status:      Started,
		ImageKey:    new("test-image-url"),
	}
}

func validCreateEntryRequest(t *testing.T) CreateEntryRequest {
	t.Helper()

	return createEntryBody(t, EntryUserInput{
		Type: Text,
		Content: EntryTextContent{
			Title:       "test title",
			Description: "test description",
		},
	})
}

func mockQuest() Quest {
	now := time.Now().UTC()
	return Quest{
		Id:          "quest-id",
		UserId:      "user-id",
		Title:       "test title",
		Description: new("test description"),
		Type:        Book,
		Status:      Started,
		ImageUrl:    new("test-image-url"),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func mustMarshal(t *testing.T, value any) json.RawMessage {
	t.Helper()

	data, err := json.Marshal(value)
	require.NoError(t, err)

	return data
}

func setupValidator(t *testing.T) (*validator.Validate, error) {
	t.Helper()

	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := RegisterValidations(validate); err != nil {
		return nil, err
	}
	return validate, nil
}

func setupHandler(t *testing.T) (*Handler, *MockQuestService) {
	t.Helper()

	validate, err := setupValidator(t)
	transform := modifiers.New()
	require.NoError(t, err)

	service := &MockQuestService{}
	handler := NewHandler(service, validate, transform)

	return handler, service
}

type MockQuestService struct {
	mock.Mock
}

func (m *MockQuestService) Create(ctx context.Context, userId string, quest CreateQuestRequest) (Quest, error) {
	args := m.Called(ctx, userId, quest)
	return args.Get(0).(Quest), args.Error(1)
}

func (m *MockQuestService) GetById(ctx context.Context, userId string, questId string) (Quest, error) {
	args := m.Called(ctx, userId, questId)
	return args.Get(0).(Quest), args.Error(1)
}

func (m *MockQuestService) Delete(ctx context.Context, userId string, questId string) error {
	args := m.Called(ctx, userId, questId)
	return args.Error(0)
}

func (m *MockQuestService) ListByUserId(ctx context.Context, userId string, cursor *QuestCursor, limit int) (pagination.Page[Quest], error) {
	args := m.Called(ctx, userId, cursor, limit)
	return args.Get(0).(pagination.Page[Quest]), args.Error(1)
}

func (m *MockQuestService) CreateUserEntry(ctx context.Context, userId string, questId string, entryInput EntryUserInput) (Entry, error) {
	args := m.Called(ctx, userId, questId, entryInput)
	return args.Get(0).(Entry), args.Error(1)
}

func (m *MockQuestService) ListEntries(ctx context.Context, userId string, questId string, cursor *EntryCursor, limit int) (pagination.Page[Entry], error) {
	args := m.Called(ctx, userId, questId, cursor, limit)
	return args.Get(0).(pagination.Page[Entry]), args.Error(1)
}

func (m *MockQuestService) DeleteEntry(ctx context.Context, userId string, questId string, entryId string) error {
	args := m.Called(ctx, userId, questId, entryId)
	return args.Error(0)
}
