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

func TestEquipmentRepository_GetInternalIDCheck(t *testing.T) {
	const testKey = "anon-key"

	tests := []struct {
		name           string
		useUserAuth    bool
		statusCode     int
		responseBody   string
		expectedExists bool
		expectError    bool
	}{
		{
			name:           "returns true when authenticated query finds matching row",
			useUserAuth:    true,
			statusCode:     http.StatusOK,
			responseBody:   `[{"id":"eq-1"}]`,
			expectedExists: true,
			expectError:    false,
		},
		{
			name:           "returns false when authenticated query finds no rows",
			useUserAuth:    true,
			statusCode:     http.StatusOK,
			responseBody:   `[]`,
			expectedExists: false,
			expectError:    false,
		},
		{
			name:           "falls back to default client when context has no token",
			useUserAuth:    false,
			statusCode:     http.StatusOK,
			responseBody:   `[]`,
			expectedExists: false,
			expectError:    false,
		},
		{
			name:           "returns error when PostgREST fails",
			useUserAuth:    true,
			statusCode:     http.StatusInternalServerError,
			responseBody:   `{"code":"XX000","message":"database error"}`,
			expectedExists: false,
			expectError:    true,
		},
		{
			name:           "returns error on invalid JSON response",
			useUserAuth:    true,
			statusCode:     http.StatusOK,
			responseBody:   `not-json`,
			expectedExists: false,
			expectError:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var capturedAuth string
			var capturedPath string
			var capturedQuery string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				capturedAuth = r.Header.Get("Authorization")
				capturedPath = r.URL.Path
				capturedQuery = r.URL.RawQuery

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.statusCode)
				_, writeErr := w.Write([]byte(tc.responseBody))
				assert.NoError(t, writeErr)
			}))
			defer server.Close()

			client, err := supabase.NewClient(server.URL, testKey, nil)
			require.NoError(t, err)
			repo := NewEquipmentRepository(client, server.URL, testKey)

			ctx := context.Background()
			expectedAuth := "Bearer " + testKey
			if tc.useUserAuth {
				ctxValue := "caller-session-" + tc.name
				ctx = context.WithValue(ctx, appcontext.AccessTokenContextKey, ctxValue)
				expectedAuth = "Bearer " + ctxValue
			}

			exists, err := repo.GetInternalIDCheck(ctx, "type-1", "K-01")

			assert.Equal(t, expectedAuth, capturedAuth)
			assert.Equal(t, "/rest/v1/equipment", capturedPath)
			assert.Contains(t, capturedQuery, "limit=1")
			assert.Equal(t, tc.expectedExists, exists)
			if tc.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
