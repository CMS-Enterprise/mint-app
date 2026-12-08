package resolvers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cms-enterprise/mint-app/pkg/logging"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/oktaapi"
	"github.com/cms-enterprise/mint-app/pkg/storage"
	"github.com/cms-enterprise/mint-app/pkg/userhelpers"
)

type fakeOktaClient struct {
	userInfo *models.UserInfo
}

func (f fakeOktaClient) FetchUserInfo(_ context.Context, _ string) (*models.UserInfo, error) {
	return f.userInfo, nil
}

func (f fakeOktaClient) SearchByName(_ context.Context, _ string) ([]*models.UserInfo, error) {
	return nil, nil
}

var _ oktaapi.Client = (*fakeOktaClient)(nil)

func TestUpdateUserAccountFromOkta_Success(t *testing.T) {
	ctx := context.Background()

	dbConfig, ldClient, logger, _, _ := getTestDependencies()
	store, err := storage.NewStore(dbConfig, ldClient)
	require.NoError(t, err)
	require.NoError(t, store.TruncateAllTablesDANGEROUS(logger))

	username := "TEST"

	// Create the existing account first.
	getUserInfo := func(ctx context.Context, _ string) (*models.UserInfo, error) {
		return &models.UserInfo{
			DisplayName: "Initial Test User",
			Email:       "initial@test.com",
			FirstName:   "Initial",
			LastName:    "User",
			Username:    username,
		}, nil
	}
	_, err = userhelpers.GetOrCreateUserAccount(
		ctx,
		store,
		store,
		username,
		true,  // hasLoggedIn
		false, // isMacUser
		userhelpers.GetUserInfoAccountInfoWrapperFunc(getUserInfo),
	)
	require.NoError(t, err)

	fakeOkta := fakeOktaClient{
		userInfo: &models.UserInfo{
			DisplayName: "Updated Test User",
			Email:       "updated@test.com",
			FirstName:   "Updated",
			LastName:    "User",
			Username:    username,
			Status:      "ACTIVE",
		},
	}

	resLogger := logging.NewZapLogger(logger)
	err = UpdateUserAccountFromOkta(ctx, store, fakeOkta, resLogger, username)
	require.NoError(t, err)

	updated, err := storage.UserAccountGetByUsername(store, username)
	require.NoError(t, err)
	require.NotNil(t, updated)

	require.Equal(t, "Updated Test User", updated.CommonName)
	require.Equal(t, "updated@test.com", updated.Email)
	require.Equal(t, "Updated", updated.GivenName)
	require.Equal(t, "User", updated.FamilyName)
	require.False(t, updated.IsDeactivated)
}

func TestUpdateUserAccountFromOkta_BlankOktaFieldsPreserveExisting(t *testing.T) {
	ctx := context.Background()

	dbConfig, ldClient, logger, _, _ := getTestDependencies()
	store, err := storage.NewStore(dbConfig, ldClient)
	require.NoError(t, err)
	require.NoError(t, store.TruncateAllTablesDANGEROUS(logger))

	username := "TEST"

	// Create the existing account first.
	getUserInfo := func(ctx context.Context, _ string) (*models.UserInfo, error) {
		return &models.UserInfo{
			DisplayName: "Initial Test User",
			Email:       "initial@test.com",
			FirstName:   "Initial",
			LastName:    "User",
			Username:    username,
		}, nil
	}
	_, err = userhelpers.GetOrCreateUserAccount(
		ctx,
		store,
		store,
		username,
		true,  // hasLoggedIn
		false, // isMacUser
		userhelpers.GetUserInfoAccountInfoWrapperFunc(getUserInfo),
	)
	require.NoError(t, err)

	// Okta returns a blank DisplayName, as can happen for profiles that don't
	// populate it. The update should succeed and keep the existing CommonName
	// rather than failing the zero_string check or persisting the blank.
	fakeOkta := fakeOktaClient{
		userInfo: &models.UserInfo{
			DisplayName: "",
			Email:       "updated@test.com",
			FirstName:   "Updated",
			LastName:    "User",
			Username:    username,
		},
	}

	resLogger := logging.NewZapLogger(logger)
	err = UpdateUserAccountFromOkta(ctx, store, fakeOkta, resLogger, username)
	require.NoError(t, err)

	updated, err := storage.UserAccountGetByUsername(store, username)
	require.NoError(t, err)
	require.NotNil(t, updated)

	require.Equal(t, "Initial Test User", updated.CommonName)
	require.Equal(t, "updated@test.com", updated.Email)
	require.Equal(t, "Updated", updated.GivenName)
	require.Equal(t, "User", updated.FamilyName)
}

func TestUpdateUserAccountFromOkta_ReactivatesUser(t *testing.T) {
	ctx := context.Background()

	dbConfig, ldClient, logger, _, _ := getTestDependencies()
	store, err := storage.NewStore(dbConfig, ldClient)
	require.NoError(t, err)
	require.NoError(t, store.TruncateAllTablesDANGEROUS(logger))

	username := "TEST"

	getUserInfo := func(ctx context.Context, _ string) (*models.UserInfo, error) {
		return &models.UserInfo{
			DisplayName: "Initial Test User",
			Email:       "initial@test.com",
			FirstName:   "Initial",
			LastName:    "User",
			Username:    username,
		}, nil
	}
	account, err := userhelpers.GetOrCreateUserAccount(
		ctx,
		store,
		store,
		username,
		true,  // hasLoggedIn
		false, // isMacUser
		userhelpers.GetUserInfoAccountInfoWrapperFunc(getUserInfo),
	)
	require.NoError(t, err)
	require.False(t, account.IsDeactivated, "new accounts should default to active")

	account.IsDeactivated = true
	deactivated, err := storage.UserAccountUpdateByUserName(store, account)
	require.NoError(t, err)
	require.True(t, deactivated.IsDeactivated)

	// An active Okta status reactivates a previously deactivated account.
	fakeOkta := fakeOktaClient{
		userInfo: &models.UserInfo{
			DisplayName: "Updated Test User",
			Email:       "updated@test.com",
			FirstName:   "Updated",
			LastName:    "User",
			Username:    username,
			Status:      "ACTIVE",
		},
	}

	resLogger := logging.NewZapLogger(logger)
	err = UpdateUserAccountFromOkta(ctx, store, fakeOkta, resLogger, username)
	require.NoError(t, err)

	updated, err := storage.UserAccountGetByUsername(store, username)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.False(t, updated.IsDeactivated)
	require.Equal(t, "Updated Test User", updated.CommonName)
}

func TestUpdateUserAccountFromOkta_DeprovisionedUser(t *testing.T) {
	ctx := context.Background()

	dbConfig, ldClient, logger, _, _ := getTestDependencies()
	store, err := storage.NewStore(dbConfig, ldClient)
	require.NoError(t, err)
	require.NoError(t, store.TruncateAllTablesDANGEROUS(logger))

	username := "TEST"
	getUserInfo := func(context.Context, string) (*models.UserInfo, error) {
		return &models.UserInfo{
			DisplayName: "Test User",
			Email:       "test@test.com",
			FirstName:   "Test",
			LastName:    "User",
			Username:    username,
		}, nil
	}
	account, err := userhelpers.GetOrCreateUserAccount(
		ctx, store, store, username, true, false,
		userhelpers.GetUserInfoAccountInfoWrapperFunc(getUserInfo),
	)
	require.NoError(t, err)
	require.False(t, account.IsDeactivated)

	fakeOkta := fakeOktaClient{userInfo: &models.UserInfo{
		DisplayName: "Test User",
		Email:       "test@test.com",
		FirstName:   "Test",
		LastName:    "User",
		Username:    username,
		Status:      "DEPROVISIONED",
	}}

	err = UpdateUserAccountFromOkta(ctx, store, fakeOkta, logging.NewZapLogger(logger), username)
	require.NoError(t, err)

	updated, err := storage.UserAccountGetByUsername(store, username)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.True(t, updated.IsDeactivated)
}

func TestUpdateUserAccountFromOkta_UserAccountMissing(t *testing.T) {
	ctx := context.Background()

	dbConfig, ldClient, logger, _, _ := getTestDependencies()
	store, err := storage.NewStore(dbConfig, ldClient)
	require.NoError(t, err)
	require.NoError(t, store.TruncateAllTablesDANGEROUS(logger))

	fakeOkta := fakeOktaClient{
		userInfo: &models.UserInfo{
			DisplayName: "Does Not Matter",
			Email:       "doesnotmatter@test.com",
			FirstName:   "Nope",
			LastName:    "User",
		},
	}

	resLogger := logging.NewZapLogger(logger)
	err = UpdateUserAccountFromOkta(ctx, store, fakeOkta, resLogger, "MISSING_USER_ACCOUNT")
	require.Error(t, err)
}
