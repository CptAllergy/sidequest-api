package quests

import (
	"encoding/json"
	"time"
)

type CreateQuestRequest struct {
	Title       string     `json:"title" mod:"trim" validate:"required,min=1,max=100"`
	Description *string    `json:"description" mod:"trim" validate:"omitempty,max=2000"`
	Type        QuestType  `json:"type" validate:"required,quest_type"`
	Status      StatusType `json:"status" validate:"required,quest_status"`
	ImageKey    *string    `json:"imageKey" validate:"omitempty,max=255"`
}

// TODO add a rating to the quests, maybe the quest should be archived to give it a rating
type QuestResponse struct {
	Id          string     `json:"id"`
	UserId      string     `json:"userId"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Type        QuestType  `json:"type" `
	Status      StatusType `json:"status" `
	ImageUrl    *string    `json:"imageUrl"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type QuestCursor struct {
	UpdatedAt time.Time
	Id        string
}

type StatusType string

const (
	Planned   StatusType = "PLANNED"
	Started   StatusType = "STARTED"
	Completed StatusType = "COMPLETED"
	Canceled  StatusType = "CANCELED"
)

func (s StatusType) IsValid() bool {
	switch s {
	case Planned, Started, Completed, Canceled:
		return true
	}
	return false
}

type QuestType string

const (
	Book    QuestType = "BOOK"
	Game    QuestType = "GAME"
	Movie   QuestType = "MOVIE"
	Show    QuestType = "SHOW"
	Project QuestType = "PROJECT"
	Recipe  QuestType = "RECIPE"
	Trip    QuestType = "TRIP"
)

func (q QuestType) IsValid() bool {
	switch q {
	case Book, Game, Movie, Show, Project, Recipe, Trip:
		return true
	}
	return false
}

type CreateEntryRequest struct {
	Type    EntryType       `json:"type" validate:"required"`
	Content json.RawMessage `json:"content" validate:"required"`
}

type EntryResponse struct {
	Id        string               `json:"id"`
	QuestId   string               `json:"questId"`
	UserId    string               `json:"userId"`
	Type      EntryType            `json:"type" `
	Content   EntryContentResponse `json:"content"`
	CreatedAt time.Time            `json:"createdAt"`
	UpdatedAt time.Time            `json:"updatedAt"`
}

type EntryCursor struct {
	CreatedAt time.Time
	Id        string
}

type EntryType string

const (
	Text         EntryType = "TEXT"
	Image        EntryType = "IMAGE"
	Link         EntryType = "LINK"
	StatusChange EntryType = "STATUS_CHANGE"
)
