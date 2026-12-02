package supabase

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"magazyn/backend/internal/appcontext"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/supabase-community/supabase-go"
)

func TestUserRepository_GetByID(t *testing.T) {
	const testKey = "anon-key"

	t.Run("propagates auth header and decodes profile", func(t *testing.T) {
		var capturedAuth string
		var capturedPath string
		var capturedQuery string

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedAuth = r.Header.Get("Authorization")
			capturedPath = r.URL.Path
			capturedQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, err := w.Write([]byte(`{"id":"u-1","email":"alice@example.com","username":"alice","role":"user"}`))
			assert.NoError(t, err)
		}))
		defer server.Close()

		client, err := supabase.NewClient(server.URL, testKey, nil)
		require.NoError(t, err)
		repo := NewUserRepository(client, server.URL, testKey, "service-key")

		ctxValue := "caller-session-user"
		ctx := context.WithValue(context.Background(), appcontext.AccessTokenContextKey, ctxValue)
		profile, err := repo.GetByID(ctx, "u-1")

		require.NoError(t, err)
		assert.Equal(t, "Bearer "+ctxValue, capturedAuth)
		assert.Equal(t, "/rest/v1/profiles", capturedPath)
		assert.Contains(t, capturedQuery, "id=eq.u-1")
		require.NotNil(t, profile)
		assert.Equal(t, "alice", profile.Username)
	})

	t.Run("returns error when PostgREST fails", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, err := w.Write([]byte(`{"code":"PGRST116","message":"0 rows"}`))
			assert.NoError(t, err)
		}))
		defer server.Close()

		client, err := supabase.NewClient(server.URL, testKey, nil)
		require.NoError(t, err)
		repo := NewUserRepository(client, server.URL, testKey, "service-key")

		profile, err := repo.GetByID(context.Background(), "missing")
		assert.Error(t, err)
		assert.Nil(t, profile)
	})
}

func TestUserRepository_List(t *testing.T) {
	const testKey = "anon-key"

	t.Run("sanitizes search filter and applies role and pagination", func(t *testing.T) {
		var capturedQuery string

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Range", "0-0/1")
			w.WriteHeader(http.StatusOK)
			_, err := w.Write([]byte(`[{"id":"u-1","email":"alice@example.com","username":"alice","role":"admin"}]`))
			assert.NoError(t, err)
		}))
		defer server.Close()

		client, err := supabase.NewClient(server.URL, testKey, nil)
		require.NoError(t, err)
		repo := NewUserRepository(client, server.URL, testKey, "service-key")

		users, count, err := repo.List(context.Background(), 1, 20, "admin", "alice,()admin")
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
		require.Len(t, users, 1)
		parsedQuery, parseErr := url.ParseQuery(capturedQuery)
		require.NoError(t, parseErr)
		assert.Equal(t, "eq.admin", parsedQuery.Get("role"))
		assert.Contains(t, parsedQuery.Get("or"), `alice\,\(\)admin`)
	})
}
