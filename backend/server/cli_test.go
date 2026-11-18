package server

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"isc.org/stork/testutil"
)

// Test that the environment variables from the environment file are loaded
// and parsed by the CLI parser.
func TestEnvironmentFileIsLoaded(t *testing.T) {
	// Arrange
	restorePoint := testutil.ClearEnvironmentVariables()
	defer restorePoint()
	sandbox := testutil.NewSandbox()
	defer sandbox.Close()

	envPath, _ := sandbox.Write("file.env", `
		STORK_DATABASE_HOST=foo
		STORK_SERVER_HOOK_DIRECTORY=bar
		STORK_REST_HOST=baz
		STORK_OIDC_ISSUER_URL=https://idp.example.org/
	`)

	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{
		"program-name",
		"--use-env-file",
		"--env-file", envPath,
	}

	// Act
	command, settings, err := ParseCLIFlags()

	// Assert
	require.NoError(t, err)
	require.NotNil(t, settings)
	require.Equal(t, RunCommand, command)

	require.Equal(t, "foo", settings.DatabaseSettings.Host)
	require.Equal(t, "bar", settings.HookDirectory)
	require.Equal(t, "baz", settings.RestAPISettings.Host)
	require.Equal(t, "https://idp.example.org/", settings.OIDCSettings.IssuerURL)
}

// Test that the error is returned if the environment file is invalid.
func TestEnvironmentFileIsInvalid(t *testing.T) {
	// Arrange
	restorePoint := testutil.ClearEnvironmentVariables()
	defer restorePoint()
	sandbox := testutil.NewSandbox()
	defer sandbox.Close()

	envPath, _ := sandbox.Write("file.env", `
		wrong entry
	`)

	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{
		"program-name",
		"--use-env-file",
		"--env-file", envPath,
	}

	// Act
	command, settings, err := ParseCLIFlags()

	// Assert
	require.Error(t, err)
	require.Nil(t, settings)
	require.Equal(t, NoneCommand, command)
}

// Test that the CLI arguments take precedence over the environment file and
// that the environment file has higher order than the environment variables.
func TestParseArgsFromMultipleSources(t *testing.T) {
	// Arrange
	// Environment variables - the lowest priority.
	restore := testutil.ClearEnvironmentVariables()
	defer restore()

	os.Setenv("STORK_DATABASE_HOST", "database-host-envvar")
	os.Setenv("STORK_REST_HOST", "rest-host-envvar")
	os.Setenv("STORK_REST_TLS_CERTIFICATE", "certificate-envvar")

	// Environment file. Takes precedence over the environment variables.
	environmentFile, _ := os.CreateTemp("", "stork-envfile-test-*")
	defer func() {
		environmentFile.Close()
		os.Remove(environmentFile.Name())
	}()
	environmentFile.WriteString("STORK_REST_HOST=rest-host-envfile\n")
	environmentFile.WriteString("STORK_REST_TLS_CERTIFICATE=certificate-envfile\n")

	// CLI arguments - the highest priority.
	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{
		"--rest-tls-certificate", "certificate-cli",
		"--use-env-file",
		"--env-file", environmentFile.Name(),
	}

	// Act
	command, settings, err := ParseCLIFlags()

	// Assert
	require.NoError(t, err)
	require.EqualValues(t, RunCommand, command)
	require.EqualValues(t, "database-host-envvar", settings.DatabaseSettings.Host)
	require.EqualValues(t, "rest-host-envfile", settings.RestAPISettings.Host)
	require.EqualValues(t, "certificate-envfile", settings.RestAPISettings.TLSCertificate)
}

// Test that the parser throws an error if the arguments are wrong.
func TestCLIParserRejectsWrongCLIArguments(t *testing.T) {
	// Arrange
	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{"stork-server", "--foo-bar-baz"}

	// Act
	command, settings, err := ParseCLIFlags()

	// Assert
	require.Error(t, err)
	require.Nil(t, settings)
	require.EqualValues(t, NoneCommand, command)
}

// Test that the error is returned if the hook directory path points to a file.
func TestCollectHookCLIFlagsForNonDirectoryPath(t *testing.T) {
	// Arrange
	sandbox := testutil.NewSandbox()
	defer sandbox.Close()
	path, _ := sandbox.Join("file.ext")
	defer testutil.CreateOsArgsRestorePoint()()

	// Act
	os.Args = []string{"stork-server", "--hook-directory", path}
	command, settings, err := ParseCLIFlags()

	// Assert
	require.ErrorContains(t, err, "hook directory path is not pointing to a directory")
	require.Nil(t, settings)
	require.Equal(t, NoneCommand, command)
}

// Test that the LDAP settings are parsed from the environment variables and
// CLI flags using the same names as the former LDAP hook.
func TestParseLDAPSettings(t *testing.T) {
	// Arrange
	restore := testutil.ClearEnvironmentVariables()
	defer restore()

	os.Setenv("STORK_SERVER_HOOK_LDAP_URL", "ldaps://ldap.example.org:636")
	os.Setenv("STORK_SERVER_HOOK_LDAP_MAP_GROUPS", "true")
	os.Setenv("STORK_SERVER_HOOK_LDAP_GROUP_ADMIN", "admins,operators")
	os.Setenv("STORK_SERVER_HOOK_LDAP_OBJECT_CLASS_USER_UNIQUE_IDENTIFIER", "objectGUID")

	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{
		"program-name",
		"--ldap.root", "dc=example,dc=com",
	}

	// Act
	command, settings, err := ParseCLIFlags()

	// Assert
	require.NoError(t, err)
	require.Equal(t, RunCommand, command)
	ldapSettings := settings.LDAPSettings
	require.Equal(t, "ldaps://ldap.example.org:636", ldapSettings.DialURL)
	require.Equal(t, "dc=example,dc=com", ldapSettings.Root)
	require.True(t, ldapSettings.EnableGroupMapping)
	require.EqualValues(t, []string{"admins", "operators"}, ldapSettings.GroupMapping.Admin)
	require.Equal(t, "objectGUID", ldapSettings.AttributeNames.UniqueIdentifier)
	// Defaults.
	require.Equal(t, "cn=admin,dc=example,dc=org", ldapSettings.BindUserDN)
}

// Test that the LDAP authentication is disabled by default.
func TestParseLDAPSettingsDefault(t *testing.T) {
	// Arrange
	restore := testutil.ClearEnvironmentVariables()
	defer restore()

	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{"program-name"}

	// Act
	_, settings, err := ParseCLIFlags()

	// Assert
	require.NoError(t, err)
	require.Empty(t, settings.LDAPSettings.DialURL)
	require.Equal(t, "entryUUID", settings.LDAPSettings.AttributeNames.UniqueIdentifier)
}
