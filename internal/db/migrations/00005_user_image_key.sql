-- +goose Up
ALTER TABLE IF EXISTS "users" RENAME COLUMN "avatar_url" TO "avatar_key";

-- +goose Down
ALTER TABLE IF EXISTS "users" RENAME COLUMN "avatar_key" TO "avatar_url";


