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

func TestEquipmentTypeRepository_ListAll(t *testing.T) {
	const testKey = "anon-key"

	tests := []struct {
		name         string
		useUserAuth  bool
		statusCode   int
		responseBody string
		expectLen    int
		expectError  bool
	}{
		{
			name:         "returns types with authenticated caller header",
			useUserAuth:  true,
			statusCode:   http.StatusOK,
			responseBody: `[{"id":"t-1","name":"Kayak","credit_cost_per_day":4}]`,
			expectLen:    1,
		},
		{
			name:         "falls back to default client when context has no token",
			useUserAuth:  false,
			statusCode:   http.StatusOK,
			responseBody: `[]`,
			expectLen:    0,
		},
		{
			name:         "propagates PostgREST HTTP errors",
			useUserAuth:  true,
			statusCode:   http.StatusInternalServerError,
			responseBody: `{"code":"XX000","message":"db failure"}`,
			expectError:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var capturedAuth string
			var capturedPath string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				capturedAuth = r.Header.Get("Authorization")
				capturedPath = r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.statusCode)
				_, err := w.Write([]byte(tc.responseBody))
				assert.NoError(t, err)
			}))
			defer server.Close()

			client, err := supabase.NewClient(server.URL, testKey, nil)
			require.NoError(t, err)
			repo := NewEquipmentTypeRepository(client, server.URL, testKey)

			ctx := context.Background()
			expectedAuth := "Bearer " + testKey
			if tc.useUserAuth {
				ctxValue := "caller-session-" + tc.name
				ctx = context.WithValue(ctx, appcontext.AccessTokenContextKey, ctxValue)
				expectedAuth = "Bearer " + ctxValue
			}

			items, err := repo.ListAll(ctx)

			assert.Equal(t, expectedAuth, capturedAuth)
			assert.Equal(t, "/rest/v1/equipment_types", capturedPath)
			if tc.expectError {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, items, tc.expectLen)
			}
		})
	}
}

func TestEquipmentTypeRepository_GetTypesByIDs(t *testing.T) {
	const testKey = "anon-key"

	t.Run("returns empty map without querying when ids slice is empty", func(t *testing.T) {
		called := false
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client, err := supabase.NewClient(server.URL, testKey, nil)
		require.NoError(t, err)
		repo := NewEquipmentTypeRepository(client, server.URL, testKey)

		res, err := repo.GetTypesByIDs(context.Background(), nil)
		require.NoError(t, err)
		assert.Empty(t, res)
		assert.False(t, called)
	})

	t.Run("deduplicates ids, propagates auth header, and maps results by ID", func(t *testing.T) {
		var capturedAuth string
		var capturedQuery string

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedAuth = r.Header.Get("Authorization")
			capturedQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, err := w.Write([]byte(`[{"id":"b","name":"Paddle","credit_cost_per_day":2},{"id":"a","name":"Kayak","credit_cost_per_day":4}]`))
			assert.NoError(t, err)
		}))
		defer server.Close()

		client, err := supabase.NewClient(server.URL, testKey, nil)
		require.NoError(t, err)
		repo := NewEquipmentTypeRepository(client, server.URL, testKey)

		ctxValue := "caller-session-types"
		ctx := context.WithValue(context.Background(), appcontext.AccessTokenContextKey, ctxValue)
		res, err := repo.GetTypesByIDs(ctx, []string{"b", "a", "b"})

		require.NoError(t, err)
		assert.Equal(t, "Bearer "+ctxValue, capturedAuth)
		assert.Contains(t, capturedQuery, "id=in.%28a%2Cb%29")
		assert.Len(t, res, 2)
		assert.Equal(t, "Kayak", res["a"].Name)
		assert.Equal(t, "Paddle", res["b"].Name)
	})
}
