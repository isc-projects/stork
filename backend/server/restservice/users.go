package restservice

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/go-openapi/runtime/middleware"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"isc.org/stork/hooks/server/authenticationcallouts"
	dbmodel "isc.org/stork/server/database/model"
	"isc.org/stork/server/gen/models"
	"isc.org/stork/server/gen/restapi/operations/users"
	storkutil "isc.org/stork/util"
)

// Creates new instance of the user model used by REST API from the
// user instance returned from the database.
func newRestUser(u dbmodel.SystemUser) *models.User {
	r := &models.User{
		Email:                   u.Email,
		Name:                    u.Name,
		ID:                      &u.ID,
		Lastname:                u.Lastname,
		Login:                   u.Login,
		AuthenticationMethodID:  &u.AuthenticationMethodID,
		ExternalID:              u.ExternalID,
		Groups:                  []int64{},
		ChangePassword:          u.ChangePassword,
		ExternallyManagedGroups: u.ExternallyManagedGroups,
	}

	// Append an array of groups.
	for _, g := range u.Groups {
		if g.ID > 0 {
			r.Groups = append(r.Groups, g.ID)
		}
	}

	return r
}

// Create new instance of the group model used by REST API from the
// group instance returned from the database.
func newRestGroup(g dbmodel.SystemGroup) *models.Group {
	r := &models.Group{
		ID:          &g.ID,
		Name:        &g.Name,
		Description: &g.Description,
	}

	return r
}

// The internal authentication flow based on the login and password stored in
// the database.
func (r *RestAPI) internalAuthentication(params users.CreateSessionParams) (*dbmodel.SystemUser, error) {
	user := &dbmodel.SystemUser{}
	var identifier, secret string

	if params.Credentials.Identifier != nil {
		identifier = *params.Credentials.Identifier
	}

	if strings.Contains(identifier, "@") {
		user.Email = identifier
	} else {
		user.Login = identifier
	}

	if params.Credentials.Secret != nil {
		secret = *params.Credentials.Secret
	}

	ok, err := dbmodel.Authenticate(r.DB, user, secret)
	if !ok {
		return nil, err
	}
	// Upgrade the password hash if it was created with a weaker bcrypt cost.
	// It should not block successful authentication, so only print a warning.
	if rehashErr := dbmodel.RehashPasswordIfNeeded(r.DB, user.ID, secret); rehashErr != nil {
		log.WithError(rehashErr).WithField("user", user.Identity()).Warn("Failed to upgrade the password hash")
	}
	return user, err
}

// The external authentication flow handled by the hooks. The returned flag
// indicates whether the external authenticator accepted the user credentials.
func (r *RestAPI) hookAuthentication(ctx context.Context, params users.CreateSessionParams) (*dbmodel.SystemUser, bool, error) {
	calloutUser, err := r.HookManager.Authenticate(
		ctx,
		params.HTTPRequest,
		*params.Credentials.AuthenticationMethodID,
		params.Credentials.Identifier,
		params.Credentials.Secret,
	)

	if calloutUser == nil || err != nil {
		return nil, false, errors.WithMessage(err, "cannot authenticate a user")
	}

	systemUser, err := dbmodel.AddOrUpdateExternalUser(r.DB, calloutUser, *params.Credentials.AuthenticationMethodID)
	return systemUser, true, err
}

// The LDAP authentication flow handled by core server. The returned flag
// indicates whether the LDAP server accepted the user credentials.
func (r *RestAPI) ldapAuthentication(params users.CreateSessionParams) (*dbmodel.SystemUser, bool, error) {
	if r.LDAPAuthenticator == nil || !r.LDAPAuthenticator.IsConfigured() {
		// This is a corner case that is very unlikely to happen: a request with
		// the 'ldap' authentication method ID is received while LDAP authentication
		// is not configured. It is possible if someone sends the request to the
		// CreateSession endpoint directly, or submits a login form that was loaded
		// before LDAP authentication was disabled.
		return nil, false, errors.New("cannot authenticate a user: LDAP authentication is not configured")
	}

	ldapUser, err := r.LDAPAuthenticator.Authenticate(
		params.Credentials.Identifier,
		params.Credentials.Secret,
	)

	if ldapUser == nil || err != nil {
		return nil, false, errors.WithMessage(err, "cannot authenticate a user")
	}

	systemUser, err := dbmodel.AddOrUpdateExternalUser(r.DB, ldapUser, *params.Credentials.AuthenticationMethodID)
	return systemUser, true, err
}

// Attempts to login the user to the system.
func (r *RestAPI) CreateSession(ctx context.Context, params users.CreateSessionParams) middleware.Responder {
	var systemUser *dbmodel.SystemUser
	var err error

	if params.Credentials == nil {
		log.Debug(("Cannot authenticate a user due to missing credentials"))
		return users.NewCreateSessionBadRequest()
	}

	// Extract the authentication method and normalize the value.
	var authenticationMethod string
	if params.Credentials.AuthenticationMethodID == nil || *params.Credentials.AuthenticationMethodID == "" {
		authenticationMethod = dbmodel.AuthenticationMethodIDInternal
	} else {
		authenticationMethod = *params.Credentials.AuthenticationMethodID
	}

	credentialsAccepted := false
	switch authenticationMethod {
	case dbmodel.AuthenticationMethodIDInternal:
		systemUser, err = r.internalAuthentication(params)
	case dbmodel.AuthenticationMethodIDLDAP:
		systemUser, credentialsAccepted, err = r.ldapAuthentication(params)
	default:
		// Any other authentication method is handled by the hooks. It is very
		// unlikely that anyone uses a custom authentication hook. If no hook
		// provides the requested method, the authentication fails.
		systemUser, credentialsAccepted, err = r.hookAuthentication(ctx, params)
	}

	// The safe identifier is used for logging purposes. It prevents untrusted
	// user for injecting very long or many lines into the logs by using the
	// identifier field.
	safeIdentifier := "<nil>"
	if params.Credentials.Identifier != nil {
		end := len(*params.Credentials.Identifier)
		if end > 255 {
			end = 255
		}
		safeIdentifier = (*params.Credentials.Identifier)[0:end]
		if len(*params.Credentials.Identifier) > 255 {
			safeIdentifier += "..."
		}
	}

	logFields := log.Fields{
		"method":     authenticationMethod,
		"identifier": safeIdentifier,
	}

	if systemUser == nil && err == nil {
		log.
			WithFields(logFields).
			Debug("User not found, cannot authenticate")
		return users.NewCreateSessionBadRequest()
	} else if err != nil && credentialsAccepted {
		// The external authenticator (e.g. LDAP server) accepted the authentication (i.e. user's credentials
		// were correct), but authentication process failed due to server internal error (e.g. DB integrity violation when
		// upserting external user data).
		log.
			WithFields(logFields).
			WithError(err).
			Error("Internal server error after successful external authentication, cannot authenticate a user")
		return users.NewCreateSessionInternalServerError()
	} else if err != nil {
		log.
			WithFields(logFields).
			WithError(err).
			Error("Cannot authenticate a user")
		return users.NewCreateSessionBadRequest()
	}

	err = r.SessionManager.LoginHandler(ctx, systemUser)
	if err != nil {
		log.
			WithFields(logFields).
			Error("Cannot log in a user")
		return users.NewCreateSessionBadRequest()
	}

	rspUser := newRestUser(*systemUser)
	return users.NewCreateSessionOK().WithPayload(rspUser)
}

// Attempts to retrieve the user from the session manager.
func (r *RestAPI) GetSession(ctx context.Context, params users.GetSessionParams) middleware.Responder {
	ok, user := r.SessionManager.Logged(ctx)
	if !ok {
		return users.NewGetSessionNotFound()
	}

	rspUser := newRestUser(*user)
	return users.NewGetSessionOK().WithPayload(rspUser)
}

// Attempts to logout a user from the system.
func (r *RestAPI) DeleteSession(ctx context.Context, params users.DeleteSessionParams) middleware.Responder {
	ok, user := r.SessionManager.Logged(ctx)
	if !ok {
		return users.NewDeleteSessionBadRequest()
	}

	err := r.SessionManager.LogoutHandler(ctx)
	if err != nil {
		log.WithError(err).Error("Cannot logout user")
		return users.NewDeleteSessionBadRequest()
	}

	_ = r.HookManager.Unauthenticate(ctx, user.AuthenticationMethodID)
	return users.NewDeleteSessionOK()
}

func (r *RestAPI) getUsers(offset, limit int64, filterText *string, sortField string, sortDir dbmodel.SortDirEnum) (*models.Users, error) {
	dbUsers, total, err := dbmodel.GetUsersByPage(
		r.DB, offset, limit,
		&dbmodel.UsersByPageFilters{Text: filterText},
		sortField, sortDir,
	)
	if err != nil {
		return nil, err
	}
	users := &models.Users{
		Total: total,
	}
	for _, u := range dbUsers {
		users.Items = append(users.Items, newRestUser(u))
	}
	return users, nil
}

// Get users having an account in the system.
func (r *RestAPI) GetUsers(ctx context.Context, params users.GetUsersParams) middleware.Responder {
	var start int64
	if params.Start != nil {
		start = *params.Start
	}

	var limit int64 = 10
	if params.Limit != nil {
		limit = *params.Limit
	}

	sortField := ""
	if params.SortField != nil {
		sortField = *params.SortField
	}

	sortDir := dbmodel.SortDirAny
	if params.SortDir != nil {
		sortDir = dbmodel.SortDirEnum(*params.SortDir)
	}

	usersRsp, err := r.getUsers(start, limit, params.Text, sortField, sortDir)
	if err != nil {
		log.WithFields(log.Fields{
			"start": start,
			"limit": limit,
		}).WithError(err).Error("Failed to get users from the database")

		msg := "Failed to get users from the database"
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewGetUsersDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}

	rsp := users.NewGetUsersOK().WithPayload(usersRsp)
	return rsp
}

// Returns user information by user ID.
func (r *RestAPI) GetUser(ctx context.Context, params users.GetUserParams) middleware.Responder {
	id := params.ID
	su, err := dbmodel.GetUserByID(r.DB, id)
	if err != nil {
		log.WithFields(log.Fields{
			"userID": id,
		}).WithError(err).Errorf("Failed to fetch user with ID %d from the database", id)

		msg := fmt.Sprintf("Failed to fetch user with ID %d from the database", id)
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewGetUserDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}
	if su == nil {
		msg := fmt.Sprintf("Failed to find user with ID %d in the database", id)
		log.WithField("userID", id).Error(msg)

		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewGetUserDefault(http.StatusNotFound).WithPayload(&rspErr)
		return rsp
	}

	u := newRestUser(*su)
	return users.NewGetUserOK().WithPayload(u)
}

// Creates new user account in the database.
func (r *RestAPI) CreateUser(ctx context.Context, params users.CreateUserParams) middleware.Responder {
	if params.Account == nil {
		log.Warn("Failed to create new user account: missing data")

		msg := "Failed to create new user account: missing data"
		rspErr := models.APIError{
			Message: &msg,
		}
		return users.NewCreateUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
	}
	u := params.Account.User
	p := params.Account.Password

	if u == nil || p == nil || u.Name == "" || u.Lastname == "" {
		msg := "Failed to create new user account: missing data"
		log.Warn(msg)
		rspErr := models.APIError{Message: &msg}
		return users.NewCreateUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
	} else if u.Login == "" && u.Email == "" {
		msg := "Failed to create new user account: missing identifier"
		log.Warn(msg)
		rspErr := models.APIError{Message: &msg}
		return users.NewCreateUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
	}

	// Validate the new password against the password policy.
	validationProblems := validatePassword(string(*p))
	if len(validationProblems) > 0 {
		msg := fmt.Sprintf("The password does not meet the password policy: %s", strings.Join(validationProblems, ", "))
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewCreateUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
		return rsp
	}

	su := &dbmodel.SystemUser{
		Login:          u.Login,
		Email:          u.Email,
		Lastname:       u.Lastname,
		Name:           u.Name,
		ChangePassword: u.ChangePassword,
	}

	for _, gid := range u.Groups {
		su.Groups = append(su.Groups, &dbmodel.SystemGroup{ID: gid})
	}

	con, err := dbmodel.CreateUserWithPassword(r.DB, su, string(*p))
	if err != nil {
		if con {
			log.
				WithField("user", su.Identity()).
				WithError(err).
				Info("Failed to create conflicting user account")

			msg := "User account with provided login/email already exists"
			rspErr := models.APIError{
				Message: &msg,
			}
			return users.NewCreateUserDefault(http.StatusConflict).WithPayload(&rspErr)
		}
		log.
			WithField("user", su.Identity()).
			WithError(err).
			Error("Failed to create new user account")

		msg := fmt.Sprintf("Failed to create new user account for user %s", su.Identity())
		rspErr := models.APIError{
			Message: &msg,
		}
		return users.NewCreateUserDefault(http.StatusInternalServerError).WithPayload(&rspErr)
	}

	*u.ID = su.ID
	return users.NewCreateUserOK().WithPayload(u)
}

// Updates existing user account in the database.
func (r *RestAPI) UpdateUser(ctx context.Context, params users.UpdateUserParams) middleware.Responder {
	if params.Account == nil {
		log.Warn("Failed to update user account: missing data")

		msg := "Failed to update user account: missing data"
		rspErr := models.APIError{
			Message: &msg,
		}
		return users.NewUpdateUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
	}
	u := params.Account.User
	p := params.Account.Password

	if u == nil || u.ID == nil {
		msg := "Failed to update user account: missing data"
		log.Warn(msg)
		rspErr := models.APIError{
			Message: &msg,
		}
		return users.NewUpdateUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
	} else if u.Login == "" && u.Email == "" {
		msg := "Failed to create new user account: missing identifier"
		log.Warn(msg)
		rspErr := models.APIError{Message: &msg}
		return users.NewCreateUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
	}

	password := ""
	if p != nil {
		password = string(*p)
	}
	if password != "" {
		// Validate the new password against the password policy.
		validationProblems := validatePassword(password)
		if len(validationProblems) > 0 {
			msg := fmt.Sprintf("The password does not meet the password policy: %s", strings.Join(validationProblems, ", "))
			rspErr := models.APIError{
				Message: &msg,
			}
			rsp := users.NewUpdateUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
			return rsp
		}
	}

	isInternal := u.AuthenticationMethodID == nil || *u.AuthenticationMethodID == dbmodel.AuthenticationMethodIDInternal
	if isInternal && (u.Name == "" || u.Lastname == "") {
		msg := "Failed to update user account: missing first or last name"
		log.Warn(msg)
		rspErr := models.APIError{
			Message: &msg,
		}
		return users.NewUpdateUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
	}

	su := &dbmodel.SystemUser{
		ID:             *u.ID,
		Login:          u.Login,
		Email:          u.Email,
		Lastname:       u.Lastname,
		Name:           u.Name,
		ChangePassword: u.ChangePassword,
	}

	for _, gid := range u.Groups {
		su.Groups = append(su.Groups, &dbmodel.SystemGroup{ID: gid})
	}

	con, err := dbmodel.UpdateUser(r.DB, su)
	if con {
		log.WithField("userID", *u.ID).WithError(err).Infof("Failed to update user account for user %s", su.Identity())

		msg := "User account with provided login/email already exists"
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewUpdateUserDefault(http.StatusConflict).WithPayload(&rspErr)
		return rsp
	} else if err != nil {
		log.WithFields(log.Fields{
			"userID": *u.ID,
			"login":  u.Login,
			"email":  u.Email,
		}).WithError(err).Errorf("Failed to update user account for user %s", su.Identity())

		msg := fmt.Sprintf("Failed to update user account for user %s", su.Identity())
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewUpdateUserDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}

	if password != "" {
		err = dbmodel.SetPassword(r.DB, *u.ID, password)
		if err != nil {
			log.WithFields(log.Fields{
				"userID": *u.ID,
				"login":  u.Login,
				"email":  u.Email,
			}).WithError(err).Errorf("Failed to update password for user %s", su.Identity())

			msg := fmt.Sprintf("Failed to update password for user %s", su.Identity())
			rspErr := models.APIError{
				Message: &msg,
			}
			rsp := users.NewUpdateUserDefault(http.StatusInternalServerError).WithPayload(&rspErr)
			return rsp
		}
	}

	// TODO: #1814 - Consider a case where a user's privileges were changed. For example,
	// a user was moved from the admin group to the read-only group. The session could be destroyed for that user,
	// who would be forced to authenticate again. New privileges would be applied for the new session.

	return users.NewUpdateUserOK()
}

// Deletes existing user account from the database.
func (r *RestAPI) DeleteUser(ctx context.Context, params users.DeleteUserParams) middleware.Responder {
	id := params.ID

	_, currentUser := r.SessionManager.Logged(ctx)
	if currentUser.ID == id {
		log.WithField("userID", id).Infof("Failed to delete user account for logged in user %s", currentUser.Identity())

		msg := "User account with provided login/email tries to delete itself"
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewDeleteUserDefault(http.StatusBadRequest).WithPayload(&rspErr)
		return rsp
	}

	su, err := dbmodel.GetUserByID(r.DB, id)
	if err != nil {
		log.WithField("userID", id).
			WithError(err).
			Errorf("Failed to fetch user with ID %d from the database", id)

		msg := fmt.Sprintf("Failed to fetch user with ID %d from the database", id)
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewDeleteUserDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}
	if su == nil {
		msg := fmt.Sprintf("Failed to find user with ID %d in the database", id)
		log.WithField("userID", id).Error(msg)

		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewDeleteUserDefault(http.StatusNotFound).WithPayload(&rspErr)
		return rsp
	}

	err = dbmodel.DeleteUser(r.DB, su)
	if err != nil {
		log.WithFields(log.Fields{
			"userID": id,
			"login":  su.Login,
			"email":  su.Email,
		}).WithError(err).Errorf("Failed to delete user account for user %s",
			su.Identity())

		msg := fmt.Sprintf("Failed to delete user account for user %s", su.Identity())
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewDeleteUserDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}

	err = r.SessionManager.LogoutUser(ctx, su)
	if err != nil {
		log.WithFields(log.Fields{
			"userID": id,
			"login":  su.Login,
			"email":  su.Email,
		}).WithError(err).Errorf("Failed to logout user account for user %s", su.Identity())

		msg := fmt.Sprintf("Failed to logout user account for user %s", su.Identity())
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewDeleteUserDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}

	u := newRestUser(*su)
	return users.NewDeleteUserOK().WithPayload(u)
}

// Regular expression defining valid characters in the password. It is the same
// pattern as used in the UI.
var validPasswordPattern *regexp.Regexp = regexp.MustCompile(`^[a-zA-Z0-9~` + "`" + `!@#$%^&*()_+\-=\[\]\\{}|;':",.\/<>?\s]+$`)

// Validates the password policy requirements for the new password.
// It must match the requirements defined in the UI.
// See webui/src/app/password-change-page/password-change-page.component.ts.
// Returns a list of validation error messages. If the list is empty,
// the password meets the policy requirements.
func validatePassword(password string) []string {
	var validationErrors []string

	// Check the minimum length.
	if len(password) < 12 {
		validationErrors = append(validationErrors, "password must be at least 12 characters long")
	}

	// Check the maximum length.
	if len(password) > 120 {
		validationErrors = append(validationErrors, "password must be at most 120 characters long")
	}

	// Check for allowed characters.
	if !validPasswordPattern.MatchString(password) {
		validationErrors = append(validationErrors, "password contains invalid characters")
	}

	// The password must include at least:
	// - one uppercase letter
	// - one lowercase letter
	// - one digit
	// - one special character
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, ch := range password {
		isLowerLetter := ch >= 'a' && ch <= 'z'
		isUpperLetter := ch >= 'A' && ch <= 'Z'
		isDigit := ch >= '0' && ch <= '9'
		isSpecial := !isLowerLetter && !isUpperLetter && !isDigit

		switch {
		case isLowerLetter:
			hasLower = true
		case isUpperLetter:
			hasUpper = true
		case isDigit:
			hasDigit = true
		case isSpecial:
			hasSpecial = true
		}
	}

	if !hasUpper {
		validationErrors = append(validationErrors, "password must include at least one uppercase letter")
	}
	if !hasLower {
		validationErrors = append(validationErrors, "password must include at least one lowercase letter")
	}
	if !hasDigit {
		validationErrors = append(validationErrors, "password must include at least one digit")
	}
	if !hasSpecial {
		validationErrors = append(validationErrors, "password must include at least one special character or whitespace")
	}

	return validationErrors
}

// Updates password of the given user in the database.
// It validates if the new password meets the password policy requirements.
func (r *RestAPI) UpdateUserPassword(ctx context.Context, params users.UpdateUserPasswordParams) middleware.Responder {
	id := params.ID
	passwords := params.Passwords
	if passwords == nil || passwords.Newpassword == nil || passwords.Oldpassword == nil {
		log.Warnf("Failed to update password for user ID %d: missing data", id)

		msg := "Failed to update password for user: missing data"
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewUpdateUserPasswordDefault(http.StatusBadRequest).WithPayload(&rspErr)
		return rsp
	}

	// Validate the new password against the password policy.
	validationProblems := validatePassword(string(*passwords.Newpassword))
	if len(validationProblems) > 0 {
		log.WithField("userID", id).Infof("New password does not meet the password policy")
		msg := fmt.Sprintf("New password does not meet the password policy: %s", strings.Join(validationProblems, ", "))
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewUpdateUserPasswordDefault(http.StatusBadRequest).WithPayload(&rspErr)
		return rsp
	}

	// Try to change the password for the given user id. Including old password
	// for verification and the new password which will only be set if this
	// verification is successful.
	err := dbmodel.ChangePassword(r.DB, id, string(*passwords.Oldpassword),
		string(*passwords.Newpassword))

	// Error is returned when something went wrong with the database communication
	// or something similar. The error is not returned when the current password
	// is not matching.
	if errors.Is(err, dbmodel.ErrInvalidPassword) {
		log.Infof("Specified invalid current password while trying to update existing password for user ID %d",
			id)

		rspErr := models.APIError{
			Message: storkutil.Ptr("Invalid current password specified"),
		}
		rsp := users.NewUpdateUserPasswordDefault(http.StatusBadRequest).WithPayload(&rspErr)
		return rsp
	} else if err != nil {
		log.WithError(err).Errorf("Failed to update password for user ID %d", id)
		rspErr := models.APIError{
			Message: storkutil.Ptr("Database error while trying to update user password"),
		}
		rsp := users.NewUpdateUserPasswordDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}

	su, err := dbmodel.GetUserByID(r.DB, id)
	if err != nil {
		msg := fmt.Sprintf("Failed to fetch user with ID %d from the database", id)
		log.WithFields(log.Fields{
			"userID": id,
		}).WithError(err).Error(msg)

		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewUpdateUserPasswordDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}
	if su == nil {
		msg := fmt.Sprintf("Failed to find user with ID %d in the database", id)
		log.WithField("userID", id).Error(msg)

		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewUpdateUserPasswordDefault(http.StatusNotFound).WithPayload(&rspErr)
		return rsp
	}
	err = r.SessionManager.UpdateUser(ctx, su)
	if err != nil {
		msg := "Failed to update session data"
		log.WithFields(log.Fields{
			"userID": id,
		}).WithError(err).Error(msg)

		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewUpdateUserPasswordDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}

	// Password successfully changed.
	return users.NewUpdateUserPasswordOK()
}

func (r *RestAPI) getGroups(offset, limit int64, filterText *string, sortField string, sortDir dbmodel.SortDirEnum) (*models.Groups, error) {
	dbGroups, total, err := dbmodel.GetGroupsByPage(r.DB, offset, limit, filterText, sortField, sortDir)
	if err != nil {
		return nil, err
	}

	groups := &models.Groups{
		Total: total,
	}
	for _, g := range dbGroups {
		groups.Items = append(groups.Items, newRestGroup(g))
	}
	return groups, nil
}

// Get groups defined in the system.
func (r *RestAPI) GetGroups(ctx context.Context, params users.GetGroupsParams) middleware.Responder {
	var start int64
	if params.Start != nil {
		start = *params.Start
	}

	var limit int64 = 10
	if params.Limit != nil {
		limit = *params.Limit
	}

	groups, err := r.getGroups(start, limit, params.Text, "", dbmodel.SortDirAny)
	if err != nil {
		log.WithError(err).Error("Failed to get groups from the database")

		msg := "Failed to get groups from the database"
		rspErr := models.APIError{
			Message: &msg,
		}
		rsp := users.NewGetGroupsDefault(http.StatusInternalServerError).WithPayload(&rspErr)
		return rsp
	}

	rsp := users.NewGetGroupsOK().WithPayload(groups)
	return rsp
}

// Get authentication methods supported by server. Endpoint is allowed without log in.
func (r *RestAPI) GetAuthenticationMethods(ctx context.Context, params users.GetAuthenticationMethodsParams) middleware.Responder {
	metadata := r.HookManager.GetAuthenticationMetadata()

	var methods []*models.AuthenticationMethod

	for _, meta := range metadata {
		id := meta.GetID()
		if id == dbmodel.AuthenticationMethodIDLDAP {
			// LDAP authentication is now handled by server core. Skip adding authentication metadata to methods here.
			if r.LDAPAuthenticator != nil && !r.LDAPAuthenticator.IsConfigured() {
				// This is a specific corner case; very unlikely to happen:
				// someone has their own custom authentication hook which is using "ldap" ID in the metadata.
				log.WithField("name", meta.GetName()).
					Warnf("Detected custom authentication hook which is using authentication method ID '%s'. This ID is reserved for LDAP authentication handled by the Stork server. Ignoring the hook", dbmodel.AuthenticationMethodIDLDAP)
			}
			continue
		}
		method := &models.AuthenticationMethod{
			ID:          id,
			Description: meta.GetDescription(),
			Name:        meta.GetName(),
		}

		if metaForm, ok := meta.(authenticationcallouts.AuthenticationMetadataForm); ok {
			method.FormLabelIdentifier = metaForm.GetIdentifierFormLabel()
			method.FormLabelSecret = metaForm.GetSecretFormLabel()
		}

		methods = append(methods, method)
	}

	if r.LDAPAuthenticator != nil && r.LDAPAuthenticator.IsConfigured() {
		meta := r.LDAPAuthenticator.GetMetadata()
		method := &models.AuthenticationMethod{
			ID:                  meta.GetID(),
			Description:         meta.GetDescription(),
			Name:                meta.GetName(),
			FormLabelIdentifier: meta.GetIdentifierFormLabel(),
			FormLabelSecret:     meta.GetSecretFormLabel(),
		}
		methods = append(methods, method)
	}

	methods = append(methods, &models.AuthenticationMethod{
		ID:                  "internal",
		Name:                "Internal",
		Description:         "Internal Stork authentication based on credentials from the internal database",
		FormLabelIdentifier: "Username/Email",
		FormLabelSecret:     "Password",
	})

	if r.OIDCControl != nil && r.OIDCControl.IsConfigured() {
		meta := r.OIDCControl.GetMetadata()
		method := &models.AuthenticationMethod{
			ID:          meta.GetID(),
			Description: meta.GetDescription(),
			Name:        meta.GetName(),
		}
		methods = append(methods, method)
	}

	return users.NewGetAuthenticationMethodsOK().WithPayload(&models.AuthenticationMethods{
		Items: methods,
		Total: int64(len(methods)),
	})
}
