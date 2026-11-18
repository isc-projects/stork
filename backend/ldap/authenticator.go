package ldap

import (
	"fmt"
	"io"

	"github.com/pkg/errors"
	"isc.org/stork/server/authdata"
)

// Errors.
var (
	errValidation   = errors.New("LDAP validation error")
	errUnauthorized = errors.New("LDAP unauthorized error")
)

// Authenticates users with credentials stored in the LDAP server. It fetches
// the user profile and maps the LDAP groups into Stork groups.
type Authenticator struct {
	settings Settings
	metadata Metadata
}

// Constructs new LDAP Authenticator.
func NewAuthenticator(settings Settings) *Authenticator {
	return &Authenticator{
		settings: settings,
	}
}

// Called to perform authentication. It accepts credentials provided in the login form. Returns a user
// metadata or error if an authentication failed.
func (a *Authenticator) Authenticate(userName *string, password *string) (*authdata.User, error) {
	// Validate the input data.
	if userName == nil {
		return nil, fmt.Errorf("you must provide the username: %w", errValidation)
	}
	if password == nil {
		return nil, fmt.Errorf("you must provide the password: %w", errValidation)
	}

	// Run the authentication flow.
	controller := NewLDAPController(a.settings, NewLDAPLibraryDriver(
		a.settings.Debug,
	))
	// Establish connection to the LDAP server.
	if err := controller.Connect(); err != nil {
		return nil, err
	}
	defer controller.Close()

	// Authenticate as a bind user (usually readonly).
	if err := controller.BindAsMaintenanceUser(); err != nil {
		return nil, err
	}

	// Fetch the user DN (distinguished name).
	userDN, err := controller.SearchForUserDN(*userName)
	if err != nil {
		return nil, err
	}

	// Verify a user password. Just try to bind to the user.
	if err = controller.BindAsUser(userDN, *password); err != nil {
		return nil, err
	}

	// Re-bind to the bind user.
	if err = controller.BindAsMaintenanceUser(); err != nil {
		return nil, err
	}

	// Fetch the user profile from LDAP.
	userProfile, err := controller.SearchForUserProfile(*userName)
	if err != nil {
		return nil, err
	}

	// Assign the user to read-only group by default.
	userProfile.Groups = []authdata.UserGroupID{
		authdata.UserGroupIDReadOnly,
	}

	if a.settings.MandatoryAllowGroup != "" || a.settings.EnableGroupMapping {
		mappedGroups, hasAllowGroup, err := controller.SearchForUserGroupMembership(userDN)
		if err != nil {
			return nil, err
		}

		if a.settings.EnableGroupMapping {
			userProfile.Groups = mappedGroups
			userProfile.ExternallyManagedGroups = true
		}

		// Verify allow group.
		if a.settings.MandatoryAllowGroup != "" && !hasAllowGroup {
			return nil, fmt.Errorf("user (%s) has no mandatory group (%s): %w",
				userDN, a.settings.MandatoryAllowGroup, errUnauthorized)
		}
	}

	return userProfile, nil
}

// Returns the LDAP authentication method metadata.
func (a *Authenticator) GetMetadata() authdata.AuthenticationMetadata {
	return &a.metadata
}

// Returns true if the LDAP authentication is configured.
// It is considered configured when the LDAP server URL is configured.
func (a *Authenticator) IsConfigured() bool {
	return a.settings.DialURL != ""
}

// Authentication method Metadata.
type Metadata struct{}

// GetIdentifierFormLabel implements [authdata.AuthenticationMetadataForm].
func (m *Metadata) GetIdentifierFormLabel() string {
	return "Username"
}

// GetSecretFormLabel implements [authdata.AuthenticationMetadataForm].
func (m *Metadata) GetSecretFormLabel() string {
	return "Password"
}

// GetDescription implements [authdata.AuthenticationMetadata].
func (m *Metadata) GetDescription() string {
	return "Lightweight Directory Access Protocol service provides a central place to store usernames and passwords."
}

// GetID implements [authdata.AuthenticationMetadata].
func (m *Metadata) GetID() string {
	return "ldap"
}

// GetIcon implements [authdata.AuthenticationMetadata].
func (m *Metadata) GetIcon() (io.ReadCloser, error) {
	// While LDAP auth method is implemented in server core code, we don't need to provide
	// the icon using AuthenticationMetadata interface.
	return nil, errors.New("no icon provided by LDAP auth method implemented in server core")
}

// GetName implements [authdata.AuthenticationMetadata].
func (m *Metadata) GetName() string {
	return "LDAP"
}

var (
	_ authdata.AuthenticationMetadata     = (*Metadata)(nil)
	_ authdata.AuthenticationMetadataForm = (*Metadata)(nil)
)
