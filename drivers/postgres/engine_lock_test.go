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
	if err != nil {
		_ = driver.Close()
	}
	require.NoError(t, err)

	db, err := sql.Open("postgres", connURL)
	require.NoError(t, err)
	defer db.Close()

	lockHeld := func() bool {
		var held bool
		err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM db_lock WHERE id = 'engine-lock-test')").Scan(&held)
		require.NoError(t, err)
		return held
	}

	require.True(t, lockHeld(), "morph.New should hold the lock")

	require.NoError(t, engine.Close())
	require.False(t, lockHeld(), "Close should release the lock")
}
