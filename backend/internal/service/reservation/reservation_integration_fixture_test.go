//go:build integration

package reservation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"magazyn/backend/internal/repository/supabase"
	"magazyn/backend/internal/service/email"
	"magazyn/backend/internal/service/reservation"
	"magazyn/backend/internal/testutils"
	"magazyn/backend/internal/types"

	"github.com/stretchr/testify/require"
	supa "github.com/supabase-community/supabase-go"
)

type dateTestFixture struct {
	t           *testing.T
	svc         reservation.ReservationService
	client      *supa.Client
	testUserID  string
	testUser2ID string
	equipmentID string
	typeID      string
	costPerDay  int32
	cleanup     []func()
}

func setupDateTestFixture(t *testing.T) *dateTestFixture {
	appState, err := testutils.SetupIntegrationTest()
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}
	client := appState.SupabaseClient
	url := appState.Config.SupabaseURL
	key := appState.Config.SupabaseKey

	reservationRepo := supabase.NewReservationRepository(client, url, key)
	equipmentRepo := supabase.NewEquipmentRepository(client, url, key)
	userRepo := supabase.NewUserRepository(client, url, key, key)
	emailService := email.NewNoopEmailService()
	svc := reservation.NewReservationService(reservationRepo, equipmentRepo, userRepo, emailService)

	fixture := &dateTestFixture{
		t:       t,
		svc:     svc,
		client:  client,
		cleanup: []func(){},
	}
	initializeFixture(t, fixture, client)
	return fixture
}
func initializeFixture(t *testing.T, fixture *dateTestFixture, client *supa.Client) {
	type EquipType struct {
		ID               string `json:"id"`
		CreditCostPerDay int32  `json:"credit_cost_per_day"`
	}
	var eqTypes []EquipType
	data, _, err := client.From("equipment_types").Select("id,credit_cost_per_day", "exact", false).Limit(1, "").Execute()
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &eqTypes))
	require.NotEmpty(t, eqTypes)
	fixture.typeID = eqTypes[0].ID
	fixture.costPerDay = eqTypes[0].CreditCostPerDay
	require.Greater(t, fixture.costPerDay, int32(0), "Fixture requires positive credit cost per day to validate charges")
	createUniqueEquipment(t, fixture)
	setupTestUsers(t, fixture)
}
func createUniqueEquipment(t *testing.T, fixture *dateTestFixture) {
	uniqueSuffix := time.Now().Format("20060102150405.000")
	newEq := map[string]interface{}{
		"name":        "Test Equip Date " + uniqueSuffix,
		"type_id":     fixture.typeID,
		"status":      "ok",
		"internal_id": "TEST-DATE-" + uniqueSuffix,
	}
	var createdEq []struct {
		ID string `json:"id"`
	}
	data, _, err := fixture.client.From("equipment").Insert(newEq, false, "", "representation", "").Execute()
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &createdEq))
	require.NotEmpty(t, createdEq)
	fixture.equipmentID = createdEq[0].ID
	t.Logf("Created test equipment: %s (cost: %d/day)", fixture.equipmentID, fixture.costPerDay)
	fixture.cleanup = append(fixture.cleanup, func() {
		fixture.cleanupByID("equipment", fixture.equipmentID)
	})
}
func setupTestUsers(t *testing.T, fixture *dateTestFixture) {
	type profile struct {
		ID string `json:"id"`
	}
	var profiles []profile
	data, _, err := fixture.client.From("profiles").Select("id", "exact", false).Limit(2, "").Execute()
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &profiles))
	if len(profiles) < 2 {
		t.Skip("Skipping test: Need at least 2 users in the database. Run: npx supabase db seed (or create users manually)")
	}
	fixture.testUserID = profiles[0].ID
	fixture.testUser2ID = profiles[1].ID
	initialBalance := int32(100000)
	_, _, err = fixture.client.From("profiles").Update(map[string]interface{}{"credit_balance": initialBalance}, "", "").Eq("id", fixture.testUserID).Execute()
	require.NoError(t, err)
	_, _, err = fixture.client.From("profiles").Update(map[string]interface{}{"credit_balance": initialBalance}, "", "").Eq("id", fixture.testUser2ID).Execute()
	require.NoError(t, err)
	t.Logf("Using test users with initialized balance (%d): %s, %s", initialBalance, fixture.testUserID, fixture.testUser2ID)
}
func (f *dateTestFixture) teardown() {
	for i := len(f.cleanup) - 1; i >= 0; i-- {
		f.cleanup[i]()
	}
}
func (f *dateTestFixture) cleanupByID(table, id string) {
	if _, _, err := f.client.From(table).Delete("", "").Eq("id", id).Execute(); err != nil {
		f.t.Logf("cleanup failed for %s (%s): %v", table, id, err)
	}
}
func (f *dateTestFixture) createTestReservation(
	userID string,
	startDays int,
	endDays int,
) (string, error) {
	ctx := context.Background()
	cmd := types.CreateReservationsCommand{
		Reservations: []types.CreateReservationItem{
			{
				EquipmentID: f.equipmentID,
				StartDate:   dateOffset(startDays),
				EndDate:     dateOffset(endDays),
			},
		},
	}
	resp, err := f.svc.Create(ctx, cmd, userID, "admin")
	if err != nil {
		return "", err
	}
	if len(resp.Reservations) == 0 {
		return "", fmt.Errorf("no reservations created")
	}
	reservationID := resp.Reservations[0].ID
	f.cleanup = append(f.cleanup, func() {
		f.cleanupByID("reservations", reservationID)
	})
	return reservationID, nil
}
func dateOffset(days int) string {
	return time.Now().AddDate(0, 0, days).Format("2006-01-02")
}
func todayStr() string {
	return time.Now().Format("2006-01-02")
}
func (f *dateTestFixture) getUserBalance(userID string) int32 {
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

func (f *dateTestFixture) setUserBalance(userID string, balance int32) {
	_, _, err := f.client.From("profiles").Update(map[string]interface{}{"credit_balance": balance}, "", "").Eq("id", userID).Execute()
	require.NoError(f.t, err, "Failed to set user credit balance")
}
