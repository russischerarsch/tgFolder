package tests

import (
	"testing"
	"tgFolder/intern/repository"
	"tgFolder/intern/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateUser_success(t *testing.T) {
	repo := repository.NewRepository(TestDB)
	serv := service.NewService(repo)

	err := serv.CreateUser(t.Context(), 101341, "Alice")
	require.NoError(t, err)
	query := `
	SELECT name FROM users
	WHERE telegram_id = $1
	`
	name := ""
	err = TestDB.QueryRow(t.Context(), query, 101341).Scan(&name)
	require.NoError(t, err)
	assert.Equal(t, "Alice", name)

}

func cleanDB(t *testing.T) {
	t.Helper()
	query := `
	TRANCATE users
	`
	_, err := TestDB.Exec(t.Context(), query)
	require.NoError(t, err)
}
