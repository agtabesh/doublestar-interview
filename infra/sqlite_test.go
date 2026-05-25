package infra

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSQLiteDB(t *testing.T) {
	db, cleanup, err := NewSQLiteDB()
	require.NoError(t, err)
	defer cleanup()

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM accounts").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	err = db.QueryRow("SELECT COUNT(*) FROM transactions").Scan(&count)
	require.NoError(t, err)

	err = db.QueryRow("SELECT COUNT(*) FROM transaction_entries").Scan(&count)
	require.NoError(t, err)
}

func TestNewSQLiteDB_InsertAndRead(t *testing.T) {
	db, cleanup, err := NewSQLiteDB()
	require.NoError(t, err)
	defer cleanup()

	_, err = db.Exec("INSERT INTO accounts (id, balance, currency, status, version) VALUES ('A', 1000, 'USD', 'ACTIVE', 1)")
	require.NoError(t, err)

	var balance int64
	err = db.QueryRow("SELECT balance FROM accounts WHERE id='A'").Scan(&balance)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), balance)
}
