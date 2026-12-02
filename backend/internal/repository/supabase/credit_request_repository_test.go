package supabase

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"magazyn/backend/internal/appcontext"
	"magazyn/backend/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/supabase-community/supabase-go"
)

func TestCreditRequestRepository_GetLeaderboard(t *testing.T) {
	const testKey = "anon-key"

	tests := []struct {
		name          string
		useUserAuth   bool
		statusCode    int
		responseBody  string
		expectedItems []types.UserCreditLeaderboardItem
		expectError   bool
		expectedMsg   string
	}{
		{
			name:         "returns parsed leaderboard items when RPC succeeds",
			useUserAuth:  true,
			statusCode:   http.StatusOK,
			responseBody: `[{"user_id":"u-1","username":"alice","total_credits":42}]`,
			expectedItems: []types.UserCreditLeaderboardItem{
				{UserID: "u-1", Username: "alice", TotalCredits: 42},
			},
		},
		{
			name:          "returns empty slice when RPC returns empty string",
			useUserAuth:   true,
			statusCode:    http.StatusOK,
			responseBody:  "",
			expectedItems: []types.UserCreditLeaderboardItem{},
		},
		{
			name:          "returns empty slice when RPC returns literal null",
			useUserAuth:   true,
			statusCode:    http.StatusOK,
			responseBody:  "null",
			expectedItems: []types.UserCreditLeaderboardItem{},
		},
		{
			name:         "returns InternalError when RPC returns error message object",
			useUserAuth:  true,
			statusCode:   http.StatusBadRequest,
			responseBody: `{"code":"42501","message":"permission denied"}`,
			expectError:  true,
			expectedMsg:  "RPC Error: permission denied",
		},
		{
			name:         "returns InternalError when RPC returns invalid JSON",
			useUserAuth:  false,
			statusCode:   http.StatusOK,
			responseBody: `not-json`,
			expectError:  true,
			expectedMsg:  "Failed to parse leaderboard response",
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
				_, writeErr := w.Write([]byte(tc.responseBody))
				assert.NoError(t, writeErr)
			}))
			defer server.Close()

			client, err := supabase.NewClient(server.URL, testKey, nil)
			require.NoError(t, err)
			repo := NewCreditRequestRepository(client, server.URL, testKey)

			ctx := context.Background()
			expectedAuth := "Bearer " + testKey
			if tc.useUserAuth {
				ctxValue := "caller-session-" + tc.name
				ctx = context.WithValue(ctx, appcontext.AccessTokenContextKey, ctxValue)
				expectedAuth = "Bearer " + ctxValue
			}

			items, err := repo.GetLeaderboard(ctx)

			assert.Equal(t, expectedAuth, capturedAuth)
			assert.Equal(t, "/rest/v1/rpc/get_credit_leaderboard", capturedPath)
			if tc.expectError {
				require.Error(t, err)
				var internalErr *types.InternalError
				require.ErrorAs(t, err, &internalErr)
				assert.Contains(t, err.Error(), tc.expectedMsg)
				assert.Nil(t, items)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.expectedItems, items)
			}
		})
	}
}
