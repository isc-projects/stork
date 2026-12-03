package dbmodel

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-pg/pg/v10"
	pkgerrors "github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"isc.org/stork/server/authdata"
	dbops "isc.org/stork/server/database"
	dbtest "isc.org/stork/server/database/test"
)

// Generates a bunch of users and stores them in the database.
func generateTestUsers(t *testing.T, db *dbops.PgDB) {
	for i := 0; i < 100; i++ {
		login := fmt.Sprintf("user-%d", i)
		user := &SystemUser{
			Login:    login,
			Email:    fmt.Sprintf("%s@example.org", login),
			Lastname: fmt.Sprintf("Lastname-%d", i),
			Name:     fmt.Sprintf("Name-%d", i),
		}
		_, err := CreateUserWithPassword(db, user, fmt.Sprintf("password-%d", i))
		require.NoError(t, err, "failed for index %d, login %s", i, user.Login)
	}
}

// Tests that default system user can be authenticated.
func TestDefaultUserAuthenticate(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Use default credentials of the admin user.
	user := &SystemUser{
		Login: "admin",
	}
	authOk, err := Authenticate(db, user, "admin")
	require.NoError(t, err)
	require.True(t, authOk)

	// The default user is by default in the super-admin group, which
	// should be returned.
	require.True(t, user.InGroup(&SystemGroup{Name: "super-admin"}))

	// Using wrong password should cause the authentication to fail.
	authOk, err = Authenticate(db, user, "wrong")
	require.NoError(t, err)
	require.False(t, authOk)
}

// Tests that system user can be added an authenticated.
func TestNewUserAuthenticate(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create new user.
	user := &SystemUser{
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
	}
	con, err := CreateUserWithPassword(db, user, "pass")
	require.False(t, con)
	require.NoError(t, err)

	require.NotZero(t, user.ID)

	authOk, err := Authenticate(db, user, "pass")
	require.NoError(t, err)
	require.True(t, authOk)

	// Modifying user's password should be possible.
	err = SetPassword(db, user.ID, "new password")
	require.NoError(t, err)

	// Authentication using old password should fail.
	authOk, err = Authenticate(db, user, "pass")
	require.NoError(t, err)
	require.False(t, authOk)

	// But it should pass with the new password.
	authOk, err = Authenticate(db, user, "new password")
	require.NoError(t, err)
	require.True(t, authOk)

	// If password is empty, it should remain unmodified in the database.
	err = SetPassword(db, user.ID, "")
	require.NoError(t, err)

	// Make sure that we can still authenticate (because the password hasn't changed).
	authOk, err = Authenticate(db, user, "new password")
	require.NoError(t, err)
	require.True(t, authOk)
}

// Tests that it is indicated when the user being updated is not found in
// the database.
func TestUpdateNoUser(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		ID:       123456,
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
	}
	con, err := UpdateUser(db, user)
	require.True(t, con)
	require.Error(t, err)
}

// Test that the authentication method and external ID cannot be changed.
func TestUpdateUserFixedMembers(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Email:                  "foo@bar",
		Lastname:               "Bar",
		Name:                   "Foo",
		AuthenticationMethodID: "foo",
		ExternalID:             "foo",
	}

	_, _ = CreateUser(db, user)

	// Act
	user.AuthenticationMethodID = "bar"
	user.ExternalID = "bar"
	conflict, err := UpdateUser(db, user)

	// Assert
	require.NoError(t, err)
	require.False(t, conflict)
	user, _ = GetUserByID(db, user.ID)
	require.EqualValues(t, "foo", user.AuthenticationMethodID)
	require.EqualValues(t, "foo", user.ExternalID)
}

// Tests that updating only external ID works and reports a conflict on
// duplicated external ID.
func TestUpdateUserExternalID(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user1 := &SystemUser{
		Login:                  "ldap-ext-id-1",
		Email:                  "ldap-ext-id-1@example.org",
		Lastname:               "One",
		Name:                   "LDAP",
		AuthenticationMethodID: "ldap",
		ExternalID:             "ldap-external-id-1",
	}
	_, err := CreateUser(db, user1)
	require.NoError(t, err)

	user2 := &SystemUser{
		Login:                  "ldap-ext-id-2",
		Email:                  "ldap-ext-id-2@example.org",
		Lastname:               "Two",
		Name:                   "LDAP",
		AuthenticationMethodID: "ldap",
		ExternalID:             "ldap-external-id-2",
	}
	_, err = CreateUser(db, user2)
	require.NoError(t, err)

	t.Run("Successful update", func(t *testing.T) {
		// Act
		user1.ExternalID = "ldap-external-id-1-new"
		conflict, err := UpdateUserExternalID(db, user1)

		// Assert
		require.NoError(t, err)
		require.False(t, conflict)

		user1Updated, err := GetUserByID(db, user1.ID)
		require.NoError(t, err)
		require.NotNil(t, user1Updated)
		require.EqualValues(t, "ldap-external-id-1-new", user1Updated.ExternalID)

		user2Updated, err := GetUserByID(db, user2.ID)
		require.NoError(t, err)
		require.NotNil(t, user2Updated)
		require.EqualValues(t, "ldap-external-id-2", user2Updated.ExternalID)
	})

	t.Run("Conflicting update", func(t *testing.T) {
		// Act
		user2.ExternalID = "ldap-external-id-1-new"
		conflict, err := UpdateUserExternalID(db, user2)

		// Assert.
		require.Error(t, err)
		require.True(t, conflict)

		user2AfterConflict, err := GetUserByID(db, user2.ID)
		require.NoError(t, err)
		require.NotNil(t, user2AfterConflict)
		require.EqualValues(t, "ldap-external-id-2", user2AfterConflict.ExternalID)
	})
}

// Test that the user is created properly.
func TestCreateUser(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Login:          "foobar",
		Email:          "foo@bar.org",
		Lastname:       "Bar",
		Name:           "Foo",
		ChangePassword: true,
	}

	// Act
	conflict, err := CreateUser(db, user)

	// Assert
	require.NoError(t, err)
	require.False(t, conflict)
	// Check if all data are inserted properly.
	dbUser, err := GetUserByID(db, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, "foobar", dbUser.Login)
	require.EqualValues(t, "foo@bar.org", dbUser.Email)
	require.EqualValues(t, "Bar", dbUser.Lastname)
	require.EqualValues(t, "Foo", dbUser.Name)
	require.EqualValues(t, "internal", dbUser.AuthenticationMethodID)
	require.True(t, dbUser.ChangePassword)
	// Check if there is no password entry.
	password := &SystemUserPassword{}
	password.ID = dbUser.ID
	err = db.Model(password).WherePK().Select()
	require.ErrorIs(t, err, pg.ErrNoRows)
}

// Test that the user with password is created properly.
func TestCreateUserWithPassword(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Login:    "foobar",
		Email:    "foo@bar.org",
		Lastname: "Bar",
		Name:     "Foo",
	}

	// Act
	conflict, err := CreateUserWithPassword(db, user, "barfoo")

	// Assert
	require.NoError(t, err)
	require.False(t, conflict)
	// Check if all data are inserted properly.
	dbUser, err := GetUserByID(db, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, "foobar", dbUser.Login)
	require.EqualValues(t, "foo@bar.org", dbUser.Email)
	require.EqualValues(t, "Bar", dbUser.Lastname)
	require.EqualValues(t, "Foo", dbUser.Name)
	require.EqualValues(t, "internal", dbUser.AuthenticationMethodID)
	require.False(t, dbUser.ChangePassword)
	// Check if there is a password entry.
	password := &SystemUserPassword{}
	password.ID = dbUser.ID
	err = db.Model(password).WherePK().Select()
	require.NoError(t, err)
}

// Test that the user with an empty password cannot be created.
func TestCreateUserWithEmptyPassword(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Login:    "foobar",
		Email:    "foo@bar.org",
		Lastname: "Bar",
		Name:     "Foo",
	}

	// Act
	conflict, err := CreateUserWithPassword(db, user, "")

	// Assert
	require.Error(t, err)
	require.False(t, conflict)
}

// Test that logins and emails of the users authenticated with the internal
// method cannot be duplicated.
func TestCreateUsersWithDuplicatedUserAndEmailFromInternalAuthentication(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Login:    "same",
		Email:    "same",
		Name:     "n",
		Lastname: "l",
	}

	_, _ = CreateUser(db, user)

	// Act
	_, errLogin := createUser(db, &SystemUser{
		Login:    "same",
		Email:    "unique",
		Name:     "n-login",
		Lastname: "l-login",
	})
	_, errEmail := createUser(db, &SystemUser{
		Login:    "unique",
		Email:    "same",
		Name:     "n-email",
		Lastname: "l-email",
	})

	// Assert
	require.Error(t, errLogin)
	require.Error(t, errEmail)
}

// Test that logins and emails of the users from the same but not internal
// authentication service may be duplicated.
func TestCreateUsersWithDuplicatedUserAndEmailFromNonInternalAuthentication(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Login:                  "same",
		Email:                  "same",
		Name:                   "n",
		Lastname:               "l",
		AuthenticationMethodID: "external",
	}

	_, _ = CreateUser(db, user)

	// Act
	_, errLogin := CreateUser(db, &SystemUser{
		Login:                  "same",
		Email:                  "unique",
		AuthenticationMethodID: "external",
		ExternalID:             "ex-id-1",
		Name:                   "n-login",
		Lastname:               "l-login",
	})
	_, errEmail := CreateUser(db, &SystemUser{
		Login:                  "unique",
		Email:                  "same",
		AuthenticationMethodID: "external",
		ExternalID:             "ex-id-2",
		Name:                   "n-email",
		Lastname:               "l-email",
	})

	// Assert
	require.NoError(t, errLogin)
	require.NoError(t, errEmail)
	users, _, err := GetUsersByPage(db, 0, 10, nil, "", SortDirAny)
	require.NoError(t, err)
	require.Len(t, users, 3)
}

// Test that logins and emails of the users from the different authentication
// services may be duplicated.
func TestCreateUsersWithDuplicatedUserAndEmailFromDifferentAuthentications(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Login:    "same",
		Email:    "same",
		Name:     "n",
		Lastname: "l",
	}

	_, _ = CreateUser(db, user)

	// Act
	_, errLogin := CreateUser(db, &SystemUser{
		Login:                  "same",
		Email:                  "unique",
		AuthenticationMethodID: "foo",
		ExternalID:             "ex-id-1",
		Name:                   "n-login",
		Lastname:               "l-login",
	})
	_, errEmail := CreateUser(db, &SystemUser{
		Login:                  "unique",
		Email:                  "same",
		AuthenticationMethodID: "foo",
		ExternalID:             "ex-id-2",
		Name:                   "n-email",
		Lastname:               "l-email",
	})

	// Assert
	require.NoError(t, errLogin)
	require.NoError(t, errEmail)
}

// Tests that conflict flag is returned when the inserted user is in
// conflict with existing user.
func TestCreateConflict(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Login:    "jankowal",
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
	}
	con, err := CreateUser(db, user)
	require.False(t, con)
	require.NoError(t, err)

	user = &SystemUser{
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
	}
	con, err = CreateUser(db, user)
	require.True(t, con)
	require.Error(t, err)
}

// Test that the user is successfully deleted.
func TestDeleteUser(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create new user.
	user := &SystemUser{
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
	}
	con, err := CreateUser(db, user)
	require.False(t, con)
	require.NoError(t, err)

	err = DeleteUser(db, user)
	require.NoError(t, err)

	// An attempt to delete the same user should result in an error.
	err = DeleteUser(db, user)
	require.Error(t, err)
	require.ErrorIs(t, pkgerrors.Cause(err), ErrNotExists)
}

// Tests that password can be modified.
func TestSetPassword(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create new user.
	user := &SystemUser{
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
	}
	con, err := CreateUserWithPassword(db, user, "pass")
	require.False(t, con)
	require.NoError(t, err)

	require.NotZero(t, user.ID)

	// Set new password for the user.
	err = SetPassword(db, user.ID, "newpass")
	require.NoError(t, err)

	// Authenticate with the new password.
	authOk, err := Authenticate(db, user, "newpass")
	require.NoError(t, err)
	require.True(t, authOk)

	// Also check that authentication with invalid password fails.
	authOk, err = Authenticate(db, user, "NewPass")
	require.NoError(t, err)
	require.False(t, authOk)

	// And finally check the original password doesn't work anymore.
	authOk, err = Authenticate(db, user, "pass")
	require.NoError(t, err)
	require.False(t, authOk)
}

// Helper function returning the password hash stored in the database for the given user.
func getPasswordHash(t *testing.T, db *dbops.PgDB, id int64) string {
	password := SystemUserPassword{ID: id}
	err := db.Model(&password).WherePK().Select()
	require.NoError(t, err)
	return password.Password
}

// Test that the password hashed with a lower bcrypt cost is rehashed with
// the current cost, and that the password still works afterwards.
func TestRehashPasswordIfNeeded(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
	}
	_, err := CreateUserWithPassword(db, user, "pass")
	require.NoError(t, err)
	// Store the password hashed with the lower cost, bypassing the trigger,
	// as it would be hashed before the cost was increased.
	_, err = db.Exec("ALTER TABLE system_user_password DISABLE TRIGGER system_user_password_before_insert_update")
	require.NoError(t, err)
	_, err = db.Exec("UPDATE system_user_password SET password_hash = crypt(?, gen_salt('bf', 6)) WHERE id = ?", "pass", user.ID)
	require.NoError(t, err)
	_, err = db.Exec("ALTER TABLE system_user_password ENABLE TRIGGER system_user_password_before_insert_update")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(getPasswordHash(t, db, user.ID), "$2a$06$"))

	// Act
	err = RehashPasswordIfNeeded(db, user.ID, "pass")

	// Assert
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(getPasswordHash(t, db, user.ID), currentPasswordHashPrefix))

	ok, err := Authenticate(db, &SystemUser{Email: user.Email}, "pass")
	require.NoError(t, err)
	require.True(t, ok)
}

// Test that the password already hashed with the current bcrypt cost is not
// rehashed.
func TestRehashPasswordIfNeededCurrentCost(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
	}
	_, err := CreateUserWithPassword(db, user, "pass")
	require.NoError(t, err)
	hash := getPasswordHash(t, db, user.ID)
	require.True(t, strings.HasPrefix(hash, currentPasswordHashPrefix))

	// Act
	err = RehashPasswordIfNeeded(db, user.ID, "pass")

	// Assert
	require.NoError(t, err)
	// The hash would differ if it was rehashed because of the random salt.
	require.Equal(t, hash, getPasswordHash(t, db, user.ID))
}

// Test that rehashing the password of a non-existing user is not an error.
func TestRehashPasswordIfNeededNoUser(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Act
	err := RehashPasswordIfNeeded(db, 123, "pass")

	// Assert
	require.NoError(t, err)
}

// Tests that password update fails when user does not exist.
func TestSetPasswordNoUser(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	err := SetPassword(db, 123, "newpass")
	require.Error(t, err)
}

// Test that the password is successfully changed if the current password
// is valid and that the password is not changed if the current password
// specified is invalid.
func TestChangePassword(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create new user.
	user := &SystemUser{
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
	}
	con, err := CreateUserWithPassword(db, user, "pass")
	require.False(t, con)
	require.NoError(t, err)

	// Provide invalid current password. The original password should not change.
	err = ChangePassword(db, user.ID, "invalid", "newpass")
	require.ErrorIs(t, err, ErrInvalidPassword)

	// Still should authenticate with the current password.
	authOk, err := Authenticate(db, user, "pass")
	require.NoError(t, err)
	require.True(t, authOk)

	// Provide valid password. The original password should be modified.
	err = ChangePassword(db, user.ID, "pass", "newpass")
	require.NoError(t, err)

	// Authenticate with the new password.
	authOk, err = Authenticate(db, user, "newpass")
	require.NoError(t, err)
	require.True(t, authOk)
}

// Tests that changing password resets the change password flag.
func TestChangePasswordResetChangeFlag(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Email:          "user@example.com",
		Lastname:       "Foo",
		Name:           "Bar",
		Login:          "foobar",
		ChangePassword: true,
	}

	_, _ = CreateUserWithPassword(db, user, "pass")

	// Act
	err := ChangePassword(db, user.ID, "pass", "newpass")

	// Assert
	require.NoError(t, err)
	user, _ = GetUserByID(db, user.ID)
	require.False(t, user.ChangePassword)
}

// Tests that all system users can be fetched from the database.
func TestGetUsers(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	generateTestUsers(t, db)

	users, total, err := GetUsersByPage(db, 0, 1000, nil, "", SortDirAny)
	require.NoError(t, err)
	require.Len(t, users, 101)
	require.EqualValues(t, 101, total)

	var prevID int64
	for _, u := range users {
		// Make sure that by default the users are ordered by ID.
		require.Greater(t, u.ID, prevID)
		prevID = u.ID
	}
}

// Tests that users can be fetched and sorted by login.
func TestGetUsersSortByLogin(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	generateTestUsers(t, db)

	users, total, err := GetUsersByPage(db, 0, 1000, nil, "login", SortDirAsc)
	require.NoError(t, err)
	require.Len(t, users, 101)
	require.EqualValues(t, 101, total)

	prevLogin := ""
	for _, u := range users {
		// Make sure that the users are ordered by login.
		require.Greater(t, u.Login, prevLogin)
		prevLogin = u.Login
	}
}

// Tests that a page of users can be fetched.
func TestGetUsersPage(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	generateTestUsers(t, db)

	users, total, err := GetUsersByPage(db, 50, 10, nil, "", SortDirAny)
	require.NoError(t, err)
	require.Len(t, users, 10)
	require.EqualValues(t, 51, users[0].ID)
	require.EqualValues(t, 101, total)

	var prevID int64
	for _, u := range users {
		// Make sure that by default the users are ordered by ID.
		require.Greater(t, u.ID, prevID)
		prevID = u.ID
	}
}

// Tests that last page of users can be fetched without issues.
func TestGetUsersLastPage(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	generateTestUsers(t, db)

	users, total, err := GetUsersByPage(db, 90, 20, nil, "", SortDirAny)
	require.NoError(t, err)
	require.Len(t, users, 11)
	require.EqualValues(t, 91, users[0].ID)
	require.EqualValues(t, 101, total)

	var prevID int64
	for _, u := range users {
		// Make sure that by default the users are ordered by ID.
		require.Greater(t, u.ID, prevID)
		prevID = u.ID
	}
}

// Check filtering users by text.
func TestGetUsersPageByText(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	generateTestUsers(t, db)

	text := "3"
	users, total, err := GetUsersByPage(
		db, 0, 100,
		&UsersByPageFilters{Text: &text},
		"login", SortDirAsc,
	)
	require.NoError(t, err)
	require.Len(t, users, 19)
	require.EqualValues(t, 19, total)
	require.EqualValues(t, "user-13", users[0].Login)
	require.EqualValues(t, "user-32", users[5].Login)
	require.EqualValues(t, "user-37", users[10].Login)
	require.EqualValues(t, "user-93", users[18].Login)
}

// Checks filtering users by authentication method.
func TestGetUsersPageByAuthenticationMethod(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	_, err := CreateUser(db, &SystemUser{
		Login:                  "auth-filter-ldap-1",
		Email:                  "auth-filter-ldap-1@example.org",
		Lastname:               "Ldap",
		Name:                   "One",
		AuthenticationMethodID: "ldap",
		ExternalID:             "ldap-1",
	})
	require.NoError(t, err)

	_, err = CreateUser(db, &SystemUser{
		Login:                  "auth-filter-ldap-2",
		Email:                  "auth-filter-ldap-2@example.org",
		Lastname:               "Ldap",
		Name:                   "Two",
		AuthenticationMethodID: "ldap",
		ExternalID:             "ldap-2",
	})
	require.NoError(t, err)

	_, err = CreateUser(db, &SystemUser{
		Login:                  "auth-filter-oidc-1",
		Email:                  "auth-filter-oidc-1@example.org",
		Lastname:               "Oidc",
		Name:                   "One",
		AuthenticationMethodID: "oidc",
		ExternalID:             "oidc-1",
	})
	require.NoError(t, err)

	t.Run("no other filters", func(t *testing.T) {
		ldapUsers, total, err := GetUsersByPage(
			db, 0, 100,
			&UsersByPageFilters{AuthenticationMethod: "ldap"},
			"", SortDirAny,
		)
		require.NoError(t, err)
		require.Len(t, ldapUsers, 2)
		require.EqualValues(t, 2, total)
		for _, user := range ldapUsers {
			require.EqualValues(t, "ldap", user.AuthenticationMethodID)
		}
	})

	t.Run("filter by text and authentication method", func(t *testing.T) {
		text := "auth-filter-ldap-1"
		filteredUsers, filteredTotal, err := GetUsersByPage(
			db, 0, 100,
			&UsersByPageFilters{Text: &text, AuthenticationMethod: "ldap"},
			"", SortDirAny,
		)
		require.NoError(t, err)
		require.Len(t, filteredUsers, 1)
		require.EqualValues(t, 1, filteredTotal)
		require.EqualValues(t, "auth-filter-ldap-1", filteredUsers[0].Login)
		require.EqualValues(t, "ldap", filteredUsers[0].AuthenticationMethodID)
	})

	t.Run("unknown authentication method", func(t *testing.T) {
		nonExistingMethodUsers, nonExistingMethodTotal, err := GetUsersByPage(
			db, 0, 100,
			&UsersByPageFilters{AuthenticationMethod: "non-existing-auth-method"},
			"", SortDirAny,
		)
		require.NoError(t, err)
		require.Empty(t, nonExistingMethodUsers)
		require.Zero(t, nonExistingMethodTotal)
	})
}

// Tests that user can be fetched by Id.
func TestGetUserByID(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	generateTestUsers(t, db)

	users, total, err := GetUsersByPage(db, 0, 1000, nil, "", SortDirAny)
	require.NoError(t, err)
	require.EqualValues(t, 101, total)

	user, err := GetUserByID(db, users[0].ID)
	require.NoError(t, err)
	require.NotNil(t, user)

	user, err = GetUserByID(db, 1234567)
	require.NoError(t, err)
	require.Nil(t, user)
}

// Test that user associations with groups are created when the user
// is created or updated.
func TestUserGroups(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create a user account.
	user := &SystemUser{
		Login:    "test",
		Email:    "test@example.org",
		Lastname: "Smith",
		Name:     "John",
		Groups: []*SystemGroup{
			{
				ID: SuperAdminGroupID,
			},
			{
				ID: AdminGroupID,
			},
		},
	}

	_, err := CreateUser(db, user)
	require.NoError(t, err)
	require.NotZero(t, user.ID)

	// Fetch the user by id. It should also return the groups it belongs to.
	returned, err := GetUserByID(db, user.ID)
	require.NotNil(t, returned)
	require.NoError(t, err)

	// Fetch the user by id. It should also return the groups it belongs to.
	returned, err = GetUserByID(db, user.ID)
	require.NotNil(t, returned)
	require.NoError(t, err)

	require.Len(t, returned.Groups, 2)
	require.True(t, returned.InGroup(&SystemGroup{Name: "super-admin"}))
	require.True(t, returned.InGroup(&SystemGroup{Name: "admin"}))

	// Remove the user from one of the groups.
	user.Groups = []*SystemGroup{
		{
			ID: 2,
		},
	}

	// Updating the user should also cause the groups to be updated.
	_, err = UpdateUser(db, user)
	require.NoError(t, err)

	returned, err = GetUserByID(db, user.ID)
	require.NotNil(t, returned)
	require.NoError(t, err)

	// Fetch the user by id. It should also return new groups.
	returned, err = GetUserByID(db, user.ID)
	require.NotNil(t, returned)
	require.NoError(t, err)

	// The groups should have been updated. One group should now be gone.
	require.Len(t, returned.Groups, 1)
	require.False(t, returned.InGroup(&SystemGroup{Name: "super-admin"}))
	require.True(t, returned.InGroup(&SystemGroup{Name: "admin"}))
}

// Test that the internal database ID is fetched by the authentication method
// and the external ID properly.
func TestGetUserIDByExternalID(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	user := &SystemUser{
		Login:                  "login",
		Email:                  "email@example.com",
		Lastname:               "Last",
		Name:                   "Name",
		AuthenticationMethodID: "method",
		ExternalID:             "externalID",
		Groups:                 []*SystemGroup{{ID: SuperAdminGroupID}},
	}

	_, _ = CreateUser(db, user)

	// Act
	nonExistUser, nonExistErr := GetUserByExternalID(db, "method", "nonExistingID")
	dbUser, err := GetUserByExternalID(db, "method", "externalID")

	// Assert
	require.NoError(t, nonExistErr)
	require.Zero(t, nonExistUser)

	require.NoError(t, err)
	require.EqualValues(t, user.ID, dbUser.ID)
	require.Len(t, dbUser.Groups, 1)
	require.EqualValues(t, SuperAdminGroupID, dbUser.Groups[0].ID)
}

// Test that user can be associated with a group and then the groups
// are returned along with the user.
func TestAddToGroupByID(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create a user account.
	user := &SystemUser{
		Login:    "test",
		Email:    "test@example.org",
		Lastname: "Smith",
		Name:     "John",
	}
	_, err := CreateUser(db, user)
	require.NoError(t, err)
	require.NotZero(t, user.ID)

	// Associate the user with two predefined groups.
	added, err := user.AddToGroupByID(db, &SystemGroup{ID: 1})
	require.NoError(t, err)
	require.True(t, added)

	added, err = user.AddToGroupByID(db, &SystemGroup{ID: 2})
	require.NoError(t, err)
	require.True(t, added)

	// Fetch the user by id. It should also return the groups it belongs to.
	returned, err := GetUserByID(db, user.ID)
	require.NotNil(t, returned)
	require.NoError(t, err)

	require.Len(t, returned.Groups, 2)
	require.True(t, returned.InGroup(&SystemGroup{Name: "super-admin"}))
	require.True(t, returned.InGroup(&SystemGroup{Name: "admin"}))

	// Another attempt to add the user to the same group should be no-op.
	added, err = user.AddToGroupByID(db, &SystemGroup{ID: 1})
	require.NoError(t, err)
	require.False(t, added)
}

// Test that the user is successfully deleted if added to super-admin group.
func TestDeleteUserInGroup(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create new user.
	user := &SystemUser{
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
		Groups: []*SystemGroup{
			{
				ID: SuperAdminGroupID,
			},
		},
	}
	con, err := CreateUser(db, user)
	require.False(t, con)
	require.NoError(t, err)

	err = DeleteUser(db, user)
	require.NoError(t, err)

	// An attempt to delete the same user should result in an error.
	err = DeleteUser(db, user)
	require.Error(t, err)
	require.ErrorIs(t, pkgerrors.Cause(err), ErrNotExists)
}

// Test that the user is successfully added by AddOrUpdateExternalUser.
func TestAddOrUpdateExternalUserAddsUser(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	externalUser := &authdata.User{
		ID:       "external_id",
		Login:    "jan_external",
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly, 99}, // 99 is non-existing group ID in test, should be ignored.
	}

	// Act
	systemUser, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")

	// Assert
	require.NoError(t, err)
	require.NotNil(t, systemUser)
	require.Equal(t, externalUser.ID, systemUser.ExternalID)
	require.Equal(t, externalUser.Login, systemUser.Login)
	require.Equal(t, externalUser.Email, systemUser.Email)
	require.Equal(t, externalUser.Name, systemUser.Name)
	require.Equal(t, externalUser.Lastname, systemUser.Lastname)
	require.NotNil(t, systemUser.Groups)
	require.Len(t, systemUser.Groups, 1)
	require.Equal(t, ReadOnlyGroupID, systemUser.Groups[0].ID)
	require.Equal(t, "ext_method", systemUser.AuthenticationMethodID)
	require.Greater(t, systemUser.ID, int64(0))
	require.False(t, systemUser.ChangePassword)
	require.False(t, systemUser.ExternallyManagedGroups)

	// Add another very similar user, but with different authentication method.
	systemUser2, err := AddOrUpdateExternalUser(db, externalUser, "other_method")

	require.NoError(t, err)
	require.NotNil(t, systemUser2)
	require.Equal(t, externalUser.ID, systemUser2.ExternalID)
	require.Equal(t, externalUser.Login, systemUser2.Login)
	require.Equal(t, externalUser.Email, systemUser2.Email)
	require.Equal(t, externalUser.Name, systemUser2.Name)
	require.Equal(t, externalUser.Lastname, systemUser2.Lastname)
	require.NotNil(t, systemUser2.Groups)
	require.Len(t, systemUser2.Groups, 1)
	require.Equal(t, ReadOnlyGroupID, systemUser2.Groups[0].ID)
	require.Equal(t, "other_method", systemUser2.AuthenticationMethodID)
	require.Greater(t, systemUser2.ID, systemUser.ID)
	require.False(t, systemUser2.ChangePassword)
	require.False(t, systemUser2.ExternallyManagedGroups)
}

// Test that the user is successfully updated by AddOrUpdateExternalUser.
func TestAddOrUpdateExternalUserUpdatesUser(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	externalUser := &authdata.User{
		ID:       "external_id",
		Login:    "jan_external",
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
	}

	// Act
	createdUser, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, createdUser)
	// Add another very similar user, but with different authentication method.
	createdUser2, err := AddOrUpdateExternalUser(db, externalUser, "other_method")
	require.NoError(t, err)
	require.NotNil(t, createdUser2)
	// Update external user data.
	externalUser.Login = "jan_new"
	externalUser.Email = "jan_new@example.org"
	externalUser.Name = "Janek"
	externalUser.Lastname = "Kowalsky"
	externalUser.Groups = []authdata.UserGroupID{authdata.UserGroupIDAdmin} // Update with changed groups, but this should be ignored and groups should remain untouched.
	updatedUser, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")

	// Assert
	require.NoError(t, err)
	require.NotNil(t, updatedUser)
	require.Equal(t, createdUser.ID, updatedUser.ID)
	require.Equal(t, externalUser.ID, updatedUser.ExternalID)
	require.Equal(t, externalUser.Login, updatedUser.Login)
	require.Equal(t, externalUser.Email, updatedUser.Email)
	require.Equal(t, externalUser.Name, updatedUser.Name)
	require.Equal(t, externalUser.Lastname, updatedUser.Lastname)
	require.NotNil(t, updatedUser.Groups)
	require.Len(t, updatedUser.Groups, 1)
	require.Equal(t, ReadOnlyGroupID, updatedUser.Groups[0].ID) // Because groups are managed internally for the user, groups association should not change.
	require.Equal(t, "ext_method", updatedUser.AuthenticationMethodID)
	require.Greater(t, updatedUser.ID, int64(0))
	require.Greater(t, createdUser2.ID, updatedUser.ID)
	require.NotEqual(t, createdUser2.Login, updatedUser.Login)
	require.NotEqual(t, createdUser2.Email, updatedUser.Email)
}

// Test that AddOrUpdateExternalUser follows external group mapping changes.
func TestAddOrUpdateExternalUserFollowsGroupMappingChanges(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	externalUser := &authdata.User{
		ID:                      "external_id",
		Login:                   "jan_external",
		Email:                   "jan@example.org",
		Lastname:                "Kowalski",
		Name:                    "Jan",
		ExternallyManagedGroups: true,
	}

	// Act
	createdUser, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")

	// Assert
	require.NoError(t, err)
	require.NotNil(t, createdUser)
	require.Nil(t, createdUser.Groups)
	require.True(t, createdUser.ExternallyManagedGroups)

	// User was assigned externally to group which was mapped to Stork Admin group.
	externalUser.Groups = []authdata.UserGroupID{authdata.UserGroupIDAdmin}

	updatedUser, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")

	require.NoError(t, err)
	require.NotNil(t, updatedUser)
	require.Equal(t, createdUser.ID, updatedUser.ID)
	require.NotNil(t, updatedUser.Groups)
	require.Len(t, updatedUser.Groups, 1)
	require.Equal(t, AdminGroupID, updatedUser.Groups[0].ID)

	// User's group assignment was revoked externally.
	externalUser.Groups = nil

	updatedUser, err = AddOrUpdateExternalUser(db, externalUser, "ext_method")

	require.NoError(t, err)
	require.NotNil(t, updatedUser)
	require.Equal(t, createdUser.ID, updatedUser.ID)
	require.Nil(t, updatedUser.Groups)

	// External group management was disabled.
	externalUser.ExternallyManagedGroups = false
	externalUser.Groups = []authdata.UserGroupID{authdata.UserGroupIDReadOnly}

	// Stork super-admin changed user group internally.
	updatedUser.Groups = []*SystemGroup{
		{ID: AdminGroupID},
	}
	err = createUserGroups(db, updatedUser)
	require.NoError(t, err)

	updatedUser, err = AddOrUpdateExternalUser(db, externalUser, "ext_method")

	require.NoError(t, err)
	require.NotNil(t, updatedUser)
	require.NotNil(t, updatedUser.Groups)
	require.Len(t, updatedUser.Groups, 1)
	require.Equal(t, AdminGroupID, updatedUser.Groups[0].ID) // Internally assigned group should be applied.
	require.False(t, updatedUser.ExternallyManagedGroups)
}

// Test that the user is not added by AddOrUpdateExternalUser when DB integrity violation occurs.
func TestAddOrUpdateExternalUserFails(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	externalUser := &authdata.User{
		ID:       "external_id",
		Login:    "jan_external",
		Email:    "jan@example.org",
		Lastname: "Kowalski",
		Name:     "Jan",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly, 99}, // 99 is non-existing group ID in test, should be ignored.
	}

	// Act
	systemUser, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser)
	externalUser2 := externalUser
	externalUser2.ID = "other_id"
	systemUser2, err := AddOrUpdateExternalUser(db, externalUser2, "ext_method")

	// Assert
	require.Error(t, err)
	require.Nil(t, systemUser2)
}

// Test that the external user without login is added and updated by AddOrUpdateExternalUser
// when unique index is in use for system user login.
func TestAddOrUpdateExternalUserWithoutLoginWhenUniqueConstraintApplied(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	externalUser := &authdata.User{
		ID:       "external_id",
		Email:    "jan@example.org", // Login is missing.
		Lastname: "Kowalski",
		Name:     "Jan",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
	}

	externalUser2 := &authdata.User{
		ID:       "other_external_id",
		Email:    "other@example.org", // Login is missing.
		Lastname: "Bar",
		Name:     "Foo",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
	}

	externalUser3 := &authdata.User{
		ID:       "some_external_id",
		Login:    "some_login",
		Email:    "some_login@example.org",
		Lastname: "Baz",
		Name:     "Fooz",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
	}

	externalUser4 := &authdata.User{
		ID:       "some_external_id",
		Email:    "some_login@example.org", // Login is missing.
		Lastname: "Baz",
		Name:     "Fooz",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
	}

	// Act + Assert
	// 1st call, user is created.
	systemUser, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser)

	// 2nd call, user is updated.
	systemUser2, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser2)

	// 1st call, user is created.
	systemUser3, err := AddOrUpdateExternalUser(db, externalUser2, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser3)

	// 2nd call, user is updated.
	systemUser4, err := AddOrUpdateExternalUser(db, externalUser2, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser4)

	// 1st call, user is created.
	systemUser5, err := AddOrUpdateExternalUser(db, externalUser3, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser5)

	// 2nd call, user is updated.
	systemUser6, err := AddOrUpdateExternalUser(db, externalUser4, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser6)
	require.EqualValues(t, systemUser5.ID, systemUser6.ID)
	require.Empty(t, systemUser6.Login)
}

// Test that the external user without email is added and updated by AddOrUpdateExternalUser
// when unique index is in use for system user email.
func TestAddOrUpdateExternalUserWithoutEmailWhenUniqueConstraintApplied(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	externalUser := &authdata.User{
		ID:       "external_id",
		Login:    "jan", // Email is missing.
		Lastname: "Kowalski",
		Name:     "Jan",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
	}

	externalUser2 := &authdata.User{
		ID:       "other_external_id",
		Login:    "foo", // Email is missing.
		Lastname: "Bar",
		Name:     "Foo",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
	}

	externalUser3 := &authdata.User{
		ID:       "some_external_id",
		Login:    "some_login",
		Email:    "some_login@example.org",
		Lastname: "Baz",
		Name:     "Fooz",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
	}

	externalUser4 := &authdata.User{
		ID:       "some_external_id",
		Login:    "some_login", // Email is missing.
		Lastname: "Baz",
		Name:     "Fooz",
		Groups:   []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
	}

	// Act + Assert
	// 1st call, user is created.
	systemUser, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser)

	// 2nd call, user is updated.
	systemUser2, err := AddOrUpdateExternalUser(db, externalUser, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser2)

	// 1st call, user is created.
	systemUser3, err := AddOrUpdateExternalUser(db, externalUser2, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser3)

	// 2nd call, user is updated.
	systemUser4, err := AddOrUpdateExternalUser(db, externalUser2, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser4)

	// 1st call, user is created.
	systemUser5, err := AddOrUpdateExternalUser(db, externalUser3, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser5)

	// 2nd call, user is updated.
	systemUser6, err := AddOrUpdateExternalUser(db, externalUser4, "ext_method")
	require.NoError(t, err)
	require.NotNil(t, systemUser6)
	require.EqualValues(t, systemUser5.ID, systemUser6.ID)
	require.Empty(t, systemUser6.Email)
}
