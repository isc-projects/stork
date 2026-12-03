package dbmodel

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-pg/pg/v10"
	"github.com/go-pg/pg/v10/orm"
	pkgerrors "github.com/pkg/errors"
	"isc.org/stork/server/authdata"
	dbops "isc.org/stork/server/database"
)

// Registers M:N SQL relations defined in this file.
func init() {
	orm.RegisterTable((*SystemUserToGroup)(nil))
}

// Represents the invalid password error.
var ErrInvalidPassword = errors.New("invalid password")

// The authentication method ID of the internal authentication method (email
// and password stored in the database).
const AuthenticationMethodIDInternal string = "internal"

// The authentication method ID of the LDAP authentication method handled by
// the server core.
const AuthenticationMethodIDLDAP = authdata.AuthenticationMethodIDLDAP

// Represents a user held in system_user table in the database.
type SystemUser struct {
	ID                      int64
	Login                   string
	Email                   string
	Lastname                string
	Name                    string
	AuthenticationMethodID  string `pg:"auth_method"`
	ExternalID              string
	ChangePassword          bool `pg:",use_zero"`
	ExternallyManagedGroups bool `pg:",use_zero"`

	Groups []*SystemGroup `pg:"many2many:system_user_to_group,fk:user_id,join_fk:group_id"`
}

// Represents a user password entry in system_user_password table in the database.
type SystemUserPassword struct {
	ID       int64  `pg:",pk,notnull"`
	Password string `pg:"password_hash"`
}

// Represents an association table between the system user and group tables.
type SystemUserToGroup struct {
	UserID  int64 `pg:",pk,notnull,on_delete:CASCADE"`
	GroupID int64 `pg:",pk,notnull,on_delete:CASCADE"`
}

// Returns user's identity for logging purposes. It includes login, email or both.
func (user *SystemUser) Identity() string {
	// Include login, if present.
	var s string
	if len(user.Login) > 0 {
		s = fmt.Sprintf("login=%s", user.Login)
	}

	// Include email if present.
	if len(user.Email) > 0 {
		if len(s) > 0 {
			s += " "
		}
		s += fmt.Sprintf("email=%s", user.Email)
	}

	// Neither login nor email set.
	if len(s) == 0 {
		s = "unknown"
	}

	return s
}

// Creates associations of the user with its groups.
func createUserGroups(dbi dbops.DBI, user *SystemUser) (err error) {
	var associations []SystemUserToGroup

	if len(user.Groups) > 0 {
		for _, g := range user.Groups {
			if g.ID == 0 {
				return pkgerrors.Errorf("the zero (0) group ID is not allowed")
			}

			associations = append(associations, SystemUserToGroup{
				UserID:  user.ID,
				GroupID: g.ID,
			})
		}

		_, err = dbi.Model(&associations).OnConflict("DO NOTHING").Insert()
	}

	return err
}

// Creates new user in the database. The returned conflict value indicates if
// the created user information is in conflict with some existing user in the
// database, e.g. duplicated login or email.
func CreateUser(db *pg.DB, user *SystemUser) (conflict bool, err error) {
	err = db.RunInTransaction(context.Background(), func(tx *pg.Tx) error {
		conflict, err = createUser(tx, user)
		return err
	})
	return
}

// Creates new user in the database with a given password. The returned
// conflict value indicates if the created user information is in conflict
// with some existing user in the database, e.g. duplicated login or email.
func CreateUserWithPassword(db *pg.DB, user *SystemUser, password string) (conflict bool, err error) {
	err = db.RunInTransaction(context.Background(), func(tx *pg.Tx) error {
		conflict, err = createUser(tx, user)
		if err != nil {
			return err
		}

		password := &SystemUserPassword{
			ID:       user.ID,
			Password: password,
		}

		_, err := tx.Model(password).Insert()
		return pkgerrors.Wrapf(err, "unable to insert a password for the created user %s", user.Identity())
	})
	return
}

// Internal function to create a user inside transaction. The returned
// conflict value indicates if the created user information is in conflict
// with some existing user in the database, e.g. duplicated login or email.
func createUser(dbi dbops.DBI, user *SystemUser) (conflict bool, err error) {
	if err != nil {
		err = pkgerrors.Wrapf(err, "unable to begin transaction while trying to create user %s", user.Identity())
		return false, err
	}

	_, err = dbi.Model(user).Insert()

	// If insert was successful, create associations of the user with groups.
	if err == nil {
		err = createUserGroups(dbi, user)
	}

	if err != nil {
		var pgError pg.Error
		if errors.As(err, &pgError) {
			conflict = pgError.IntegrityViolation()
		}

		err = pkgerrors.Wrapf(err, "database operation error while trying to create user %s", user.Identity())
	}

	return conflict, err
}

// Updates user information in the database. The returned conflict value indicates
// if the updated data is in conflict with some other user information or the
// updated user doesn't exist.
func UpdateUser(db *pg.DB, user *SystemUser) (conflict bool, err error) {
	tx, err := db.Begin()
	if err != nil {
		err = pkgerrors.Wrapf(err, "unable to begin transaction while trying to update user %s", user.Identity())
		return false, err
	}
	defer dbops.RollbackOnError(tx, &err)

	result, err := db.
		Model(user).
		ExcludeColumn("auth_method").
		ExcludeColumn("external_id").
		WherePK().
		Update()
	if err == nil {
		if result.RowsAffected() <= 0 {
			conflict = true
			err = pkgerrors.Wrapf(ErrNotExists, "user with ID %s does not exist", user.Identity())
			return
		}
		// Delete existing associations of the user with groups.
		_, err = db.Model(&SystemUserToGroup{}).Where("user_id = ?", user.ID).Delete()
	}

	// Recreate the groups based on the new groups list.
	if err == nil {
		err = createUserGroups(db, user)
	}

	if err != nil {
		var pgError pg.Error
		if errors.As(err, &pgError) {
			conflict = pgError.IntegrityViolation()
		}
		err = pkgerrors.Wrapf(err, "database operation error while trying to update user %s", user.Identity())
	}

	if err == nil {
		err = tx.Commit()
	}

	return conflict, err
}

// Updates only the external ID of the user in the database. The returned
// conflict value indicates if the updated data is in conflict with some other
// user information or the updated user doesn't exist.
func UpdateUserExternalID(db *pg.DB, user *SystemUser) (conflict bool, err error) {
	result, err := db.
		Model(user).
		Column("external_id").
		WherePK().
		Update()
	if err == nil {
		if result.RowsAffected() <= 0 {
			conflict = true
			err = pkgerrors.Wrapf(ErrNotExists, "user with ID %s does not exist", user.Identity())
			return
		}
	}

	if err != nil {
		var pgError pg.Error
		if errors.As(err, &pgError) {
			conflict = pgError.IntegrityViolation()
		}
		err = pkgerrors.Wrapf(err, "database operation error while trying to update external ID for user %s", user.Identity())
	}

	return conflict, err
}

// Deletes existing user from the database. The returned error value indicates if
// the deleted user information does not match any existing user in the
// database.
func DeleteUser(db *pg.DB, user *SystemUser) (err error) {
	result, err := db.Model(user).WherePK().Delete()
	if err != nil {
		err = pkgerrors.Wrapf(err, "database operation error while trying to delete user %s", user.Identity())
	} else if result.RowsAffected() <= 0 {
		err = pkgerrors.Wrapf(ErrNotExists, "user with ID %s does not exist", user.Identity())
	}

	return err
}

// Sets new password for the given user id.
func SetPassword(db *pg.DB, id int64, password string) (err error) {
	userPassword := SystemUserPassword{
		ID:       id,
		Password: password,
	}

	result, err := db.Model(&userPassword).Column("password_hash").WherePK().Update()
	if err != nil {
		err = pkgerrors.Wrapf(err, "database operation error while trying to set new password for user ID %d",
			id)
	} else if result.RowsAffected() == 0 {
		err = pkgerrors.Wrapf(ErrNotExists, "failed to update password for non-existent user with ID %d", id)
	}

	return err
}

// Checks if the old password matches the one in the database and modifies
// it to the new password if it does.
func ChangePassword(db *pg.DB, id int64, oldPassword, newPassword string) error {
	password := SystemUserPassword{
		ID: id,
	}

	err := db.RunInTransaction(context.Background(), func(tx *pg.Tx) error {
		ok, err := db.Model(&password).
			Where("password_hash = crypt(?, password_hash) AND (id = ?)",
				oldPassword, id).Exists()
		if err != nil {
			err = pkgerrors.Wrap(err, "database operation error while verifying the password")
			return err
		} else if !ok {
			err = pkgerrors.Wrap(ErrInvalidPassword, "the old password does not match the one in the database")
			return err
		}

		err = SetPassword(db, id, newPassword)
		if err != nil {
			err = pkgerrors.WithMessage(err, "database operation error while trying to change password")
			return err
		}

		// Reset the change password flag.
		_, err = db.Model(&SystemUser{ID: id}).
			Set("change_password = FALSE").
			WherePK().
			Where("change_password = TRUE").
			Update()
		if err != nil {
			err = pkgerrors.Wrapf(err, "database operation error while resetting the change password flag")
			return err
		}

		return nil
	})
	if err != nil {
		err = pkgerrors.WithMessagef(err, "unable to change the password for user with ID %d", id)
		return err
	}
	return nil
}

// Finds the user in the database by login or email and verifies that the provided password
// is correct.
func Authenticate(db *pg.DB, user *SystemUser, password string) (bool, error) {
	// Using authentication technique described here: https://www.postgresql.org/docs/8.3/pgcrypto.html
	err := db.Model(user).Relation("Groups").
		Join("RIGHT JOIN system_user_password").JoinOn("\"system_user\".id = system_user_password.id").
		Where("password_hash = crypt(?, password_hash) AND (login = ? OR email = ?)",
			password, user.Login, user.Email).First()
	if err != nil {
		// Failing to find an entry is not really an error. It merely means that the
		// authentication failed, so return false in this case.
		if errors.Is(err, pg.ErrNoRows) {
			return false, nil
		}
		// Other types of errors have to be logged properly.
		err = pkgerrors.Wrap(err, "database operation error while trying to authenticate user")
		return false, err
	}

	return true, err
}

// Prefix of the password hashes created with the current bcrypt cost. It must
// be updated together with the cost used in the system_user_hash_password()
// database function (see migration 81).
const currentPasswordHashPrefix = "$2a$12$"

// Rehashes the user's password if it was hashed with a different bcrypt cost
// than the current one. It does nothing if the password is already hashed with
// the current cost.
func RehashPasswordIfNeeded(db pg.DBI, id int64, password string) error {
	_, err := db.Model(&SystemUserPassword{ID: id}).
		Set("password_hash = ?", password).
		WherePK().
		Where("password_hash NOT LIKE ?", currentPasswordHashPrefix+"%").
		Update()
	if err != nil {
		return pkgerrors.Wrapf(err, "database operation error while trying to rehash the password for user ID %d", id)
	}
	return nil
}

// Container for values filtering users fetched by page.
type UsersByPageFilters struct {
	Text *string
	// If the authentication method is not empty, only users with the specified
	// authentication method are returned.
	AuthenticationMethod string
}

// Fetches a collection of users from the database. The offset and
// limit specify the beginning of the page and the maximum size of the
// page. If these values are set to 0, all users are returned. Limit
// has to be greater then 0, otherwise error is returned. sortField
// allows indicating sort column in database and sortDir allows
// selection the order of sorting.
// Accepts optional filters to select only users matching the specified
// criteria.
// If sortField is empty then id is used for sorting.  in SortDirAny is used
// then ASC order is used.
func GetUsersByPage(db *dbops.PgDB, offset, limit int64, filters *UsersByPageFilters, sortField string, sortDir SortDirEnum) ([]SystemUser, int64, error) {
	if limit == 0 {
		return nil, 0, pkgerrors.New("limit should be greater than 0")
	}

	var users []SystemUser
	q := db.Model(&users).Relation("Groups")

	if filters != nil && filters.Text != nil {
		text := "%" + *filters.Text + "%"
		q = q.WhereGroup(func(qq *orm.Query) (*orm.Query, error) {
			qq = qq.WhereOr("login ILIKE ?", text)
			qq = qq.WhereOr("email ILIKE ?", text)
			qq = qq.WhereOr("lastname ILIKE ?", text)
			qq = qq.WhereOr("name ILIKE ?", text)
			return qq, nil
		})
	}

	if filters != nil && filters.AuthenticationMethod != "" {
		q = q.Where("auth_method = ?", filters.AuthenticationMethod)
	}

	// prepare sorting expression, offset and limit
	ordExpr, _ := prepareOrderAndDistinctExpr("system_user", sortField, sortDir, nil)
	q = q.OrderExpr(ordExpr)
	q = q.Offset(int(offset))
	q = q.Limit(int(limit))

	total, err := q.SelectAndCount()
	if err != nil {
		if errors.Is(err, pg.ErrNoRows) {
			return []SystemUser{}, 0, nil
		}
		err = pkgerrors.Wrapf(err, "problem fetching a list of users from the database")
	}

	return users, int64(total), err
}

// Fetches a user with a given id from the database. If the user does not exist
// the nil value is returned. The user is returned along with the list of groups
// it belongs to.
func GetUserByID(db *dbops.PgDB, id int64) (*SystemUser, error) {
	user := &SystemUser{}
	err := db.Model(user).Relation("Groups").Where("id = ?", id).First()
	if errors.Is(err, pg.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, pkgerrors.Wrapf(err, "problem fetching user %d from the database", id)
	}
	return user, err
}

// Fetches the internal database ID of the user using the authentication method
// and the external user ID. Returns zero and no error if the user doesn't
// exist.
func GetUserByExternalID(db *dbops.PgDB, authenticationMethodID, externalID string) (*SystemUser, error) {
	user := &SystemUser{}
	err := db.Model(user).
		Relation("Groups").
		Column("id").
		Where("auth_method = ?", authenticationMethodID).
		Where("external_id = ?", externalID).
		Select()
	if errors.Is(err, pg.ErrNoRows) {
		return nil, nil
	}
	err = pkgerrors.Wrapf(
		err,
		"problem fetching profile of the user authorized by %s with %s ID",
		authenticationMethodID,
		externalID,
	)
	return user, err
}

// Associates a user with a group. Currently only insertion by group id is supported.
func (user *SystemUser) AddToGroupByID(db *dbops.PgDB, group *SystemGroup) (added bool, err error) {
	if group.ID > 0 {
		res, err := db.Model(&SystemUserToGroup{
			UserID:  user.ID,
			GroupID: group.ID,
		}).OnConflict("DO NOTHING").Insert()

		return res.RowsAffected() > 0, err
	}
	err = pkgerrors.Errorf("unable to add user to an unknown group")
	return false, err
}

// Checks if the user is in the specified group. The group is matched by
// name and/or by id.
func (user *SystemUser) InGroup(group *SystemGroup) bool {
	for _, g := range user.Groups {
		if (g.ID > 0 && g.ID == group.ID) || (len(g.Name) > 0 && g.Name == group.Name) {
			return true
		}
	}
	return false
}

// Creates or updates existing system user which was authenticated via
// external authenticator (LDAP, OIDC, etc.) inside transaction.
// Returns created or updated system user along with the list of groups
// the user belongs to. In case of any error, nil user and the error are returned.
func AddOrUpdateExternalUser(db *dbops.PgDB, externalUser *authdata.User, methodID string) (*SystemUser, error) {
	groupIDMapping := map[authdata.UserGroupID]int64{
		authdata.UserGroupIDSuperAdmin: SuperAdminGroupID,
		authdata.UserGroupIDAdmin:      AdminGroupID,
		authdata.UserGroupIDReadOnly:   ReadOnlyGroupID,
	}

	var externalGroups []*SystemGroup
	for _, g := range externalUser.Groups {
		systemGroupID, ok := groupIDMapping[g]
		if !ok {
			continue
		}

		externalGroups = append(externalGroups, &SystemGroup{
			ID: systemGroupID,
		})
	}

	tx, err := db.Begin()
	if err != nil {
		err = pkgerrors.Wrapf(err, "unable to begin transaction while trying to add or update external user with ID '%s'", externalUser.ID)
		return nil, err
	}
	defer dbops.RollbackOnError(tx, &err)

	systemUser := &SystemUser{
		Login:                   externalUser.Login,
		Email:                   externalUser.Email,
		Lastname:                externalUser.Lastname,
		Name:                    externalUser.Name,
		AuthenticationMethodID:  methodID,
		ExternalID:              externalUser.ID,
		ChangePassword:          false,
		ExternallyManagedGroups: externalUser.ExternallyManagedGroups,
	}
	login := (*string)(nil)
	email := (*string)(nil)
	if len(externalUser.Login) > 0 {
		login = &externalUser.Login
	}
	if len(externalUser.Email) > 0 {
		email = &externalUser.Email
	}
	_, err = db.Model(systemUser).OnConflict("(auth_method, external_id) DO UPDATE").
		Set("login = ?", login).
		Set("email = ?", email).
		Set("name = ?", externalUser.Name).
		Set("lastname = ?", externalUser.Lastname).
		Set("externally_managed_groups = ?", externalUser.ExternallyManagedGroups).
		Set("change_password = ?", false).Insert()
	if err != nil {
		var pgError pg.Error
		if errors.As(err, &pgError) {
			// In case a unique constraint on user's login or email is violated,
			// wrap the err message with more details so it can be better understood by Stork admins.
			if constraint := pgError.Field('n'); constraint == "system_user_login_unique_idx" || constraint == "system_user_email_unique_idx" {
				err = pkgerrors.WithMessagef(err, "conflicting data in the database for external user with login '%s' and email '%s'", externalUser.Login, externalUser.Email)
			}
		}
		err = pkgerrors.Wrapf(err, "database operation error while trying to add or update external user with ID '%s'", externalUser.ID)
		return nil, err
	}

	if externalUser.ExternallyManagedGroups {
		// External authenticator is managing group associations for the user,
		// so they should be recreated at every authentication.
		// Delete existing associations of the user with groups.
		_, err = db.Model(&SystemUserToGroup{}).Where("user_id = ?", systemUser.ID).Delete()
		if err == nil {
			// Recreate the groups based on the new groups list.
			systemUser.Groups = externalGroups
			err = createUserGroups(db, systemUser)
		}
	} else {
		// User is authenticated externally and group associations for the user
		// may be managed by any Stork super-admin.
		// Check existing associations in the database.
		var associations []SystemUserToGroup
		err = db.Model(&associations).Column("group_id").Where("user_id = ?", systemUser.ID).Select()
		if err == nil {
			if len(associations) > 0 {
				// Associations to groups already exist in DB for the user, so assign those dbGroups to returned system user.
				var dbGroups []*SystemGroup
				for _, g := range associations {
					dbGroups = append(dbGroups, &SystemGroup{
						ID: g.GroupID,
					})
				}
				systemUser.Groups = dbGroups
			} else {
				// There is no association yet, so the user was just created. Insert group associations.
				systemUser.Groups = externalGroups
				err = createUserGroups(db, systemUser)
			}
		}
	}
	if err != nil {
		err = pkgerrors.Wrapf(err, "database operation error while trying to add or update group associations for external user with ID '%s'", externalUser.ID)
		return nil, err
	}
	err = tx.Commit()
	if err != nil {
		err = pkgerrors.Wrapf(err, "unable to commit transaction while trying to add or update external user with ID '%s'", externalUser.ID)
		return nil, err
	}
	return systemUser, err
}
