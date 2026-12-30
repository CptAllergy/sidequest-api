package users

import (
	"context"
	"errors"
	"log/slog"
	"time"

	db "github.com/cptallergy/sidequest-api/internal/db/sqlc"
	"github.com/cptallergy/sidequest-api/internal/media"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type store interface {
	db.Transactor
	CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error)
	GetUserById(ctx context.Context, id string) (db.User, error)
	GetUserByUsername(ctx context.Context, username string) (db.User, error)
	DeleteUser(ctx context.Context, id string) (db.User, error)
	UpdateUser(ctx context.Context, arg db.UpdateUserParams) (db.User, error)
}

type srv struct {
	store store
	media media.Service
}

func NewService(store store, media media.Service) Service {
	return &srv{store, media}
}

func (s *srv) Create(ctx context.Context, userId string, user CreateUserRequest) (User, error) {
	dbUserParams := db.CreateUserParams{ID: userId, Username: user.Username, DisplayName: user.Username}
	createdUser, err := s.store.CreateUser(ctx, dbUserParams)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return User{}, ErrUsernameTaken
		}
		return User{}, err
	}
	return toUserFromRow(createdUser, nil), nil
}

func (s *srv) GetByUsername(ctx context.Context, username string) (User, error) {
	row, err := s.store.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}

	var url *string
	if row.AvatarKey != nil {
		url, err = s.media.CreatePresignedGetUrl(ctx, *row.AvatarKey)
		if err != nil {
			slog.Error("Failed to create presigned get URL for user avatar", "userId", row.ID, "imageKey", *row.AvatarKey, "error", err)
		}
	}

	return toUserFromRow(row, url), nil
}

func (s *srv) GetById(ctx context.Context, id string) (User, error) {
	row, err := s.store.GetUserById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}

	var url *string
	if row.AvatarKey != nil {
		url, err = s.media.CreatePresignedGetUrl(ctx, *row.AvatarKey)
		if err != nil {
			slog.Error("Failed to create presigned get URL for user avatar", "userId", row.ID, "imageKey", *row.AvatarKey, "error", err)
		}
	}

	return toUserFromRow(row, url), nil
}

func (s *srv) Delete(ctx context.Context, id string) error {
	// TODO delete something in zitadel??
	row, err := s.store.DeleteUser(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	// TODO all quests and quest images should be deleted as well, maybe in an outbox service?

	if row.AvatarKey != nil {
		// TODO consider using outbox pattern for deletions
		err := s.media.DeleteImage(ctx, *row.AvatarKey)
		if err != nil {
			slog.Error("Failed to to delete avatar after user deletion", "userId", row.ID, "avatarKey", *row.AvatarKey, "error", err)
		}
	}

	return nil
}

func (s *srv) Update(ctx context.Context, userId string, user UpdateUserRequest) (User, error) {
	if user.Username == nil && user.DisplayName == nil && user.AvatarKey == nil && user.Bio == nil {
		return User{}, ErrEmptyUpdate
	}

	// Image key is moved from tmp/ to users/userId/
	var (
		newAvatarKey *string
		err          error
	)
	if user.AvatarKey != nil {
		newAvatarKey, err = s.media.PromoteTemporaryImage(ctx, userId, *user.AvatarKey, media.UserImagePath(userId))
		if err != nil {
			return User{}, err
		}
	}

	dbUserParams := db.UpdateUserParams{
		ID:          userId,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarKey:   newAvatarKey,
		Bio:         user.Bio,
	}

	row, err := s.store.UpdateUser(ctx, dbUserParams)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return User{}, ErrUsernameTaken
		}
		if newAvatarKey != nil {
			// TODO This can fail, check if transactional outbox pattern is needed to delete the image later
			s.media.DeleteOrphanedImage(ctx, *newAvatarKey)
		}
		return User{}, err
	}

	if user.AvatarKey != nil {
		go func(key string) {
			// User saved, delete the original image in tmp/
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			s.media.DeleteTemporaryImage(ctx, key)
		}(*user.AvatarKey)
	}

	var url *string
	if row.AvatarKey != nil {
		url, err = s.media.CreatePresignedGetUrl(ctx, *row.AvatarKey)
		if err != nil {
			slog.Error("Failed to create presigned get URL for user avatar", "userId", row.ID, "imageKey", *row.AvatarKey, "error", err)
		}
	}

	return toUserFromRow(row, url), nil
}
