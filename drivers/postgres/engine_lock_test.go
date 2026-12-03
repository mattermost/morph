//go:build !sources && drivers
// +build !sources,drivers

package postgres_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mattermost/morph"
	"github.com/mattermost/morph/drivers/postgres"
)

// TestEngineAcquiresLock checks that morph.New takes the db lock through the
// postgres driver instead of silently skipping it.
func TestEngineAcquiresLock(t *testing.T) {
	const connURL = "postgres://morph:morph@localhost:6432/morph_test?sslmode=disable"

	driver, err := postgres.Open(connURL)
	require.NoError(t, err)

	engine, err := morph.New(context.Background(), driver, nil, morph.WithLock("engine-lock-test"))
	require.NoError(t, err)
	defer engine.Close()

	db, err := sql.Open("postgres", connURL)
	require.NoError(t, err)
	defer db.Close()

	var held bool
	err = db.QueryRow("SELECT EXISTS (SELECT 1 FROM db_lock WHERE id = 'engine-lock-test')").Scan(&held)
	require.NoError(t, err)
	require.True(t, held, "morph.New should hold the lock")
}
