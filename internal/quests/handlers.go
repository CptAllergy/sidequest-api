package quests

import (
	"context"
	"net/http"
	"strconv"

	"github.com/cptallergy/sidequest-api/internal/lib/auth"
	"github.com/cptallergy/sidequest-api/internal/lib/httpx"
	"github.com/cptallergy/sidequest-api/internal/lib/pagination"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/mold/v4"
	"github.com/go-playground/validator/v10"
)

type Service interface {
	Create(ctx context.Context, userId string, quest CreateQuestRequest) (Quest, error)
	GetById(ctx context.Context, userId string, questId string) (Quest, error)
	ListByUserId(ctx context.Context, userId string, cursor *QuestCursor, limit int) (pagination.Page[Quest], error)
	Delete(ctx context.Context, userId string, questId string) error
	CreateUserEntry(ctx context.Context, userId string, questId string, entryInput EntryUserInput) (Entry, error)
	ListEntries(ctx context.Context, userId string, questId string, cursor *EntryCursor, limit int) (pagination.Page[Entry], error)
	DeleteEntry(ctx context.Context, userId string, questId string, entryId string) error
}

type Handler struct {
	srv       Service
	validate  *validator.Validate
	transform *mold.Transformer
}

func NewHandler(srv Service, validate *validator.Validate, transform *mold.Transformer) *Handler {
	return &Handler{
		srv,
		validate,
		transform,
	}
}

func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	query := r.URL.Query()
	limit := 0
	var err error
	if str := query.Get("limit"); str != "" {
		limit, err = strconv.Atoi(str)
		if err != nil || limit < 1 {
			httpx.Error(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
	}

	cursor, err := pagination.Decode[QuestCursor](query.Get("cursor"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid cursor")
		return
	}

	page, err := h.srv.ListByUserId(r.Context(), userId, cursor, limit)
	if err != nil {
		writeError(w, r, err)
		return
	}

	items := toQuestResponses(page.Items)
	var next *string
	if page.HasMore && len(page.Items) > 0 {
		last := page.Items[len(page.Items)-1]
		c, err := pagination.Encode(toCursorFromQuest(last))
		if err != nil {
			httpx.InternalError(w, r, err)
			return
		}
		next = &c
	}

	httpx.Write(w, http.StatusOK,
		pagination.PageResponse[QuestResponse]{
			Items:      items,
			NextCursor: next,
		})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var createQuestRequest CreateQuestRequest
	if ok = httpx.Read(w, r, &createQuestRequest); !ok {
		return
	}

	err := h.transform.Struct(r.Context(), &createQuestRequest)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err = h.validate.Struct(createQuestRequest)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	createdQuest, err := h.srv.Create(r.Context(), userId, createQuestRequest)
	if err != nil {
		writeError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusOK, toQuestResponse(createdQuest))
}

func (h *Handler) GetById(w http.ResponseWriter, r *http.Request) {
	questId := chi.URLParam(r, "id")
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	quest, err := h.srv.GetById(r.Context(), userId, questId)
	if err != nil {
		writeError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusOK, toQuestResponse(quest))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	questId := chi.URLParam(r, "id")
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	err := h.srv.Delete(r.Context(), userId, questId)
	if err != nil {
		writeError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusNoContent, nil)
}

func (h *Handler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	questId := chi.URLParam(r, "questId")
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var createEntryRequest CreateEntryRequest
	if ok = httpx.Read(w, r, &createEntryRequest); !ok {
		return
	}

	entryInput, err := createEntryRequest.decodeEntryInput(r.Context(), h.validate, h.transform)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	createdEntry, err := h.srv.CreateUserEntry(r.Context(), userId, questId, entryInput)
	if err != nil {
		writeError(w, r, err)
		return
	}
	response, err := toEntryResponse(createdEntry)
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusOK, response)
}

func (h *Handler) ListQuestEntries(w http.ResponseWriter, r *http.Request) {
	questId := chi.URLParam(r, "questId")
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	query := r.URL.Query()
	limit := 0
	var err error
	if str := query.Get("limit"); str != "" {
		limit, err = strconv.Atoi(str)
		if err != nil || limit < 1 {
			httpx.Error(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
	}

	cursor, err := pagination.Decode[EntryCursor](query.Get("cursor"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid cursor")
		return
	}

	page, err := h.srv.ListEntries(r.Context(), userId, questId, cursor, limit)
	if err != nil {
		writeError(w, r, err)
		return
	}

	items, err := toEntryResponses(page.Items)
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	var next *string
	if page.HasMore && len(page.Items) > 0 {
		last := page.Items[len(page.Items)-1]
		c, err := pagination.Encode(toCursorFromEntry(last))
		if err != nil {
			httpx.InternalError(w, r, err)
			return
		}
		next = &c
	}

	httpx.Write(w, http.StatusOK,
		pagination.PageResponse[EntryResponse]{
			Items:      items,
			NextCursor: next,
		})
}

func (h *Handler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	questId := chi.URLParam(r, "questId")
	entryId := chi.URLParam(r, "entryId")
	userId, ok := auth.UserId(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	err := h.srv.DeleteEntry(r.Context(), userId, questId, entryId)
	if err != nil {
		writeError(w, r, err)
		return
	}

	httpx.Write(w, http.StatusNoContent, nil)
}

// TODO implement update quest (patch replace given fields)
// TODO implement update entry (put replace the whole object)
//
//func (q QuestHandler) UpdateQuest(w http.ResponseWriter, r *http.Request) {
//	id := chi.URLParam(r, "id")
//	var quest Quest
//	err := httpx.go.NewDecoder(r.Body).Decode(&quest)
//	if err != nil {
//		http.Error(w, err.Error(), http.StatusBadRequest)
//		return
//	}
//	updatedQuest := updateQuest(id, quest)
//	if updatedQuest == nil {
//		http.Error(w, "Quest not found", http.StatusNotFound)
//		return
//	}
//	err = httpx.go.NewEncoder(w).Encode(updatedQuest)
//	if err != nil {
//		http.Error(w, "Internal error", http.StatusInternalServerError)
//		return
//	}
//}
