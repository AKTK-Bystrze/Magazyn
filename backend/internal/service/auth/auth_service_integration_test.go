//go:build integration

package auth_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"magazyn/backend/internal/repository/supabase"
	"magazyn/backend/internal/service/auth"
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
func TestLogin_Integration(t *testing.T) {
	url := os.Getenv("PUBLIC_SUPABASE_URL")
	key := os.Getenv("PUBLIC_SUPABASE_ANON_KEY")
	serviceKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	appURL := os.Getenv("PUBLIC_APP_URL")
	repo := supabase.NewAuthRepository(testutils.TestClient, url, key, serviceKey, appURL)
	service := auth.NewAuthService(repo)
	email := fmt.Sprintf("test_login_%d@example.com", time.Now().Unix())
	password := "testRequest123!"
	user, err := testutils.CreateTestUser(email, password)
	require.NoError(t, err, "User creation must succeed for TestLogin_Integration")
	defer func() {
		if delErr := testutils.DeleteTestUser(user.ID.String()); delErr != nil {
			t.Logf("cleanup failed for test user %s: %v", user.ID.String(), delErr)
		}
	}()

	t.Run("sends magic link to valid email", func(t *testing.T) {
		resp, err := service.Login(context.Background(), email)
		require.NoError(t, err, "Magic link login should succeed for registered user")
		assert.NotNil(t, resp)
		assert.Equal(t, "Magic link sent to your email", resp.Message)
	})

	t.Run("returns error for non-existent email", func(t *testing.T) {
		resp, err := service.Login(context.Background(), fmt.Sprintf("nonexistent_%d@example.com", time.Now().UnixNano()))
		require.Error(t, err, "Magic link login should fail for non-existent user")
		assert.Nil(t, resp)
	})
}
func TestGetSession_Integration(t *testing.T) {
	url := os.Getenv("PUBLIC_SUPABASE_URL")
	key := os.Getenv("PUBLIC_SUPABASE_ANON_KEY")
	serviceKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	appURL := os.Getenv("PUBLIC_APP_URL")
	repo := supabase.NewAuthRepository(testutils.TestClient, url, key, serviceKey, appURL)
	service := auth.NewAuthService(repo)
	email := fmt.Sprintf("test_session_%d@example.com", time.Now().Unix())
	password := "testRequest123!"
	user, err := testutils.CreateTestUser(email, password)
	require.NoError(t, err, "User creation must succeed for TestGetSession_Integration")
	defer func() {
		if delErr := testutils.DeleteTestUser(user.ID.String()); delErr != nil {
			t.Logf("cleanup failed for test user %s: %v", user.ID.String(), delErr)
		}
	}()
	tokenResp, err := testutils.TestClient.Auth.SignInWithEmailPassword(email, password)
	require.NoError(t, err, "Failed to sign in test user")
	validToken := tokenResp.AccessToken

	t.Run("returns session for existing user", func(t *testing.T) {
		// Profile creation happens via trigger on auth.users insert
		var session *types.SessionResponse
		require.Eventually(t, func() bool {
			var err error
			session, err = service.GetSession(context.Background(), user.ID.String(), validToken)
			return err == nil && session != nil
		}, 3*time.Second, 100*time.Millisecond)
		assert.NotNil(t, session)
		assert.Equal(t, user.ID.String(), session.UserID)
		assert.Equal(t, email, session.Email)
	})
	t.Run("returns error for non-existent user", func(t *testing.T) {
		session, err := service.GetSession(context.Background(), "00000000-0000-0000-0000-000000000000", validToken)
		require.Error(t, err)
		assert.IsType(t, &types.NotFoundError{}, err)
		assert.Nil(t, session)
	})
}
