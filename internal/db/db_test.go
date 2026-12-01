package db

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

// testDatabaseURL points at the PostgreSQL that make test-postgres starts (RAGBAG_TEST_POSTGRES), else a fresh
// SQLite file, so a test that opens a database exercises whichever dialect the run targets.
func testDatabaseURL(t *testing.T) string {
	if url := os.Getenv("RAGBAG_TEST_POSTGRES"); url != "" {
		return url
	}
	return "sqlite:" + t.TempDir() + "/ragbag.db"
}

func TestOpenMigratesAndIsIdempotent(t *testing.T) {
	url := "sqlite:" + t.TempDir() + "/nested/dir/ragbag.db"
	for range 2 {
		database, dialect, err := Open(context.Background(), url)
		require.NoError(t, err)
		require.Equal(t, SQLite, dialect)
		var tables int
		require.NoError(t, database.Get(&tables, "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'users'"))
		require.Equal(t, 1, tables)
		database.Close()
	}
}

// The connection pool must be bounded for every dialect: an unbounded pool lets a burst of requests exhaust
// the database server's connections (PostgreSQL refuses everyone with "too many clients already" past
// max_connections). Runs against SQLite normally and against PostgreSQL under make test-postgres.
func TestConnectionPoolIsBounded(t *testing.T) {
	database, _, err := Open(context.Background(), testDatabaseURL(t))
	require.NoError(t, err)
	defer database.Close()
	limit := database.Stats().MaxOpenConnections
	require.Positive(t, limit, "the pool must have a connection limit, not the unlimited default")
	require.LessOrEqual(t, limit, 50, "the limit should stay well below PostgreSQL's default max_connections (100)")
}

func TestDatabasesOfTheJavaVersionAreRefused(t *testing.T) {
	path := t.TempDir() + "/old.db"
	old, err := sqlx.Open("sqlite", "file:"+path)
	require.NoError(t, err)
	_, err = old.Exec("CREATE TABLE databasechangelog (id TEXT)")
	require.NoError(t, err)
	old.Close()

	_, _, err = Open(context.Background(), "sqlite:"+path)
	require.True(t, errors.Is(err, ErrJavaDatabase), "got %v", err)
}

func TestUnknownDatabaseURLs(t *testing.T) {
	_, _, err := Open(context.Background(), "jdbc:h2:mem:test")
	require.Error(t, err)
}
