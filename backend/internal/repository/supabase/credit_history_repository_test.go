package supabase

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"magazyn/backend/internal/appcontext"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/supabase-community/supabase-go"
)

func TestCreditHistoryRepository_GetCreditHistory(t *testing.T) {
	const testKey = "anon-key"

	t.Run("propagates auth header, user filter, and decodes author username", func(t *testing.T) {
		var capturedAuth string
		var capturedPath string
		var capturedQuery string

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedAuth = r.Header.Get("Authorization")
			capturedPath = r.URL.Path
			capturedQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Range", "0-0/1")
			w.WriteHeader(http.StatusOK)
			_, err := w.Write([]byte(`[{"id":"ch-1","user_id":"u-1","amount":10,"reason":"work_credit","user":{"username":"alice"},"author":{"username":"admin"}}]`))
			assert.NoError(t, err)
		}))
		defer server.Close()

		client, err := supabase.NewClient(server.URL, testKey, nil)
		require.NoError(t, err)
		repo := NewCreditHistoryRepository(client, server.URL, testKey)

		ctxValue := "caller-session-credit-history"
		ctx := context.WithValue(context.Background(), appcontext.AccessTokenContextKey, ctxValue)
		uid := "u-1"
		items, count, err := repo.GetCreditHistory(ctx, &uid, 1, 10)

		require.NoError(t, err)
		assert.Equal(t, "Bearer "+ctxValue, capturedAuth)
		assert.Equal(t, "/rest/v1/credit_history", capturedPath)
		assert.Contains(t, capturedQuery, "user_id=eq.u-1")
		assert.Equal(t, int64(1), count)
		require.Len(t, items, 1)
		assert.Equal(t, "alice", items[0].Username)
		require.NotNil(t, items[0].AuthorUsername)
		assert.Equal(t, "admin", *items[0].AuthorUsername)
	})

	t.Run("propagates PostgREST HTTP error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, err := w.Write([]byte(`{"code":"42501","message":"forbidden"}`))
			assert.NoError(t, err)
		}))
		defer server.Close()

		client, err := supabase.NewClient(server.URL, testKey, nil)
		require.NoError(t, err)
		repo := NewCreditHistoryRepository(client, server.URL, testKey)

		items, count, err := repo.GetCreditHistory(context.Background(), nil, 1, 10)
		assert.Error(t, err)
		assert.Nil(t, items)
		assert.Zero(t, count)
	})
}
