package dbsession

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	dbmodel "isc.org/stork/server/database/model"
	dbtest "isc.org/stork/server/database/test"
)

// Attempts to find a cookie in the HTTP response.
func getCookie(response *http.Response, name string) (bool, string) {
	for _, c := range response.Cookies() {
		if c.Name == name {
			return true, c.Value
		}
	}

	// Cookie not found.
	return false, ""
}

// Tests that new session is created via the middleware.
func TestMiddlewareNewSession(t *testing.T) {
	// Reset database schema.
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	mgr, err := NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer mgr.Close()

	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://example.com/foo", nil)
	w := httptest.NewRecorder()

	// Create user to be logged to the system.
	user := &dbmodel.SystemUser{
		ID:                     1,
		Login:                  "johnw",
		Email:                  "johnw@example.org",
		Lastname:               "White",
		Name:                   "John C",
		AuthenticationMethodID: dbmodel.AuthenticationMethodIDInternal,
		ChangePassword:         true,
		ExternalID:             "externalID",

		Groups: []*dbmodel.SystemGroup{
			{
				ID:   5,
				Name: "abc",
			},
			{
				ID:   25,
				Name: "def",
			},
		},
	}

	// Run the middleware.
	handler := func(w http.ResponseWriter, r *http.Request) {
		// Simulate user login to the system.
		err := mgr.LoginHandler(r.Context(), user)
		require.NoError(t, err)

		// Check that the user has been logged
		logged, userSession := mgr.Logged(r.Context())

		// ... and that user data was stored in the session.
		require.True(t, logged)
		require.NotNil(t, userSession)
		require.Equal(t, user.ID, userSession.ID)
		require.Equal(t, user.Login, userSession.Login)
		require.Equal(t, user.Email, userSession.Email)
		require.Equal(t, user.Lastname, userSession.Lastname)
		require.Equal(t, user.Name, userSession.Name)
		require.Equal(t, user.AuthenticationMethodID, userSession.AuthenticationMethodID)
		require.Equal(t, user.ChangePassword, userSession.ChangePassword)
		require.Equal(t, user.ExternalID, userSession.ExternalID)

		require.Len(t, userSession.Groups, 2)
		require.True(t, userSession.InGroup(&dbmodel.SystemGroup{ID: 5}))
		require.True(t, userSession.InGroup(&dbmodel.SystemGroup{ID: 25}))
	}

	middlewareFunc := mgr.SessionMiddleware(http.HandlerFunc(handler))
	middlewareFunc.ServeHTTP(w, req)
	resp := w.Result()
	defer resp.Body.Close()
	require.Equal(t, resp.StatusCode, 200)

	// Check that the session cookie was set in the response.
	hasCookie, value := getCookie(resp, "session")
	require.True(t, hasCookie)

	// Check that the session token was stored in the database.
	require.True(t, mgr.HasToken(value))
}

func TestLoad(t *testing.T) {
	// Reset database schema.
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	mgr, err := NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer mgr.Close()

	ctx := context.Background()

	_, err = mgr.Load(ctx, "")
	require.NoError(t, err)
}

func TestLogOutUser(t *testing.T) {
	// Reset database schema.
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create session manager.
	mgr, err := NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer mgr.Close()

	ctx := context.Background()

	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://example.com/foo", nil)
	w := httptest.NewRecorder()

	// Create user to be logged to the system.
	user := &dbmodel.SystemUser{
		ID:       1,
		Login:    "johnw",
		Email:    "johnw@example.org",
		Lastname: "White",
		Name:     "John C",

		Groups: []*dbmodel.SystemGroup{
			{
				ID:   5,
				Name: "abc",
			},
			{
				ID:   25,
				Name: "def",
			},
		},
	}

	// Flag which indicates if login should be performed on the response handler.
	performLogin := true

	// Run the middleware.
	handler := func(w http.ResponseWriter, r *http.Request) {
		if performLogin {
			// Simulate user login to the system.
			err := mgr.LoginHandler(r.Context(), user)
			require.NoError(t, err)

			// Check that the user has been logged
			logged, userSession := mgr.Logged(r.Context())

			// ... and that user data was stored in the session.
			require.True(t, logged)
			require.NotNil(t, userSession)
			require.Equal(t, user.ID, userSession.ID)
			require.Equal(t, user.Login, userSession.Login)
			require.Equal(t, user.Email, userSession.Email)
			require.Equal(t, user.Lastname, userSession.Lastname)
			require.Equal(t, user.Name, userSession.Name)

			require.Len(t, userSession.Groups, 2)
			require.True(t, userSession.InGroup(&dbmodel.SystemGroup{ID: 5}))
			require.True(t, userSession.InGroup(&dbmodel.SystemGroup{ID: 25}))
		}

		// Store the context so that it can be checked after the session is
		// stored in the database.
		ctx = r.Context()
	}

	middlewareFunc := mgr.SessionMiddleware(http.HandlerFunc(handler))
	middlewareFunc.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, resp.StatusCode, 200)

	// The context has proper data in sync with the data in the database.
	// The user should have a valid session.
	logged, su := mgr.Logged(ctx)
	require.True(t, logged)
	require.Equal(t, user.ID, su.ID)

	// The LogoutUser will remove the session from the database, but it won't
	// update the data in the context used by the function call.
	// Usually the function is called using the context of the administrator which
	// is deleting a user and the updated context is the context of the user
	// being deleted. To get the right context, the context needs to be retrieved
	// from the handler once again.
	err = mgr.LogoutUser(ctx, user)
	require.NoError(t, err)

	// Update the flag so calling the handler will only retrieve the updated
	// context.
	performLogin = false

	// Perform the request and retrieve the updated context.
	middlewareFunc.ServeHTTP(w, req)
	resp = w.Result()
	resp.Body.Close()
	require.Equal(t, resp.StatusCode, 200)

	// The context has proper data in sync with the data in the database.
	// The user should not have a valid session.
	logged, _ = mgr.Logged(ctx)
	require.False(t, logged)
}

// Test user logout case when the session manager was created with the
// callback function invoked when user session ends.
func TestLogOutUserWithEndSessionCallback(t *testing.T) {
	// Reset database schema.
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// The callback function should set appropriate token value.
	var capturedToken string
	endSessionCallback := func(token string) {
		capturedToken = token
	}

	// Create session manager.
	mgr, err := NewSessionMgr(db, false, endSessionCallback)
	require.NoError(t, err)
	defer mgr.Close()

	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://example.com/foo", nil)
	w := httptest.NewRecorder()

	// Create user to be logged to the system.
	user := &dbmodel.SystemUser{
		ID:       1,
		Login:    "johnw",
		Email:    "johnw@example.org",
		Lastname: "White",
		Name:     "John C",

		Groups: []*dbmodel.SystemGroup{},
	}

	// Run the middleware.
	var ctx context.Context
	handler := func(w http.ResponseWriter, r *http.Request) {
		// Simulate user login to the system.
		err := mgr.LoginHandler(r.Context(), user)
		require.NoError(t, err)

		// Store the context so that it can be checked after the session is
		// stored in the database.
		ctx = r.Context()
	}

	middlewareFunc := mgr.SessionMiddleware(http.HandlerFunc(handler))
	middlewareFunc.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, resp.StatusCode, 200)

	// End user session. It should trigger the callback function.
	err = mgr.LogoutUser(ctx, user)
	require.NoError(t, err)

	// Make sure that the callback function captured correct token.
	require.Equal(t, capturedToken, mgr.GetToken(ctx))
}

// Tests that the expired session is removed and the callback function
// is invoked.
func TestSessionExpireWithEndSessionCallback(t *testing.T) {
	// Reset database schema.
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// The callback function should set appropriate token value.
	var capturedToken string
	endSessionCallback := func(token string) {
		capturedToken = token
	}

	synctest.Test(t, func(t *testing.T) {
		// Create session manager.
		mgr, err := NewSessionMgr(db, false, endSessionCallback)
		require.NoError(t, err)
		defer func() {
			mgr.Close()
			mgr.StopDefaultStoreCleanup()
		}()

		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://example.com/foo", nil)
		w := httptest.NewRecorder()

		// Create user to be logged to the system.
		user := &dbmodel.SystemUser{
			ID:       1,
			Login:    "johnw",
			Email:    "johnw@example.org",
			Lastname: "White",
			Name:     "John C",

			Groups: []*dbmodel.SystemGroup{},
		}

		// Run the middleware.
		var ctx context.Context
		handler := func(w http.ResponseWriter, r *http.Request) {
			// Simulate user login to the system. Note that since we're using
			// synctest the session time will be set to 2000-01-01 00:00:00 UTC.
			// It means that it is already expired when it is created.
			err := mgr.LoginHandler(r.Context(), user)
			require.NoError(t, err)
			// Store the context so that it can be checked after the session is
			// stored in the database.
			ctx = r.Context()
		}

		middlewareFunc := mgr.SessionMiddleware(http.HandlerFunc(handler))
		middlewareFunc.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.Equal(t, resp.StatusCode, 200)

		// We perform the cleanup every five minutes. Let's move the time
		// 5 minutes forward.
		time.Sleep(5 * time.Minute)

		// Wait for the cleanup goroutine to remove the expired session.
		synctest.Wait()

		// Make sure that the callback function captured correct token
		// during the cleanup.
		require.Equal(t, capturedToken, mgr.GetToken(ctx))
	})
}

func TestUpdateUser(t *testing.T) {
	// Reset database schema.
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create session manager.
	mgr, err := NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer mgr.Close()

	ctx := context.Background()

	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://example.com/foo", nil)
	w := httptest.NewRecorder()

	// Create user to be logged to the system.
	user := &dbmodel.SystemUser{
		ID:             1,
		Login:          "johnw",
		Email:          "johnw@example.org",
		Lastname:       "White",
		Name:           "John C",
		ChangePassword: true,

		Groups: []*dbmodel.SystemGroup{
			{
				ID:   5,
				Name: "abc",
			},
			{
				ID:   25,
				Name: "def",
			},
		},
	}

	// Flag which indicates if login should be performed on the response handler.
	performLogin := true

	// Run the middleware.
	handler := func(w http.ResponseWriter, r *http.Request) {
		if performLogin {
			// Simulate user login to the system.
			err := mgr.LoginHandler(r.Context(), user)
			require.NoError(t, err)

			// Check that the user has been logged
			logged, userSession := mgr.Logged(r.Context())

			// ... and that user data was stored in the session.
			require.True(t, logged)
			require.NotNil(t, userSession)
			require.Equal(t, user.ID, userSession.ID)
			require.Equal(t, user.Login, userSession.Login)
			require.Equal(t, user.Email, userSession.Email)
			require.Equal(t, user.Lastname, userSession.Lastname)
			require.Equal(t, user.Name, userSession.Name)
			require.Equal(t, user.ChangePassword, userSession.ChangePassword)

			require.Len(t, userSession.Groups, 2)
			require.True(t, userSession.InGroup(&dbmodel.SystemGroup{ID: 5}))
			require.True(t, userSession.InGroup(&dbmodel.SystemGroup{ID: 25}))
		}

		// Store the context so that it can be checked after the session is
		// stored in the database.
		ctx = r.Context()
	}

	middlewareFunc := mgr.SessionMiddleware(http.HandlerFunc(handler))
	middlewareFunc.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, resp.StatusCode, 200)

	// The context has proper data in sync with the data in the database.
	// The user should have a valid session.
	logged, su := mgr.Logged(ctx)
	require.True(t, logged)
	require.Equal(t, user.ID, su.ID)

	// Update user data in the session.
	user.Groups = append(user.Groups, &dbmodel.SystemGroup{
		ID:   35,
		Name: "xyz",
	})
	user.ChangePassword = false
	user.ExternalID = "externalID"
	err = mgr.UpdateUser(ctx, user)

	// Check if user data in the session was correctly updated.
	require.NoError(t, err)

	// Check that the user has been logged
	logged, userSession := mgr.Logged(ctx)

	// ... and that user data was stored in the session.
	require.True(t, logged)
	require.NotNil(t, userSession)
	require.Equal(t, user.ID, userSession.ID)
	require.Equal(t, user.Login, userSession.Login)
	require.Equal(t, user.Email, userSession.Email)
	require.Equal(t, user.Lastname, userSession.Lastname)
	require.Equal(t, user.Name, userSession.Name)
	// ChangePassword flag should be updated.
	require.False(t, userSession.ChangePassword)
	// ExternalID was not originally stored in the session, but now it should be there.
	require.Equal(t, "externalID", userSession.ExternalID)

	// Assignment to the new group should be stored in the session.
	require.Len(t, userSession.Groups, 3)
	require.True(t, userSession.InGroup(&dbmodel.SystemGroup{ID: 5}))
	require.True(t, userSession.InGroup(&dbmodel.SystemGroup{ID: 25}))
	require.True(t, userSession.InGroup(&dbmodel.SystemGroup{ID: 35}))
}
