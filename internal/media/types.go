package media

// TODO this field in not being validated
type PresignedUploadRequest struct {
	ContentType string `json:"contentType" validate:"required"`
}

// TODO Maybe rename ImageKey to just Key so it's more generic
type PresignedUploadResponse struct {
	URL      string            `json:"url"`
	ImageKey string            `json:"imageKey"`
	Headers  map[string]string `json:"headers"`
}

var AllowedMimeTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

const GetImageUrlExpiration = 3600 // 1 hour

const TmpPath = "tmp/"
const UserPath = "users/"
const QuestPath = "quests/"
const EntryPath = "entries/"
const MetadataUserId = "user-id"
const MaxImageSize int64 = 5 * 1024 * 1024 // 5MB
