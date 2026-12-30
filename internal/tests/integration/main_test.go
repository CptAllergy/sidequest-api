package integration

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"testing"

	"github.com/cptallergy/sidequest-api/internal/lib/config"
	"github.com/cptallergy/sidequest-api/internal/lib/logger"
	"github.com/cptallergy/sidequest-api/internal/lib/storage"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/garage"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var (
	pgCtr      *postgres.PostgresContainer
	dbURL      string
	objStorage storage.Storage
)

func TestMain(m *testing.M) {
	logger.Load()
	code, err := run(m)
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	os.Exit(code)
}

func run(m *testing.M) (int, error) {
	ctx := context.Background()

	var err error
	pgCtr, err = postgres.Run(ctx, "postgres:18",
		postgres.WithDatabase("tests"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		postgres.BasicWaitStrategies(),
		postgres.WithSQLDriver("pgx"),
	)
	defer terminate(pgCtr)
	if err != nil {
		return 1, err
	}

	dbURL, err = pgCtr.ConnectionString(ctx)
	if err != nil {
		return 1, err
	}

	if err = migrate(dbURL); err != nil {
		return 1, err
	}

	// Create snapshot to restore to
	if err := pgCtr.Snapshot(ctx); err != nil {
		return 1, err
	}

	garageCtr, err := garage.Run(ctx, "dxflrs/garage:v2.4.1")
	defer terminate(garageCtr)
	if err != nil {
		return 1, err
	}

	endpoint, err := garageCtr.ConnectionString(ctx)
	if err != nil {
		return 1, err
	}

	objStorage, err = storage.NewStorage(ctx, config.Storage{
		S3Api:         endpoint,
		S3ExternalApi: endpoint,
		S3AccessKey:   garageCtr.AccessKey(),
		S3SecretKey:   garageCtr.SecretKey(),
		S3Bucket:      garageCtr.Bucket(),
	})
	if err != nil {
		return 1, err
	}

	return m.Run(), nil
}

func migrate(url string) (err error) {
	conn, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()

	return goose.Up(conn, "../../db/migrations")
}

func terminate(c testcontainers.Container) {
	if err := testcontainers.TerminateContainer(c); err != nil {
		log.Printf("terminate container: %v\n", err)
	}
}
