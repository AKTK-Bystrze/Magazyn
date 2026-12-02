//go:build integration

package user_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"magazyn/backend/internal/config"
	"magazyn/backend/internal/repository/supabase"
	"magazyn/backend/internal/service/credit"
	"magazyn/backend/internal/service/user"
	"magazyn/backend/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	supa "github.com/supabase-community/supabase-go"
)

type userTestFixture struct {
	t       *testing.T
	svc     *user.UserService
	credSvc credit.CreditHistoryService
	client  *supa.Client
	user1ID string
	user2ID string
	adminID string
	cleanup []func()
}

func setupUserTestFixture(t *testing.T) *userTestFixture {
	t.Setenv("ENV_FILE_PATH", "../../../../.env")
	_, err := config.LoadConfig()
	require.NoError(t, err)
	supabaseURL := os.Getenv("PUBLIC_SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	if supabaseURL == "" || supabaseKey == "" {
		t.Skip("Skipping integration test: Supabase credentials not set")
	}
	client, err := supa.NewClient(supabaseURL, supabaseKey, nil)
	require.NoError(t, err)
	userRepo := supabase.NewUserRepository(client, supabaseURL, supabaseKey, supabaseKey)
	authRepo := supabase.NewAuthRepository(client, supabaseURL, supabaseKey, supabaseKey, "")
	creditRepo := supabase.NewCreditHistoryRepository(client, supabaseURL, supabaseKey)
	f := &userTestFixture{
		t:       t,
		svc:     user.NewUserService(userRepo, authRepo),
		credSvc: credit.NewCreditHistoryService(creditRepo, userRepo),
		client:  client,
		cleanup: []func(){},
	}
	type profile struct {
		ID   string `json:"id"`
		Role string `json:"role"`
	}
	var profiles []profile
	data, _, err := client.From("profiles").Select("id,role", "exact", false).Limit(5, "").Execute()
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &profiles))
	require.GreaterOrEqual(t, len(profiles), 2, "Need at least 2 users")
	for _, p := range profiles {
		if (p.Role == "admin" || p.Role == "superadmin") && f.adminID == "" {
			f.adminID = p.ID
		} else if f.user1ID == "" {
			f.user1ID = p.ID
		} else if f.user2ID == "" {
			f.user2ID = p.ID
		}
	}
	if f.adminID == "" {
		f.adminID = profiles[0].ID
	}
	f.setUserBalance(f.user1ID, 1000)
	f.setUserBalance(f.user2ID, 1000)
	return f
}
func (f *userTestFixture) setUserBalance(userID string, balance int32) {
	_, _, err := f.client.From("profiles").Update(map[string]interface{}{"credit_balance": balance}, "", "").Eq("id", userID).Execute()
	require.NoError(f.t, err)
}
func (f *userTestFixture) resetUserBalance(userID string, balance int32) {
	if _, _, err := f.client.From("profiles").Update(map[string]interface{}{"credit_balance": balance}, "", "").Eq("id", userID).Execute(); err != nil {
		f.t.Logf("cleanup failed to reset user %s balance: %v", userID, err)
	}
}
func (f *userTestFixture) teardown() {
	for i := len(f.cleanup) - 1; i >= 0; i-- {
		f.cleanup[i]()
	}
}
func (f *userTestFixture) getUserBalance(userID string) int32 {
	type profile struct {
		CreditBalance int32 `json:"credit_balance"`
	}
	var profiles []profile
	data, _, err := f.client.From("profiles").Select("credit_balance", "exact", false).Eq("id", userID).Execute()
	require.NoError(f.t, err)
	require.NoError(f.t, json.Unmarshal(data, &profiles))
	require.NotEmpty(f.t, profiles)
	return profiles[0].CreditBalance
}

// TestTS4_BulkAdjustCredits_Integration verifies TS-4 steps 3-5:
// BulkAdjustCredits atomically adjusts credit balance for multiple users
// and creates credit_history entries with the given reason.
func TestTS4_BulkAdjustCredits_Integration(t *testing.T) {
	fixture := setupUserTestFixture(t)
	defer fixture.teardown()
	ctx := context.Background()
	balance1Before := fixture.getUserBalance(fixture.user1ID)
	balance2Before := fixture.getUserBalance(fixture.user2ID)
	testDesc := fmt.Sprintf("TS-4 integration: deduction test %d", time.Now().UnixNano())
	err := fixture.svc.BulkAdjustCredits(ctx, fixture.adminID, types.BulkAdjustCreditsRequest{
		UserIDs:     []string{fixture.user1ID, fixture.user2ID},
		Amount:      -50,
		Reason:      "admin_adjustment",
		Description: testDesc,
	})
	require.NoError(t, err)
	assert.Equal(t, balance1Before-50, fixture.getUserBalance(fixture.user1ID), "User1 balance -50")
	assert.Equal(t, balance2Before-50, fixture.getUserBalance(fixture.user2ID), "User2 balance -50")
	var entries []types.PublicCreditHistorySelect
	data, _, err := fixture.client.From("credit_history").
		Select("user_id,amount,reason,description", "exact", false).
		Eq("reason", "admin_adjustment").
		Eq("description", testDesc).
		In("user_id", []string{fixture.user1ID, fixture.user2ID}).
		Execute()
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &entries))
	assert.Len(t, entries, 2, "Should have exactly 2 history entries for the bulk adjustment")
	for _, entry := range entries {
		assert.Equal(t, int32(-50), entry.Amount)
	}
	t.Logf("✓ TS-4: BulkAdjustCredits deducted 50 from 2 users, history created")
	fixture.cleanup = append(fixture.cleanup, func() {
		fixture.resetUserBalance(fixture.user1ID, balance1Before)
		fixture.resetUserBalance(fixture.user2ID, balance2Before)
	})
}
func TestUpdateUser_CreditBalanceChangeRequiresAuditedAdjustment_Integration(t *testing.T) {
	fixture := setupUserTestFixture(t)
	defer fixture.teardown()
	ctx := context.Background()
	balanceBefore := fixture.getUserBalance(fixture.user1ID)
	exactBalance := int32(777)
	_, err := fixture.svc.UpdateUser(ctx, fixture.user1ID, types.UpdateUserRequest{
		CreditBalance: &exactBalance,
	})
	require.Error(t, err)
	assert.IsType(t, &types.ValidationError{}, err)
	assert.Equal(t, balanceBefore, fixture.getUserBalance(fixture.user1ID), "Balance must not be changed by profile update")
}
func TestTS4_UserViewsAuditHistory(t *testing.T) {
	fixture := setupUserTestFixture(t)
	defer fixture.teardown()
	ctx := context.Background()
	testDesc := fmt.Sprintf("TS-4: reward for warehouse cleanup %d", time.Now().UnixNano())
	err := fixture.svc.BulkAdjustCredits(ctx, fixture.adminID, types.BulkAdjustCreditsRequest{
		UserIDs:     []string{fixture.user1ID},
		Amount:      200,
		Reason:      "work_credit",
		Description: testDesc,
	})
	require.NoError(t, err)
	targetID := fixture.user1ID
	resp, err := fixture.credSvc.GetCreditHistory(ctx, types.GetCreditHistoryQuery{
		UserID:  &targetID,
		Page:    1,
		PerPage: 10,
	}, fixture.user1ID, "user")
	require.NoError(t, err)
	found := false
	for _, entry := range resp.CreditHistory {
		if entry.Reason == "work_credit" && entry.Amount == 200 && entry.Description != nil && *entry.Description == testDesc {
			found = true
			break
		}
	}
	assert.True(t, found, "User should see the admin-applied 200-credit work_credit entry in their history")
	t.Logf("✓ TS-4: User sees admin credit adjustment in credit history")
	fixture.cleanup = append(fixture.cleanup, func() {
		fixture.resetUserBalance(fixture.user1ID, 1000)
	})
}
