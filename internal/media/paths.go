package media

import (
	"fmt"

	"github.com/google/uuid"
)

func UserImagePath(userId string) string {
	return fmt.Sprintf("%s%s", UserPath, userId)
}

func QuestImagePath(questId string) string {
	return fmt.Sprintf("%s%s", QuestPath, questId)
}

// TODO when adding delete entries, check if this path should use the actual entryId, or if a random one is fine
func EntryImagePath(questId string) string {
	return fmt.Sprintf("%s%s/%s%s", QuestPath, questId, EntryPath, uuid.New().String())
}
