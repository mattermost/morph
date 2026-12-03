//go:build !sources && drivers
// +build !sources,drivers

package postgres_test

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mattermost/morph"
	"github.com/mattermost/morph/drivers"
	"github.com/mattermost/morph/drivers/postgres"
	"github.com/mattermost/morph/sources/embedded"
)

const engineLockTestConnURL = "postgres://morph:morph@localhost:6432/morph_test?sslmode=disable"

// TestEngineAcquiresLock makes sure morph.New actually takes the migration lock
// through the postgres driver, i.e. that *postgres.Postgres is recognised as a
// drivers.Lockable at runtime and not silently skipped.
func TestEngineAcquiresLock(t *testing.T) {
	const lockKey = "engine-lock-test"

	db, err := sql.Open("postgres", engineLockTestConnURL)
	require.NoError(t, err)
	defer db.Close()
	_, err = db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", drivers.MutexTableName))
	require.NoError(t, err)

	driver, err := postgres.Open(engineLockTestConnURL)
	require.NoError(t, err)

	src, err := embedded.WithInstance(&embedded.AssetSource{
		Names:     []string{},
		AssetFunc: func(string) ([]byte, error) { return nil, nil },
	})
	require.NoError(t, err)

	engine, err := morph.New(context.Background(), driver, src,
		morph.WithLock(lockKey),
		morph.WithLogger(log.New(io.Discard, "", 0)),
	)
	require.NoError(t, err)

	countLocks := func() int {
		var n int
		err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id = $1", drivers.MutexTableName), lockKey).Scan(&n)
		require.NoError(t, err)
		return n
	}

	require.Equal(t, 1, countLocks(), "morph.New should hold the lock while the engine is open")

	require.NoError(t, engine.Close())
	require.Equal(t, 0, countLocks(), "engine.Close should release the lock")
}
