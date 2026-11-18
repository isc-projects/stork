package ldap_test

import (
	"slices"
	"strings"
	"testing"

	goldap "github.com/go-ldap/ldap/v3"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"isc.org/stork/ldap"
	"isc.org/stork/server/authdata"
)

const (
	testUserName = "dobromir"
	testPassword = "secret"
	testUserDN   = "uid=dobromir,ou=users,dc=example,dc=org"
)

// Returns the LDAP settings used in the authenticator tests.
func newAuthenticatorTestSettings() ldap.Settings {
	return ldap.Settings{
		DialURL:      "ldap://ldap.example.org:389",
		Root:         "dc=example,dc=org",
		BindUserDN:   "cn=admin,dc=example,dc=org",
		BindPassword: "admin-secret",
		AttributeNames: ldap.LDAPAttributeNames{
			ObjectClassGroup: "groupOfNames",
			GroupMember:      "member",
			GroupCommonName:  "cn",
			ObjectClassUser:  "inetOrgPerson",
			UserID:           "uid",
			FirstName:        "givenName",
			LastName:         "sn",
			Email:            "mail",
			UniqueIdentifier: "entryUUID",
		},
		GroupMapping: ldap.GroupMapping{
			SuperAdmin: ldap.CommaSeparatedStrings{"stork-super-admins"},
			Admin:      ldap.CommaSeparatedStrings{"stork-admins"},
			ReadOnly:   ldap.CommaSeparatedStrings{"stork-readers"},
		},
	}
}

// Constructs the authenticator that uses the provided mock driver.
func newTestAuthenticator(settings ldap.Settings, driver ldap.LDAPDriver) ldap.Authenticator {
	return ldap.NewAuthenticatorWithDriverFactory(settings, func(bool) ldap.LDAPDriver {
		return driver
	})
}

// Matches the search request for the user DN.
func isUserDNSearch(request *goldap.SearchRequest) bool {
	return slices.Equal(request.Attributes, []string{"dn"})
}

// Matches the search request for the user profile.
func isUserProfileSearch(request *goldap.SearchRequest) bool {
	return slices.Contains(request.Attributes, "entryUUID")
}

// Matches the search request for the user group membership.
func isGroupMembershipSearch(request *goldap.SearchRequest) bool {
	return strings.Contains(request.Filter, "(objectClass=groupOfNames)")
}

// Returns the search result with the user DN.
func newUserDNSearchResult() *goldap.SearchResult {
	return &goldap.SearchResult{
		Entries: []*goldap.Entry{{DN: testUserDN}},
	}
}

// Returns the search result with the user profile.
func newUserProfileSearchResult() *goldap.SearchResult {
	return &goldap.SearchResult{
		Entries: []*goldap.Entry{
			goldap.NewEntry(testUserDN, map[string][]string{
				"entryUUID": {"0000-1111-2222-3333"},
				"givenName": {"Dobromir"},
				"sn":        {"Pomyslowy"},
				"mail":      {"dobromir@example.org"},
			}),
		},
	}
}

// Returns the search result with the groups of given common names.
func newGroupSearchResult(groupCNs ...string) *goldap.SearchResult {
	result := &goldap.SearchResult{}
	for _, cn := range groupCNs {
		result.Entries = append(result.Entries, goldap.NewEntry(
			"cn="+cn+",ou=groups,dc=example,dc=org",
			map[string][]string{"cn": {cn}},
		))
	}
	return result
}

// Sets the expectations of the driver calls preceding the group membership
// search: connection, maintenance bind, user DN search, user bind,
// maintenance re-bind and user profile search.
func expectAuthenticationUntilProfile(mock *MockLDAPDriver) []any {
	return []any{
		mock.EXPECT().Dial("ldap://ldap.example.org:389", gomock.Nil(), gomock.Any()).Return(nil),
		mock.EXPECT().SimpleBind("cn=admin,dc=example,dc=org", "admin-secret", false).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserDNSearch)).Return(newUserDNSearchResult(), nil),
		mock.EXPECT().SimpleBind(testUserDN, testPassword, false).Return(nil),
		mock.EXPECT().SimpleBind("cn=admin,dc=example,dc=org", "admin-secret", false).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserProfileSearch)).Return(newUserProfileSearchResult(), nil),
	}
}

// Returns pointers to the test credentials.
func newTestCredentials() (*string, *string) {
	userName := testUserName
	password := testPassword
	return &userName, &password
}

// Tests that the authenticator can be created.
func TestNewAuthenticator(t *testing.T) {
	// Arrange & Act
	authenticator := ldap.NewAuthenticator(ldap.Settings{})

	// Assert
	require.NotNil(t, authenticator)
}

// Tests that the authenticator is configured only if the LDAP server URL is
// provided.
func TestAuthenticatorIsConfigured(t *testing.T) {
	t.Run("configured", func(t *testing.T) {
		authenticator := ldap.NewAuthenticator(ldap.Settings{DialURL: "ldap://foo"})
		require.True(t, authenticator.IsConfigured())
	})

	t.Run("not configured", func(t *testing.T) {
		authenticator := ldap.NewAuthenticator(ldap.Settings{})
		require.False(t, authenticator.IsConfigured())
	})
}

// Tests that the authenticator returns the LDAP metadata including the login
// form labels.
func TestAuthenticatorGetMetadata(t *testing.T) {
	// Arrange
	authenticator := ldap.NewAuthenticator(ldap.Settings{})

	// Act
	metadata := authenticator.GetMetadata()

	// Assert
	require.NotNil(t, metadata)
	require.Equal(t, "ldap", metadata.GetID())
	require.Equal(t, "LDAP", metadata.GetName())
	require.NotEmpty(t, metadata.GetDescription())
	require.Equal(t, "Username", metadata.GetIdentifierFormLabel())
	require.Equal(t, "Password", metadata.GetSecretFormLabel())

	var _ authdata.AuthenticationMetadata = metadata
	var _ authdata.AuthenticationMetadataForm = metadata
}

// Tests that the LDAP metadata doesn't provide an icon.
func TestAuthenticatorGetMetadataIcon(t *testing.T) {
	// Arrange
	authenticator := ldap.NewAuthenticator(ldap.Settings{})

	// Act
	icon, err := authenticator.GetMetadata().GetIcon()

	// Assert
	require.Error(t, err)
	require.Nil(t, icon)
}

// Tests that the authentication fails without contacting the LDAP server if
// the username is not provided.
func TestAuthenticateMissingUserName(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), NewMockLDAPDriver(ctrl))
	password := testPassword

	// Act
	user, err := authenticator.Authenticate(nil, &password)

	// Assert
	require.ErrorIs(t, err, ldap.ErrValidation)
	require.ErrorContains(t, err, "username")
	require.Nil(t, user)
}

// Tests that the authentication fails without contacting the LDAP server if
// the password is not provided.
func TestAuthenticateMissingPassword(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), NewMockLDAPDriver(ctrl))
	userName := testUserName

	// Act
	user, err := authenticator.Authenticate(&userName, nil)

	// Assert
	require.ErrorIs(t, err, ldap.ErrValidation)
	require.ErrorContains(t, err, "password")
	require.Nil(t, user)
}

// Tests that the debug setting is passed to the driver factory.
func TestAuthenticatePassesDebugSettingToDriver(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	mock.EXPECT().Dial(gomock.Any(), gomock.Any(), gomock.Any()).Return(errTest)
	settings := newAuthenticatorTestSettings()
	settings.Debug = true
	var debug bool
	authenticator := ldap.NewAuthenticatorWithDriverFactory(settings, func(enableDebugging bool) ldap.LDAPDriver {
		debug = enableDebugging
		return mock
	})
	userName, password := newTestCredentials()

	// Act
	_, _ = authenticator.Authenticate(userName, password)

	// Assert
	require.True(t, debug)
}

// Tests that the authentication fails if the connection to the LDAP server
// cannot be established.
func TestAuthenticateConnectionError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	mock.EXPECT().Dial(gomock.Any(), gomock.Any(), gomock.Any()).Return(errTest)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.ErrorIs(t, err, errTest)
	require.Nil(t, user)
}

// Tests that the authentication fails if the maintenance user cannot bind.
func TestAuthenticateMaintenanceBindError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	gomock.InOrder(
		mock.EXPECT().Dial(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().SimpleBind("cn=admin,dc=example,dc=org", "admin-secret", false).Return(errTest),
		mock.EXPECT().Close(),
	)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.ErrorIs(t, err, errTest)
	require.Nil(t, user)
}

// Tests that the authentication fails if the user DN search fails.
func TestAuthenticateUserDNSearchError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	gomock.InOrder(
		mock.EXPECT().Dial(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().SimpleBind(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserDNSearch)).Return(nil, errTest),
		mock.EXPECT().Close(),
	)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.ErrorIs(t, err, errTest)
	require.ErrorContains(t, err, "searching for user DN failed")
	require.Nil(t, user)
}

// Tests that the authentication fails if the user is not found in LDAP.
func TestAuthenticateUserNotFound(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	gomock.InOrder(
		mock.EXPECT().Dial(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().SimpleBind(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserDNSearch)).Return(&goldap.SearchResult{}, nil),
		mock.EXPECT().Close(),
	)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.ErrorContains(t, err, "no data found")
	require.Nil(t, user)
}

// Tests that the authentication fails if the user password is invalid.
func TestAuthenticateInvalidPassword(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	gomock.InOrder(
		mock.EXPECT().Dial(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().SimpleBind("cn=admin,dc=example,dc=org", "admin-secret", false).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserDNSearch)).Return(newUserDNSearchResult(), nil),
		mock.EXPECT().SimpleBind(testUserDN, "wrong", false).Return(errTest),
		mock.EXPECT().Close(),
	)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), mock)
	userName := testUserName
	password := "wrong"

	// Act
	user, err := authenticator.Authenticate(&userName, &password)

	// Assert
	require.ErrorIs(t, err, errTest)
	require.Nil(t, user)
}

// Tests that the authentication fails if the maintenance user cannot re-bind
// after verifying the user password.
func TestAuthenticateMaintenanceRebindError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	gomock.InOrder(
		mock.EXPECT().Dial(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().SimpleBind("cn=admin,dc=example,dc=org", "admin-secret", false).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserDNSearch)).Return(newUserDNSearchResult(), nil),
		mock.EXPECT().SimpleBind(testUserDN, testPassword, false).Return(nil),
		mock.EXPECT().SimpleBind("cn=admin,dc=example,dc=org", "admin-secret", false).Return(errTest),
		mock.EXPECT().Close(),
	)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.ErrorIs(t, err, errTest)
	require.Nil(t, user)
}

// Tests that the authentication fails if the user profile search fails.
func TestAuthenticateUserProfileSearchError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	gomock.InOrder(
		mock.EXPECT().Dial(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().SimpleBind(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserDNSearch)).Return(newUserDNSearchResult(), nil),
		mock.EXPECT().SimpleBind(testUserDN, testPassword, false).Return(nil),
		mock.EXPECT().SimpleBind(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserProfileSearch)).Return(nil, errTest),
		mock.EXPECT().Close(),
	)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.ErrorIs(t, err, errTest)
	require.ErrorContains(t, err, "searching for user profile failed")
	require.Nil(t, user)
}

// Tests that the authentication fails if the user profile has no unique
// identifier.
func TestAuthenticateUserProfileMissingUniqueIdentifier(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	gomock.InOrder(
		mock.EXPECT().Dial(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().SimpleBind(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserDNSearch)).Return(newUserDNSearchResult(), nil),
		mock.EXPECT().SimpleBind(testUserDN, testPassword, false).Return(nil),
		mock.EXPECT().SimpleBind(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil),
		mock.EXPECT().Search(gomock.Cond(isUserProfileSearch)).Return(&goldap.SearchResult{
			Entries: []*goldap.Entry{
				goldap.NewEntry(testUserDN, map[string][]string{"mail": {"dobromir@example.org"}}),
			},
		}, nil),
		mock.EXPECT().Close(),
	)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.ErrorContains(t, err, "missing unique identifier attribute (entryUUID)")
	require.Nil(t, user)
}

// Tests that the user is authenticated and assigned to the read-only group
// if neither group mapping nor mandatory allow group is configured. The
// group membership must not be searched.
func TestAuthenticateWithoutGroupMapping(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	calls := expectAuthenticationUntilProfile(mock)
	calls = append(calls, mock.EXPECT().Close())
	gomock.InOrder(calls...)
	authenticator := newTestAuthenticator(newAuthenticatorTestSettings(), mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.NoError(t, err)
	require.Equal(t, &authdata.User{
		ID:                      "0000-1111-2222-3333",
		Login:                   testUserName,
		Email:                   "dobromir@example.org",
		Name:                    "Dobromir",
		Lastname:                "Pomyslowy",
		Groups:                  []authdata.UserGroupID{authdata.UserGroupIDReadOnly},
		ExternallyManagedGroups: false,
	}, user)
}

// Tests that the LDAP groups are mapped into Stork groups if the group mapping
// is enabled.
func TestAuthenticateWithGroupMapping(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	var groupRequest *goldap.SearchRequest
	calls := expectAuthenticationUntilProfile(mock)
	calls = append(calls,
		mock.EXPECT().Search(gomock.Cond(isGroupMembershipSearch)).DoAndReturn(
			func(request *goldap.SearchRequest) (*goldap.SearchResult, error) {
				groupRequest = request
				return newGroupSearchResult("stork-admins", "stork-super-admins", "unrelated"), nil
			},
		),
		mock.EXPECT().Close(),
	)
	gomock.InOrder(calls...)
	settings := newAuthenticatorTestSettings()
	settings.EnableGroupMapping = true
	authenticator := newTestAuthenticator(settings, mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, user)
	require.ElementsMatch(t, []authdata.UserGroupID{
		authdata.UserGroupIDAdmin,
		authdata.UserGroupIDSuperAdmin,
	}, user.Groups)
	require.True(t, user.ExternallyManagedGroups)
	require.NotNil(t, groupRequest)
	require.Equal(t, "(&(objectClass=groupOfNames)(member="+testUserDN+"))", groupRequest.Filter)
}

// Tests that the user has no Stork groups if the group mapping is enabled but
// the user is not a member of any mapped LDAP group.
func TestAuthenticateWithGroupMappingNoMappedGroups(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	calls := expectAuthenticationUntilProfile(mock)
	calls = append(calls,
		mock.EXPECT().Search(gomock.Cond(isGroupMembershipSearch)).Return(newGroupSearchResult("unrelated"), nil),
		mock.EXPECT().Close(),
	)
	gomock.InOrder(calls...)
	settings := newAuthenticatorTestSettings()
	settings.EnableGroupMapping = true
	authenticator := newTestAuthenticator(settings, mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, user)
	require.Empty(t, user.Groups)
	require.True(t, user.ExternallyManagedGroups)
}

// Tests that the authentication fails if the group membership search fails.
func TestAuthenticateGroupMembershipSearchError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	calls := expectAuthenticationUntilProfile(mock)
	calls = append(calls,
		mock.EXPECT().Search(gomock.Cond(isGroupMembershipSearch)).Return(nil, errTest),
		mock.EXPECT().Close(),
	)
	gomock.InOrder(calls...)
	settings := newAuthenticatorTestSettings()
	settings.EnableGroupMapping = true
	authenticator := newTestAuthenticator(settings, mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.ErrorIs(t, err, errTest)
	require.ErrorContains(t, err, "searching for group membership failed")
	require.Nil(t, user)
}

// Tests that the user is authenticated if they are a member of the mandatory
// allow group. Without the group mapping, the user stays in the read-only
// group.
func TestAuthenticateWithMandatoryAllowGroup(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	calls := expectAuthenticationUntilProfile(mock)
	calls = append(calls,
		mock.EXPECT().Search(gomock.Cond(isGroupMembershipSearch)).Return(
			newGroupSearchResult("stork-users", "stork-admins"), nil,
		),
		mock.EXPECT().Close(),
	)
	gomock.InOrder(calls...)
	settings := newAuthenticatorTestSettings()
	settings.MandatoryAllowGroup = "stork-users"
	authenticator := newTestAuthenticator(settings, mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, user)
	require.Equal(t, []authdata.UserGroupID{authdata.UserGroupIDReadOnly}, user.Groups)
	require.False(t, user.ExternallyManagedGroups)
}

// Tests that the authentication fails if the user is not a member of the
// mandatory allow group.
func TestAuthenticateWithoutMandatoryAllowGroup(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	calls := expectAuthenticationUntilProfile(mock)
	calls = append(calls,
		mock.EXPECT().Search(gomock.Cond(isGroupMembershipSearch)).Return(newGroupSearchResult("stork-admins"), nil),
		mock.EXPECT().Close(),
	)
	gomock.InOrder(calls...)
	settings := newAuthenticatorTestSettings()
	settings.MandatoryAllowGroup = "stork-users"
	authenticator := newTestAuthenticator(settings, mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.ErrorIs(t, err, ldap.ErrUnauthorized)
	require.ErrorContains(t, err, "has no mandatory group (stork-users)")
	require.Nil(t, user)
}

// Tests that the group mapping and the mandatory allow group can be used
// together.
func TestAuthenticateWithGroupMappingAndMandatoryAllowGroup(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mock := NewMockLDAPDriver(ctrl)
	calls := expectAuthenticationUntilProfile(mock)
	calls = append(calls,
		mock.EXPECT().Search(gomock.Cond(isGroupMembershipSearch)).Return(
			newGroupSearchResult("stork-users", "stork-admins"), nil,
		),
		mock.EXPECT().Close(),
	)
	gomock.InOrder(calls...)
	settings := newAuthenticatorTestSettings()
	settings.EnableGroupMapping = true
	settings.MandatoryAllowGroup = "stork-users"
	authenticator := newTestAuthenticator(settings, mock)
	userName, password := newTestCredentials()

	// Act
	user, err := authenticator.Authenticate(userName, password)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, user)
	require.Equal(t, []authdata.UserGroupID{authdata.UserGroupIDAdmin}, user.Groups)
	require.True(t, user.ExternallyManagedGroups)
}
