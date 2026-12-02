//go:build integration

package auth

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"magazyn/backend/internal/appcontext"
	"magazyn/backend/internal/repository/supabase"
	"magazyn/backend/internal/testutils"
	"magazyn/backend/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	if _, err := testutils.SetupIntegrationTest(); err != nil {
		fmt.Printf("Skipping integration tests: %v\n", err)
		return
	}
	m.Run()
}
func TestAuthMiddleware_Integration(t *testing.T) {
	email := fmt.Sprintf("test_mid_%d@example.com", time.Now().Unix())
	password := "testMid123!"
	user, err := testutils.CreateTestUser(email, password)
	require.NoError(t, err, "User creation must succeed for TestAuthMiddleware_Integration")
	defer func() {
		if delErr := testutils.DeleteTestUser(user.ID.String()); delErr != nil {
			t.Logf("cleanup failed for test user %s: %v", user.ID.String(), delErr)
		}
	}()
	tokenResp, err := testutils.TestClient.Auth.SignInWithEmailPassword(email, password)
	require.NoError(t, err, "Failed to sign in test user")
	validToken := tokenResp.AccessToken
	require.Eventually(t, func() bool {
		data, _, err := testutils.TestClient.From("profiles").Select("*", "exact", false).Eq("id", user.ID.String()).Execute()
		return err == nil && len(data) > 2
	}, 3*time.Second, 100*time.Millisecond)

	url := os.Getenv("PUBLIC_SUPABASE_URL")
	key := os.Getenv("PUBLIC_SUPABASE_ANON_KEY")
	serviceKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	appURL := os.Getenv("PUBLIC_APP_URL")
	repo := supabase.NewAuthRepository(testutils.TestClient, url, key, serviceKey, appURL)
	authMiddleware := NewAuthMiddleware(repo)

	t.Run("valid token populates context", func(t *testing.T) {
		var capturedUser *types.User
		var capturedProfile *types.PublicProfilesSelect
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedUser, _ = r.Context().Value(appcontext.UserContextKey).(*types.User)
			capturedProfile, _ = r.Context().Value(appcontext.UserProfileContextKey).(*types.PublicProfilesSelect)
			w.WriteHeader(http.StatusOK)
		})
		middleware := authMiddleware(next)
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		middleware.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.NotNil(t, capturedUser, "User should be in context")
		if capturedUser != nil {
			assert.Equal(t, user.ID.String(), capturedUser.ID)
		}
		assert.NotNil(t, capturedProfile, "Profile should be in context")
		if capturedProfile != nil {
			assert.Equal(t, user.ID.String(), capturedProfile.ID)
			assert.Equal(t, email, capturedProfile.Email)
		}
	})
	t.Run("invalid token returns 401", func(t *testing.T) {
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Error("Next handler should not be called")
		})
		middleware := authMiddleware(next)
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer invalid-token.signature")
		w := httptest.NewRecorder()
		middleware.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "Invalid or expired token")
	})
}
