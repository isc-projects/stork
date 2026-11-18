package main

import (
	"bufio"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/jessevdk/go-flags"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"isc.org/stork/cli"
	"isc.org/stork/hooksutil"
	"isc.org/stork/ldap"
	"isc.org/stork/server/certs"
	dbops "isc.org/stork/server/database"
	dbmodel "isc.org/stork/server/database/model"
	storkutil "isc.org/stork/util"
)

// Random hash size in the generated password.
const passwordGenRandomLength = 24

// The CLI flags for the db-create command.
type databaseCreateSettings struct {
	cli.CommandSettings
	DatabaseSettings dbops.DatabaseCLIFlagsWithMaintenance
	Force            bool `long:"force" short:"f" description:"Recreate the database and the user if they exist" env:"STORK_TOOL_DB_FORCE"`
}

// The CLI flags for the db-init, db-up, db-down, db-reset, db-version commands.
type databaseSettings struct {
	cli.CommandSettings
	DatabaseSettings dbops.DatabaseCLIFlags
}

// The CLI flags for the db-up, db-down, and db-set-version commands.
type databaseVersionSettings struct {
	cli.CommandSettings
	DatabaseSettings dbops.DatabaseCLIFlags
	Version          string `long:"version" short:"t" description:"Target database schema version (optional)" env:"STORK_TOOL_DB_VERSION"`
}

// The CLI flags for the cert-import command.
type certificateImportSettings struct {
	cli.CommandSettings
	DatabaseSettings dbops.DatabaseCLIFlags
	Object           string `long:"object" short:"f" description:"The object to import; it can be one of 'cakey', 'cacert', 'srvkey', 'srvcert', 'srvtkn'" env:"STORK_TOOL_CERT_OBJECT" choice:"cakey" choice:"cacert" choice:"srvkey" choice:"srvcert" choice:"srvtkn"`
	File             string `long:"file" short:"i" description:"The file location from which the object should be imported" env:"STORK_TOOL_CERT_FILE"`
}

// The CLI flags for the cert-export command.
type certificateExportSettings struct {
	cli.CommandSettings
	DatabaseSettings dbops.DatabaseCLIFlags
	Object           string `long:"object" short:"f" description:"The object to dump; it can be one of 'cakey', 'cacert', 'srvkey', 'srvcert', 'srvtkn'" env:"STORK_TOOL_CERT_OBJECT" choice:"cakey" choice:"cacert" choice:"srvkey" choice:"srvcert" choice:"srvtkn"`
	File             string `long:"file" short:"o" description:"The file location where the object should be saved; if not provided, then object is printed to stdout" env:"STORK_TOOL_CERT_FILE"`
}

// The CLI flags for the hook-inspect command.
type hookInspectSettings struct {
	cli.CommandSettings
	HookPath string `long:"hook-path" short:"p" description:"The path to the hook file or directory" env:"STORK_TOOL_HOOK_PATH"`
}

// The CLI flags for the deploy-login-page-welcome command.
type loginScreenWelcomeDeploySettings struct {
	cli.CommandSettings
	File               string `long:"file" short:"i" description:"HTML source file with a custom welcome message" env:"STORK_TOOL_LOGIN_SCREEN_WELCOME_FILE"`
	RestStaticFilesDir string `long:"rest-static-files-dir" short:"d" description:"The directory with static files for the UI; if not provided the tool will try to use default locations" env:"STORK_TOOL_REST_STATIC_FILES_DIR"`
}

// The CLI flags for the undeploy-login-page-welcome command.
type loginScreenWelcomeUndeploySettings struct {
	cli.CommandSettings
	RestStaticFilesDir string `long:"rest-static-files-dir" short:"d" description:"The directory with static files for the UI; if not provided the tool will try to use default locations" env:"STORK_TOOL_REST_STATIC_FILES_DIR"`
}

// The CLI flags for the migrate-ldap-system-users command.
type migrateLDAPSystemUsersSettings struct {
	cli.CommandSettings
	DatabaseSettings dbops.DatabaseCLIFlags
	// Use the same namespace as the LDAP hook to ensure consistency in environment variable parsing.
	LDAPSettings ldap.Settings `group:"LDAP server settings" namespace:"ldap" env-namespace:"STORK_SERVER_HOOK_LDAP"`
}

// Establish connection to a database with opts from command line.
// Returns the database instance. It must be closed by caller.
func getDBConn(flags dbops.DatabaseCLIFlags) *dbops.PgDB {
	settings, err := flags.ConvertToDatabaseSettings()
	if err != nil {
		log.WithError(err).Fatal("Invalid database settings")
	}

	db, err := dbops.NewPgDBConn(settings)
	if err != nil {
		log.WithError(err).Fatal("Unexpected error")
	}

	// Theoretically, it should not happen but let's make sure in case someone
	// modifies the NewPgDB function.
	if db == nil {
		log.Fatal("Unable to create database instance")
	}
	return db
}

// Execute db-create command. It prepares new database for the Stork
// server. It also creates a user that can access this database using
// a generated or user-specified password and the pgcrypto extension.
func runDBCreate(command *databaseCreateSettings) {
	var err error

	// Prepare logging fields.
	logFields := log.Fields{
		"database_name": command.DatabaseSettings.DBName,
		"user":          command.DatabaseSettings.User,
	}

	// Check if the password has been specified explicitly. Otherwise,
	// generate the password.
	password := command.DatabaseSettings.Password
	if len(password) == 0 {
		password, err = storkutil.Base64Random(passwordGenRandomLength)
		if err != nil {
			log.WithError(err).Fatal("Failed to generate random database password")
		}
		// Only log the password if it has been generated. Otherwise, the
		// user should know the password.
		logFields["password"] = password
		command.DatabaseSettings.Password = password
	}

	// Connect to the postgres database using admin credentials.
	maintenanceSettings, err := command.DatabaseSettings.ConvertToMaintenanceDatabaseSettings()
	if err != nil {
		log.WithError(err).Fatal("Invalid database settings")
	}

	// Try to create the database and the user with access using
	// specified password.
	err = dbops.CreateDatabase(
		*maintenanceSettings,
		command.DatabaseSettings.DBName,
		command.DatabaseSettings.User,
		command.DatabaseSettings.Password,
		command.Force,
	)
	if err != nil {
		log.WithError(err).Fatal("Could not create the database and the user")
	}

	// Database setup successful.
	log.WithFields(logFields).Info("Created database and user for the server with the following credentials")
}

// Execute db-password-gen command. It generates random password that can be
// used for securing Stork database.
func runDBPasswordGen() {
	password, err := storkutil.Base64Random(passwordGenRandomLength)
	if err != nil {
		log.WithError(err).Fatal("Failed to generate random database password")
	}
	log.WithFields(log.Fields{
		"password": password,
	}).Info("Generated new database password")
}

// Execute DB migration command.
func runDBMigrate(databaseSettings dbops.DatabaseCLIFlags, command, version string) {
	// The up and down commands require special treatment. If the target version is specified
	// it must be appended to the arguments we pass to the go-pg migrations.
	var args []string
	args = append(args, command)
	if command == "up" && len(version) > 0 {
		args = append(args, version)
		log.Infof("Requested migration up to version %s", version)
	}
	if command == "down" && len(version) > 0 {
		args = append(args, version)
		log.Infof("Requested migration down to version %s", version)
	}
	if command == "set_version" {
		if version == "" {
			log.Fatal("Flag --version/-t is missing but required")
		}
		args = append(args, version)
		log.Infof("Requested setting version to %s", version)
	}

	traceSQL := databaseSettings.TraceSQL
	if traceSQL != "" {
		log.Infof("SQL queries tracing set to %s", traceSQL)
	}

	db := getDBConn(databaseSettings)

	oldVersion, newVersion, err := dbops.Migrate(db, args...)
	if err == nil && newVersion == 0 {
		// Init operation doesn't fetch the database version but it doesn't
		// change the version.
		newVersion, err = dbops.CurrentVersion(db)
		oldVersion = newVersion
	}
	_ = db.Close()
	if err != nil {
		log.WithError(err).Fatal("Failed to migrate database")
	}

	availVersion := dbops.AvailableVersion()

	switch {
	case newVersion != oldVersion:
		log.Infof("Migrated database from version %d to %d\n", oldVersion, newVersion)
	case newVersion == 0:
		log.Infof("Database schema is empty (version 0)")
	case availVersion == oldVersion:
		log.Infof("Database version is %d (up-to-date)\n", oldVersion)
	default:
		log.Infof("Database version is %d (new version %d available)\n", oldVersion, availVersion)
	}
}

// Execute cert export command.
func runCertExport(certificateSettings *certificateExportSettings) error {
	db := getDBConn(certificateSettings.DatabaseSettings)
	defer db.Close()

	return certs.ExportSecret(db, certificateSettings.Object, certificateSettings.File)
}

// Execute cert import command.
func runCertImport(certificateSettings *certificateImportSettings) error {
	db := getDBConn(certificateSettings.DatabaseSettings)
	defer db.Close()

	return certs.ImportSecret(db, certificateSettings.Object, certificateSettings.File)
}

// Inspect the hook file.
func inspectHookFile(path string, library *hooksutil.LibraryManager, err error) {
	if err != nil {
		log.
			WithField("file", path).
			Error(err)
		return
	}

	hookProgram, hookVersion, err := library.GetVersion()
	if err != nil {
		log.
			WithField("file", path).
			Error(err)
		return
	}

	log.
		WithField("file", path).
		Infof("Hook is compatible with %s@%s", hookProgram, hookVersion)
}

// Execute inspect hook command.
func runHookInspect(hookInspectSettings *hookInspectSettings) error {
	hookPath := hookInspectSettings.HookPath
	fileInfo, err := os.Stat(hookPath)
	if err != nil {
		return errors.Wrapf(err, "cannot stat the hook path: '%s'", hookPath)
	}

	walker := hooksutil.NewHookWalker()

	mode := fileInfo.Mode()
	switch {
	case mode.IsDir():
		return walker.WalkPluginLibraries(hookPath, func(path string, library *hooksutil.LibraryManager, err error) bool {
			inspectHookFile(path, library, err)
			return true
		})
	case mode.IsRegular():
		library, err := hooksutil.NewLibraryManager(hookPath)
		inspectHookFile(hookPath, library, err)
		return nil
	default:
		return errors.Errorf("unsupported file mode: '%s'", mode.String())
	}
}

// Deploy specified static file view into assets/static-page-content.
func runStaticViewDeploy(settings *loginScreenWelcomeDeploySettings, outFilename string) (err error) {
	// Basic checks on the input file.
	inFilename := settings.File
	if _, err = os.Stat(inFilename); err != nil {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			// This is a frequent error returned when user specified wrong
			// input filename. Let's handle this error to produce our own
			// error message.
			err = errors.Errorf("input file '%s' does not exist", inFilename)
			return
		default:
			// Other errors are more rare and it is overkill to handle of them.
			// Let's rely on the stat() function error message with the stack
			// trace appended.
			err = errors.WithStack(err)
			return
		}
	}
	// Get the directory where our file is to be copied.
	var outDirectory string
	outDirectory, err = getOrLocateStaticPageContentDir(settings.RestStaticFilesDir)
	if err != nil {
		return
	}
	// Create the destination path by concatenating the output directory
	// and the file name specified as the function arguments.
	outFilename = filepath.Join(outDirectory, outFilename)

	// Open the input file name for reading.
	var inFile *os.File
	inFile, err = os.Open(inFilename)
	if err != nil {
		err = errors.Wrapf(err, "failed to open input file '%s'", inFilename)
		return
	}
	defer func() {
		if closeErr := inFile.Close(); closeErr != nil && err == nil {
			err = errors.Wrapf(closeErr, "failed to close input file '%s'", inFilename)
		}
	}()
	reader := bufio.NewReader(inFile)

	// Open the output file for writing.
	var outFile *os.File
	outFile, err = os.OpenFile(outFilename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		err = errors.Wrapf(err, "failed to open output file '%s'", outFilename)
		return
	}
	defer func() {
		if closeErr := outFile.Close(); closeErr != nil && err == nil {
			err = errors.Wrapf(closeErr, "failed to close output file '%s'", outFilename)
		}
	}()
	writer := bufio.NewWriter(outFile)

	// Copy the file.
	_, err = io.Copy(writer, reader)
	if err != nil {
		err = errors.Wrapf(err, "failed to copy file '%s' to '%s'", inFilename, outFilename)
	}
	return
}

// Undeploy specified static file view from assets/static-page-content.
func runStaticViewUndeploy(settings *loginScreenWelcomeUndeploySettings, filename string) error {
	// Get the directory where our file is to be copied.
	directory, err := getOrLocateStaticPageContentDir(settings.RestStaticFilesDir)
	if err != nil {
		return err
	}
	// Get the target path by concatenating the directory and the file name
	// specified as the function argument.
	filename = path.Join(directory, filename)

	err = os.Remove(filename)
	return errors.Wrapf(err, "failed to remove file '%s'", filename)
}

// Migrates the stale system users based on the login.
func runMigrateLDAPSystemUsers(settings *migrateLDAPSystemUsersSettings, ldapDriver ldap.LDAPDriver) error {
	if settings.LDAPSettings.DialURL == "" {
		return errors.New("the LDAP server URL must be specified")
	}

	// Run the authentication flow.
	controller := ldap.NewLDAPController(settings.LDAPSettings, ldapDriver)
	// Establish connection to the LDAP server.
	if err := controller.Connect(); err != nil {
		return err
	}
	defer controller.Close()

	// Authenticate as a bind user (usually readonly).
	if err := controller.BindAsMaintenanceUser(); err != nil {
		return err
	}

	// Connect to the database
	db := getDBConn(settings.DatabaseSettings)
	defer db.Close()

	// Fetch all LDAP system users.
	limit := int64(100)
	count := int64(100)
	var users []dbmodel.SystemUser
	var err error
	successCount := 0
	failedCount := 0
	for offset := int64(0); offset < count; offset += limit {
		users, count, err = dbmodel.GetUsersByPage(
			db, offset, limit,
			&dbmodel.UsersByPageFilters{AuthenticationMethod: dbmodel.AuthenticationMethodIDLDAP},
			"", dbmodel.SortDirDesc,
		)
		if err != nil {
			return err
		}

		for _, user := range users {
			externalUser, err := controller.SearchForUserProfile(user.Login)
			if err != nil {
				log.WithError(err).Warnf("Cannot find an LDAP profile for user '%s'", user.Login)
				continue
			}

			user.ExternalID = externalUser.ID
			_, err = dbmodel.UpdateUserExternalID(db, &user)
			if err != nil {
				log.WithError(err).Warnf("Failed to update user '%s' with external ID", user.Login)
				failedCount++
				continue
			}
			successCount++
		}
	}
	log.Infof("Migration completed: %d users updated successfully, %d failed", successCount, failedCount)
	return nil
}

// Reads the location of the static files from the settings and returns
// the path to assets/static-page-content relative to this path. If the
// path is not specified it tries to locate the static-page-content path
// relative to the stork-tool binary name.
func getOrLocateStaticPageContentDir(restStaticFilesDirectory string) (string, error) {
	// Get the directory where our file is to be copied.
	directory := restStaticFilesDirectory
	if directory == "" {
		// The directory hasn't been specified. Let's try to locate that directory
		// relative to the stork-tool binary location.
		executable, err := os.Executable()
		if err != nil {
			return "", errors.New("unable to locate static files directory; please use -d option to specify its location")
		}
		// Remove the binary name and the containing directory name.
		// Append the relative location of the static files.
		directory = path.Join(path.Dir(executable), "..", "/share/stork/www/assets/static-page-content/")
		if _, err := os.Stat(directory); err != nil {
			return "", errors.New("unable to locate destination directory; please use -d option to specify the correct path")
		}
		return directory, nil
	}
	// If the directory has been specified, let's check if it exists.
	// Also, check if the subdirectory where we store assets exists.
	for i, dir := range []string{directory, path.Join(directory, "/assets/static-page-content/")} {
		if _, err := os.Stat(dir); err != nil {
			switch {
			case errors.Is(err, fs.ErrNotExist):
				return "", errors.Errorf("directory '%s' does not exist", dir)
			default:
				return "", errors.WithStack(err)
			}
		}
		if i > 0 {
			directory = dir
		}
	}
	return directory, nil
}

// Prepare CLI app with all flags and commands defined.
func newApp() *cli.App {
	nothing := struct{}{}
	parser := flags.NewParser(&nothing, flags.Default)

	parser.Name = "stork-tool"
	parser.SubcommandsOptional = true
	parser.ShortDescription = "A tool for managing Stork Server."
	parser.LongDescription = `The tool operates in four areas:

   - Certificate Management - it allows for exporting Stork Server keys, certificates,
     and tokens that are used to secure communication between the Stork Server
     and Stork Agents;

   - Database Creation - it facilitates creating a new database for the Stork Server,
     and a user that can access this database with a generated password;

   - Database Migration - it allows for performing database schema migrations,
     overwriting the db schema version and getting its current value;

   - Static Views Deployment - it allows for setting custom content in selected
     Stork views (e.g., custom welcome message on the login page).`

	app := cli.NewApp(parser)

	// Disclaimer: The previous version grouped the commands into separate
	// sections. Unfortunately, the go-flags library does not support this
	// feature.

	// Database creation commands.
	databaseCreateSettings := &databaseCreateSettings{}
	app.RegisterCommand(
		"db-create", "Create new Stork database", databaseCreateSettings,
		func() {
			runDBCreate(databaseCreateSettings)
		},
	)

	databasePasswordGenSettings := &cli.CommandSettings{}
	app.RegisterCommand(
		"db-password-gen", "Generate random Stork database password",
		databasePasswordGenSettings, runDBPasswordGen,
	)

	databaseInitSettings := &databaseSettings{}
	app.RegisterCommand(
		"db-init", "Create schema versioning table in the database",
		databaseInitSettings, func() {
			runDBMigrate(databaseInitSettings.DatabaseSettings, "init", "")
		},
	)

	databaseUpSettings := &databaseVersionSettings{}
	app.RegisterCommand(
		"db-up", "Run all available migrations or use -t to specify version",
		databaseUpSettings, func() {
			runDBMigrate(
				databaseUpSettings.DatabaseSettings,
				"up",
				databaseUpSettings.Version,
			)
		},
	)

	databaseDownSettings := &databaseVersionSettings{}
	app.RegisterCommand(
		"db-down", "Revert last migration or use -t to specify version to downgrade to",
		databaseDownSettings, func() {
			runDBMigrate(
				databaseDownSettings.DatabaseSettings,
				"down",
				databaseDownSettings.Version,
			)
		},
	)

	databaseResetSettings := &databaseSettings{}
	app.RegisterCommand(
		"db-reset", "Reset the database to the initial state",
		databaseResetSettings, func() {
			runDBMigrate(databaseResetSettings.DatabaseSettings, "reset", "")
		},
	)

	dbVersionSettings := &databaseSettings{}
	app.RegisterCommand(
		"db-version", "Get the current database schema version",
		dbVersionSettings, func() {
			runDBMigrate(dbVersionSettings.DatabaseSettings, "version", "")
		},
	)

	databaseSetVersionSettings := &databaseVersionSettings{}
	app.RegisterCommand(
		"db-set-version", "Set the database schema version",
		databaseSetVersionSettings, func() {
			runDBMigrate(
				databaseSetVersionSettings.DatabaseSettings,
				"set_version",
				databaseSetVersionSettings.Version,
			)
		},
	)

	// Certificate management commands.
	certificateExportSettings := &certificateExportSettings{}
	app.RegisterCommand(
		"cert-export", "Export Stork Server keys, certificates, and tokens",
		certificateExportSettings, func() {
			err := runCertExport(certificateExportSettings)
			if err != nil {
				log.WithError(err).Fatal("Failed to export the certificate")
			}
		},
	)

	certificateImportSettings := &certificateImportSettings{}
	app.RegisterCommand(
		"cert-import", "Import Stork Server keys, certificates, and tokens",
		certificateImportSettings, func() {
			err := runCertImport(certificateImportSettings)
			if err != nil {
				log.WithError(err).Fatal("Failed to import the certificate")
			}
		},
	)

	// Hook inspection command.
	hookInspectSettings := &hookInspectSettings{}
	app.RegisterCommand(
		"hook-inspect", "Inspect the hook file or directory",
		hookInspectSettings, func() {
			err := runHookInspect(hookInspectSettings)
			if err != nil {
				log.WithError(err).Fatal("Failed to inspect the hook")
			}
		},
	)

	// Static views deployment commands.
	loginScreenWelcomeDeploySettings := &loginScreenWelcomeDeploySettings{}
	app.RegisterCommand(
		"deploy-login-page-welcome",
		"Deploy custom welcome message on the login screen",
		loginScreenWelcomeDeploySettings, func() {
			err := runStaticViewDeploy(
				loginScreenWelcomeDeploySettings, "login-screen-welcome.html",
			)
			if err != nil {
				log.WithError(err).
					Fatal("Failed to deploy the custom welcome message")
			}
		},
	)

	loginScreenWelcomeUndeploySettings := &loginScreenWelcomeUndeploySettings{}
	app.RegisterCommand(
		"undeploy-login-page-welcome",
		"Undeploy custom welcome message on the login screen",
		loginScreenWelcomeUndeploySettings, func() {
			err := runStaticViewUndeploy(
				loginScreenWelcomeUndeploySettings, "login-screen-welcome.html",
			)
			if err != nil {
				log.WithError(err).
					Fatal("Failed to undeploy the custom welcome message")
			}
		},
	)

	// LDAP system users migration command.
	migrateLDAPSystemUsers := &migrateLDAPSystemUsersSettings{}
	app.RegisterCommand(
		"migrate-ldap-system-users", "Migrate stale LDAP system users",
		migrateLDAPSystemUsers, func() {
			err := runMigrateLDAPSystemUsers(migrateLDAPSystemUsers, ldap.NewLDAPLibraryDriver(
				migrateLDAPSystemUsers.LDAPSettings.Debug,
			))
			if err != nil {
				log.WithError(err).Fatal("Failed to migrate stale LDAP system users")
			}
		},
	)

	return app
}

// The main function of the Stork tool.
func main() {
	// Setup logging
	storkutil.SetupLogging()

	app := newApp()
	err := app.Run("tool", os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
}
