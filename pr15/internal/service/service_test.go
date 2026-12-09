package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepo struct {
	users map[string]User
}

func (r stubRepo) ByEmail(email string) (User, error) {
	u, ok := r.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func TestService_FindIDByEmail(t *testing.T) {
	repo := stubRepo{
		users: map[string]User{
			"alice@example.com": {ID: 1, Email: "alice@example.com"},
			"bob@example.com":   {ID: 2, Email: "bob@example.com"},
		},
	}
	svc := New(repo)

	t.Run("найден", func(t *testing.T) {
		id, err := svc.FindIDByEmail("alice@example.com")
		require.NoError(t, err)
		assert.Equal(t, int64(1), id)
	})

	t.Run("найден другой пользователь", func(t *testing.T) {
		id, err := svc.FindIDByEmail("bob@example.com")
		require.NoError(t, err)
		assert.Equal(t, int64(2), id)
	})

	t.Run("не найден", func(t *testing.T) {
		id, err := svc.FindIDByEmail("ghost@example.com")
		assert.ErrorIs(t, err, ErrNotFound)
		assert.Equal(t, int64(0), id)
	})

	t.Run("пустой email", func(t *testing.T) {
		id, err := svc.FindIDByEmail("")
		assert.Error(t, err)
		assert.Equal(t, int64(0), id)
	})
}
