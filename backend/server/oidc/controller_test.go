package oidc

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"isc.org/stork/server/authdata"
	dbmodel "isc.org/stork/server/database/model"
	dbsession "isc.org/stork/server/database/session"
	dbtest "isc.org/stork/server/database/test"
	oidctest "isc.org/stork/server/oidc/test"
)

// Test if OIDC controller can be created.
func TestNewController(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Act
	controller := NewController(Settings{}, db)

	// Assert
	require.NotNil(t, controller)
	require.False(t, controller.IsConfigured())
}

// Test if OIDC controller internal configured flag is not set if mandatory setting is missing.
func TestConfigureSettingMissing(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	controller := NewController(Settings{}, db)
	require.NotNil(t, controller)

	// Act
	err := controller.Configure(url.URL{Scheme: "https"}, &dbsession.SessionMgr{})

	// Assert
	require.NoError(t, err)
	require.False(t, controller.IsConfigured())
	controller.settings.IssuerURL = "https://test.idp.org"
	err = controller.Configure(url.URL{Scheme: "https"}, &dbsession.SessionMgr{})
	require.Error(t, err)
	require.False(t, controller.IsConfigured()) // ClientID is also mandatory setting.
}

// Test if OIDC controller internal configured flag is set.
func TestConfigure(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID", ClientSecret: "client-secret"}, db)
	require.NotNil(t, controller)

	// Act
	err = controller.Configure(url.URL{Scheme: "http", Host: "[::]:8080"}, &dbsession.SessionMgr{})

	// Assert
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())
	require.NotNil(t, controller.authSessionManager)
	require.Equal(t, "client-secret", controller.oauth2Config.ClientSecret)
}

// Test if OIDC middleware is transparent if OIDC was not configured.
func TestMiddlewareIsTransparent(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	controller := NewController(Settings{}, db)
	require.NotNil(t, controller)
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Hello", "world")
	})

	// Act
	handler := controller.Middleware(nextHandler)
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()

	// Assert
	require.False(t, controller.IsConfigured())
	require.Len(t, resp.Header, 1) // No other headers added by Session middleware means that OIDC middleware is transparent.
	require.Contains(t, resp.Header, "Hello")
	require.Contains(t, resp.Header.Get("Hello"), "world")
}

// Test if OIDC middleware is transparent if OIDC was configured
// but the request URL path does not match any known OIDC-related endpoints.
func TestMiddlewareIsTransparent2(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID"}, db)
	require.NotNil(t, controller)
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Hello", "world")
	})
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)

	// Act
	err = controller.Configure(url.URL{Scheme: "https"}, testSM)
	require.NoError(t, err)
	handler := controller.Middleware(nextHandler)
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/", nil) // This URL path does not match OIDC login or callback path.
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()

	// Assert
	require.True(t, controller.IsConfigured())
	require.Len(t, resp.Header, 1) // No other headers added by Session middleware means that OIDC middleware is transparent.
	require.Contains(t, resp.Header, "Hello")
	require.Contains(t, resp.Header.Get("Hello"), "world")
}

// Test if OIDC in-memory session storage can be read and written to.
func TestSessionStorage(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID"}, db)
	require.NotNil(t, controller)
	var ctx context.Context
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx = r.Context()
	})
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "https"}, testSM)
	require.NoError(t, err)
	handler := controller.Middleware(nextHandler)
	// Additionally force adding session manager context. It shouldn't be added for non-OIDC related URL paths.
	handler = controller.dbSessionManager.SessionMiddleware(controller.authSessionManager.LoadAndSave(handler))
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.NotNil(t, controller)
	require.NotNil(t, controller.authSessionManager)
	authSession := AuthSession{
		CodeVerifier: "codeVerifier",
		Nonce:        "nonce",
		ReturnURL:    "/",
		CreatedAt:    time.Now().Add(-16 * time.Minute),
	}
	state := "state"

	// Act
	sessionMap := controller.getAuthSessionMap(ctx)

	// Assert
	require.NotNil(t, sessionMap)
	require.Empty(t, sessionMap)
	sessionMap[state] = authSession

	controller.putAuthSessionMap(ctx, sessionMap)

	sessionMap2 := controller.getAuthSessionMap(ctx)
	require.NotNil(t, sessionMap2)
	require.NotEmpty(t, sessionMap2)
	authSession2 := sessionMap2[state]
	require.Equal(t, authSession, authSession2)

	// Check if the cleanup works fine.
	controller.cleanupSessions(ctx)

	sessionMap3 := controller.getAuthSessionMap(ctx)
	require.NotNil(t, sessionMap3)
	require.Empty(t, sessionMap3)
}

// Test if in case of not configured controller and no existing session context
// getAuthSessionMap does not panic and returns nil.
func TestGetAuthSessionMapReturnsNil(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	controller := NewController(Settings{IssuerURL: "https://test.idp.org"}, db)
	require.NotNil(t, controller)

	// Act
	sessionMap := controller.getAuthSessionMap(context.TODO())

	// Assert
	require.Nil(t, sessionMap)
}

// Test if generateRandBase64Str works fine.
func TestGenerateRandBase64Str(t *testing.T) {
	// Arrange & Act
	testString, err := generateRandBase64Str()

	// Assert
	require.NoError(t, err)
	require.NotNil(t, testString)
	require.NotEmpty(t, testString)
	decoded, err := base64.RawURLEncoding.DecodeString(testString)
	require.NoError(t, err)
	require.NotNil(t, decoded)
	require.NotEmpty(t, decoded)
	require.Len(t, decoded, 32)
}

// Test if generatePKCE works fine.
func TestGeneratePKCE(t *testing.T) {
	// Arrange & Act
	codeVerifier, codeChallenge, err := generatePKCE()

	// Assert
	require.NoError(t, err)
	require.NotNil(t, codeVerifier)
	require.NotNil(t, codeChallenge)
	require.NotEmpty(t, codeVerifier)
	require.NotEmpty(t, codeChallenge)
	decoded, err := base64.RawURLEncoding.DecodeString(codeVerifier)
	require.NoError(t, err)
	require.NotNil(t, decoded)
	require.NotEmpty(t, decoded)
	require.Len(t, decoded, 32)
}

// Test if getMappedGroups works fine.
func TestGetMappedGroups(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	settings := Settings{
		IssuerURL:           issuerURL,
		MandatoryAllowGroup: "stork-access",
		ClientID:            "clientID",
	}
	controller := NewController(settings, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "https"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())
	receivedGroups := []string{
		"stork-access", "router-admins",
	}
	var allowed bool
	var mappedGroups []authdata.UserGroupID

	// Act & Assert
	t.Run("mandatory allow group configured and group mapping not configured - belongs to allow group", func(t *testing.T) {
		allowed, mappedGroups = controller.getMappedGroups(&receivedGroups)
		require.True(t, allowed)
		require.NotNil(t, mappedGroups)
		require.Empty(t, mappedGroups)
	})

	t.Run("mandatory allow group configured and group mapping not configured - not belongs to allow group", func(t *testing.T) {
		receivedGroups = []string{
			"router-admins", "kea-admins",
		}
		allowed, mappedGroups = controller.getMappedGroups(&receivedGroups)
		require.False(t, allowed)
		require.NotNil(t, mappedGroups)
		require.Empty(t, mappedGroups)
	})

	t.Run("mandatory allow group not configured and group mapping not configured", func(t *testing.T) {
		settings = Settings{
			IssuerURL:           "https://test.idp.org",
			MandatoryAllowGroup: "",
		}
		controller.settings = settings
		allowed, mappedGroups = controller.getMappedGroups(&receivedGroups)
		require.False(t, allowed)
		require.NotNil(t, mappedGroups)
		require.Empty(t, mappedGroups)
	})

	t.Run("mandatory allow group not configured and group mapping configured - not belongs to any default group", func(t *testing.T) {
		settings = Settings{
			IssuerURL:           "https://test.idp.org",
			MandatoryAllowGroup: "",
			EnableGroupMapping:  true,
		}
		controller.settings = settings
		allowed, mappedGroups = controller.getMappedGroups(&receivedGroups)
		require.False(t, allowed)
		require.NotNil(t, mappedGroups)
		require.Empty(t, mappedGroups)
	})

	t.Run("mandatory allow group not configured and group mapping configured - not belongs to any group", func(t *testing.T) {
		settings = Settings{
			IssuerURL:           "https://test.idp.org",
			MandatoryAllowGroup: "",
			EnableGroupMapping:  true,
			GroupMapping: GroupMapping{
				SuperAdmin: CommaSeparatedStrings{"stork-super-admins-1", "stork-super-admins-2"},
				Admin:      CommaSeparatedStrings{"stork-admins-1", "stork-admins-2"},
				ReadOnly:   CommaSeparatedStrings{"stork-ro-1", "stork-ro-2"},
			},
		}
		controller.settings = settings
		allowed, mappedGroups = controller.getMappedGroups(&receivedGroups)
		require.False(t, allowed)
		require.NotNil(t, mappedGroups)
		require.Empty(t, mappedGroups)
	})

	t.Run("mandatory allow group not configured and group mapping configured - belongs to all groups 1", func(t *testing.T) {
		receivedGroups = []string{
			"stork-super-admins-1", "stork-admins-1", "stork-ro-1",
		}
		allowed, mappedGroups = controller.getMappedGroups(&receivedGroups)
		require.False(t, allowed)
		require.NotNil(t, mappedGroups)
		require.NotEmpty(t, mappedGroups)
		require.Contains(t, mappedGroups, authdata.UserGroupIDSuperAdmin)
		require.Contains(t, mappedGroups, authdata.UserGroupIDAdmin)
		require.Contains(t, mappedGroups, authdata.UserGroupIDReadOnly)
	})

	t.Run("mandatory allow group not configured and group mapping configured - belongs to all groups 2", func(t *testing.T) {
		receivedGroups = []string{
			"stork-super-admins-2", "stork-admins-2", "stork-ro-2",
		}
		allowed, mappedGroups = controller.getMappedGroups(&receivedGroups)
		require.False(t, allowed)
		require.NotNil(t, mappedGroups)
		require.NotEmpty(t, mappedGroups)
		require.Contains(t, mappedGroups, authdata.UserGroupIDSuperAdmin)
		require.Contains(t, mappedGroups, authdata.UserGroupIDAdmin)
		require.Contains(t, mappedGroups, authdata.UserGroupIDReadOnly)
	})

	t.Run("mandatory allow group configured and group mapping configured - belongs to all groups but does not belong to allow group", func(t *testing.T) {
		controller.settings.MandatoryAllowGroup = "super-heroes"
		allowed, mappedGroups = controller.getMappedGroups(&receivedGroups)
		require.False(t, allowed)
		require.NotNil(t, mappedGroups)
		require.NotEmpty(t, mappedGroups)
		require.Contains(t, mappedGroups, authdata.UserGroupIDSuperAdmin)
		require.Contains(t, mappedGroups, authdata.UserGroupIDAdmin)
		require.Contains(t, mappedGroups, authdata.UserGroupIDReadOnly)
	})

	t.Run("mandatory allow group configured and group mapping configured - belongs to all groups and belongs to allow group", func(t *testing.T) {
		receivedGroups = []string{
			"stork-super-admins-2", "stork-admins-2", "stork-ro-2", "super-heroes",
		}
		allowed, mappedGroups = controller.getMappedGroups(&receivedGroups)
		require.True(t, allowed)
		require.NotNil(t, mappedGroups)
		require.NotEmpty(t, mappedGroups)
		require.Contains(t, mappedGroups, authdata.UserGroupIDSuperAdmin)
		require.Contains(t, mappedGroups, authdata.UserGroupIDAdmin)
		require.Contains(t, mappedGroups, authdata.UserGroupIDReadOnly)
	})
}

// Test if OIDC middleware is not transparent if OIDC was configured
// and the request URL path matches OIDC login endpoint.
func TestMiddlewareHandlesLoginEndpoint(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID"}, db)
	require.NotNil(t, controller)
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Hello", "world")
	})
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)

	// Act
	err = controller.Configure(url.URL{Scheme: "https"}, testSM)
	require.NoError(t, err)
	handler := controller.Middleware(nextHandler)
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()

	// Assert
	require.True(t, controller.IsConfigured())
	require.Greater(t, len(resp.Header), 2)
	// Check auth_session cookie.
	require.Contains(t, resp.Header, "Set-Cookie")
	require.Contains(t, resp.Header.Get("Set-Cookie"), "auth_session")
	// Check redirect Location header. It should have the client_id value in the redirection URL.
	require.Contains(t, resp.Header, "Location")
	require.Contains(t, resp.Header.Get("Location"), "clientID")
	require.NotContains(t, resp.Header, "Hello")
}

// Test if sanitizeReturnURL works fine.
func TestSanitizeReturnURL(t *testing.T) {
	// Arrange & Act & Assert
	u := ""
	t.Run("trim spaces", func(t *testing.T) {
		u = sanitizeReturnURL("  test  ")
		require.EqualValues(t, "/test", u)
	})

	t.Run("replace CR and LF chars", func(t *testing.T) {
		u = sanitizeReturnURL("  te\n\rst  ")
		require.EqualValues(t, "/test", u)
	})

	t.Run("sanitize absolute URL", func(t *testing.T) {
		u = sanitizeReturnURL("https://example.org")
		require.EqualValues(t, "/", u)
	})

	t.Run("sanitize protocol-relative URL", func(t *testing.T) {
		u = sanitizeReturnURL("//example.org")
		require.EqualValues(t, "/", u)
	})

	t.Run("URL path with query param", func(t *testing.T) {
		u = sanitizeReturnURL("dns/zones/all?daemonId=17")
		require.EqualValues(t, "/dns/zones/all?daemonId=17", u)
	})

	t.Run("sanitize protocol-relative very long URL", func(t *testing.T) {
		u = sanitizeReturnURL("//example.org" + strings.Repeat("g", 300))
		require.EqualValues(t, "/", u)
	})
}

// Test if OIDC middleware is not transparent if OIDC was configured
// and the request URL path matches OIDC callback endpoint.
func TestMiddlewareHandlesCallbackEndpoint(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID"}, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := controller.Middleware(nextHandler)

	// Act
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?state=state", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Greater(t, len(resp.Header), 2)
	// Check auth_session cookie.
	require.Contains(t, resp.Header, "Set-Cookie")
	require.Contains(t, resp.Header.Get("Set-Cookie"), "auth_session")
	// Check redirect Location header. It should have the login URL path in the redirection URL.
	require.Contains(t, resp.Header, "Location")
	require.Contains(t, resp.Header.Get("Location"), "/login")
}

// Helper function populating cookies from HTTP response to new HTTP request.
// Used to keep session between httptest Requests.
func populateCookies(from *http.Response, to *http.Request) {
	for _, c := range from.Cookies() {
		to.AddCookie(c)
	}
}

// Test that callback handler handles error in the redirection URL.
func TestCallbackEndpointHandlesError(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID"}, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := controller.Middleware(nextHandler)

	// Act
	// First send request to login endpoint to retrieve random state for the authentication.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header, "Location")
	redirectURL := resp.Header.Get("Location")
	parsedURL, err := url.Parse(redirectURL)
	require.NoError(t, err)
	state := parsedURL.Query().Get("state")

	// Send request to callback endpoint.
	req2 := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?state="+state+"&error=123&error_description=testError&code=foobar", nil)
	w2 := httptest.NewRecorder()
	populateCookies(resp, req2)
	handler.ServeHTTP(w2, req2)
	resp2 := w2.Result()
	resp2.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp2.StatusCode)
	// Check redirect Location header. It should redirect to login page showing brief error feedback message.
	require.Contains(t, resp2.Header, "Location")
	require.Contains(t, resp2.Header.Get("Location"), "/login/auth-err")
}

// Helper middleware modifying stored nonces in auth session manager.
// Useful for testing OIDC callback handler.
func nonceModifier(h http.Handler, c *Controller, nonce string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m := c.getAuthSessionMap(r.Context())
		if m != nil {
			for k, v := range m {
				v.Nonce = nonce
				m[k] = v
			}
			c.putAuthSessionMap(r.Context(), m)
		}
		h.ServeHTTP(w, r)
	})
}

// Test that callback handler handles token exchange error.
func TestCallbackEndpointHandlesTokenExchangeError(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID"}, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	// Modify token endpoint so that token exchange should fail.
	controller.oauth2Config.Endpoint.TokenURL = "http://localhost/dummyFooBar"
	require.True(t, controller.IsConfigured())

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := controller.Middleware(nextHandler)

	// Act
	// First send request to login endpoint to retrieve random state for the authentication.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header, "Location")
	redirectURL := resp.Header.Get("Location")
	parsedURL, err := url.Parse(redirectURL)
	require.NoError(t, err)
	state := parsedURL.Query().Get("state")

	// Send request to callback endpoint.
	req2 := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?code=foobar&state="+state, nil)
	w2 := httptest.NewRecorder()
	populateCookies(resp, req2)
	handler.ServeHTTP(w2, req2)
	resp2 := w2.Result()
	resp2.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp2.StatusCode)
	// Check redirect Location header. It should redirect to login page showing brief error feedback message.
	require.Contains(t, resp2.Header, "Location")
	require.Contains(t, resp2.Header.Get("Location"), "/login/auth-err")
}

// Test that callback handler handles token response verification error.
func TestCallbackEndpointHandlesTokenRespVerificationError(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	// Construct controller with wrong ClientID that doesn't match with the one in fake OpenID Provider server.
	// This should cause token response verification error.
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "wrongClientID"}, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := controller.Middleware(nextHandler)

	// Act
	// First send request to login endpoint to retrieve random state for the authentication.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header, "Location")
	redirectURL := resp.Header.Get("Location")
	parsedURL, err := url.Parse(redirectURL)
	require.NoError(t, err)
	state := parsedURL.Query().Get("state")

	// Send request to callback endpoint.
	req2 := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?code=foobar&state="+state, nil)
	w2 := httptest.NewRecorder()
	populateCookies(resp, req2)
	handler.ServeHTTP(w2, req2)
	resp2 := w2.Result()
	resp2.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp2.StatusCode)
	// Check redirect Location header. It should redirect to login page showing brief error feedback message.
	require.Contains(t, resp2.Header, "Location")
	require.Contains(t, resp2.Header.Get("Location"), "/login/auth-err")
}

// Test that callback handler handles invalid nonce error.
func TestCallbackEndpointHandlesWrongNonce(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID"}, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	// Use invalid nonce.
	handler := nonceModifier(controller.Middleware(nextHandler), controller, "invalid-nonce")

	// Act
	// First send request to login endpoint to retrieve random state for the authentication.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header, "Location")
	redirectURL := resp.Header.Get("Location")
	parsedURL, err := url.Parse(redirectURL)
	require.NoError(t, err)
	state := parsedURL.Query().Get("state")

	// Send request to callback endpoint.
	req2 := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?code=foobar&state="+state, nil)
	w2 := httptest.NewRecorder()
	populateCookies(resp, req2)
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w2, req2)
	resp2 := w2.Result()
	resp2.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp2.StatusCode)
	// Check redirect Location header. It should redirect to login page showing brief error feedback message.
	require.Contains(t, resp2.Header, "Location")
	require.Contains(t, resp2.Header.Get("Location"), "/login/auth-err")
}

// Test that callback handler handles user not allowed to access Stork.
func TestCallbackEndpointHandlesUnauthorizedUser(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID", GroupsClaim: "groups", MandatoryAllowGroup: "bar"}, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := nonceModifier(controller.Middleware(nextHandler), controller, "test-nonce")

	// Act
	// First send request to login endpoint to retrieve random state for the authentication.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header, "Location")
	redirectURL := resp.Header.Get("Location")
	parsedURL, err := url.Parse(redirectURL)
	require.NoError(t, err)
	state := parsedURL.Query().Get("state")

	// Send request to callback endpoint.
	req2 := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?code=foobar&state="+state, nil)
	w2 := httptest.NewRecorder()
	populateCookies(resp, req2)
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w2, req2)
	resp2 := w2.Result()
	resp2.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp2.StatusCode)
	// Check redirect Location header. It should redirect to login page showing brief error feedback message.
	require.Contains(t, resp2.Header, "Location")
	require.Contains(t, resp2.Header.Get("Location"), "/login/unauthorized")
}

// Test that callback handler authorizes a user.
func TestCallbackEndpointAuthorizesUser(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	settings := Settings{
		IssuerURL:           issuerURL,
		ClientID:            "clientID",
		GroupsClaim:         "groups",
		MandatoryAllowGroup: "stork-users",
		IdentityProviderID:  "oidc",
		EnableGroupMapping:  true,
		GroupMapping: GroupMapping{
			SuperAdmin: CommaSeparatedStrings{"stork-super-admins"},
		},
	}
	controller := NewController(settings, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := nonceModifier(controller.Middleware(nextHandler), controller, "test-nonce")

	// Act
	// First send request to login endpoint to retrieve random state for the authentication.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header, "Location")
	redirectURL := resp.Header.Get("Location")
	parsedURL, err := url.Parse(redirectURL)
	require.NoError(t, err)
	state := parsedURL.Query().Get("state")

	// Send request to callback endpoint.
	req2 := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?code=foobar&state="+state, nil)
	w2 := httptest.NewRecorder()
	populateCookies(resp, req2)
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w2, req2)
	resp2 := w2.Result()
	resp2.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp2.StatusCode)
	// Check redirect Location header. It should redirect to home "/" path.
	require.Contains(t, resp2.Header, "Location")
	require.EqualValues(t, "/", resp2.Header.Get("Location"))
	// Check if user was created in DB.
	dbUser, err := dbmodel.GetUserByExternalID(db, "oidc", "foo")
	require.NoError(t, err)
	require.NotNil(t, dbUser)
	dbUser, err = dbmodel.GetUserByID(db, dbUser.ID)
	require.NoError(t, err)
	require.NotNil(t, dbUser)
	require.EqualValues(t, "foo@example.org", dbUser.Email)
	require.NotNil(t, dbUser.Groups)
	require.Len(t, dbUser.Groups, 1)
	require.Equal(t, dbmodel.SuperAdminGroupID, dbUser.Groups[0].ID)
}

// Test that callback handler authorizes a user with group mapping disabled.
func TestCallbackEndpointAuthorizesUserGroupMappingDisabled(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	settings := Settings{
		IssuerURL:           issuerURL,
		ClientID:            "clientID",
		GroupsClaim:         "groups",
		MandatoryAllowGroup: "stork-users",
		IdentityProviderID:  "oidc",
	}
	controller := NewController(settings, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := nonceModifier(controller.Middleware(nextHandler), controller, "test-nonce")

	// Act
	// First send request to login endpoint to retrieve random state for the authentication.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header, "Location")
	redirectURL := resp.Header.Get("Location")
	parsedURL, err := url.Parse(redirectURL)
	require.NoError(t, err)
	state := parsedURL.Query().Get("state")

	// Send request to callback endpoint.
	req2 := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?code=foobar&state="+state, nil)
	w2 := httptest.NewRecorder()
	populateCookies(resp, req2)
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w2, req2)
	resp2 := w2.Result()
	resp2.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp2.StatusCode)
	// Check redirect Location header. It should redirect to home "/" path.
	require.Contains(t, resp2.Header, "Location")
	require.EqualValues(t, "/", resp2.Header.Get("Location"))
	// Check if user was created in DB.
	dbUser, err := dbmodel.GetUserByExternalID(db, "oidc", "foo")
	require.NoError(t, err)
	require.NotNil(t, dbUser)
	dbUser, err = dbmodel.GetUserByID(db, dbUser.ID)
	require.NoError(t, err)
	require.NotNil(t, dbUser)
	require.EqualValues(t, "foo@example.org", dbUser.Email)
	require.NotNil(t, dbUser.Groups)
	require.Len(t, dbUser.Groups, 1)
	require.Equal(t, dbmodel.ReadOnlyGroupID, dbUser.Groups[0].ID)
}

// Test if extractGroupsFromClaim works fine.
func TestExtractGroupsFromClaim(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	settings := Settings{
		IssuerURL:           issuerURL,
		ClientID:            "clientID",
		GroupsClaim:         "groups",
		MandatoryAllowGroup: "stork-users",
	}
	controller := NewController(settings, db)
	require.NotNil(t, controller)

	// Act & Assert
	m := make(map[string]interface{})
	t.Run("empty claims", func(t *testing.T) {
		res := controller.extractGroupsFromClaim(m)
		require.Empty(t, res)
	})

	m["sub"] = "foo"

	t.Run("no groups", func(t *testing.T) {
		res := controller.extractGroupsFromClaim(m)
		require.Empty(t, res)
	})

	t.Run("slice of strings", func(t *testing.T) {
		m["groups"] = []string{"a", "b", "c"}
		res := controller.extractGroupsFromClaim(m)
		require.NotEmpty(t, res)
		require.Len(t, res, 3)
		require.Contains(t, res, "a")
		require.Contains(t, res, "b")
		require.Contains(t, res, "c")
	})

	t.Run("one string", func(t *testing.T) {
		m["groups"] = "groupA"
		res := controller.extractGroupsFromClaim(m)
		require.NotEmpty(t, res)
		require.Len(t, res, 1)
		require.Contains(t, res, "groupA")
	})

	t.Run("slice of interfaces", func(t *testing.T) {
		var groupA, groupB, groupC interface{}
		groupA = "groupA"
		groupB = "groupB"
		groupC = "groupC"
		var groups []interface{}
		groups = append(groups, groupA, groupB, groupC)
		m["groups"] = groups
		res := controller.extractGroupsFromClaim(m)
		require.NotEmpty(t, res)
		require.Len(t, res, 3)
		require.Contains(t, res, "groupA")
		require.Contains(t, res, "groupB")
		require.Contains(t, res, "groupC")
	})
}

// Test that callback handler handles empty state.
func TestCallbackEndpointHandlesEmptyState(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID"}, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.configured)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := controller.Middleware(nextHandler)

	// Act
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?code=foobar", nil) // state is missing.
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Greater(t, len(resp.Header), 2)
	// Check auth_session cookie.
	require.Contains(t, resp.Header, "Set-Cookie")
	require.Contains(t, resp.Header.Get("Set-Cookie"), "auth_session")
	// Check redirect Location header. It should redirect to login page showing brief error feedback message.
	require.Contains(t, resp.Header, "Location")
	require.Contains(t, resp.Header.Get("Location"), "/login/auth-err")
}

// Test that callback handler handles empty code.
func TestCallbackEndpointHandlesEmptyCode(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID"}, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.configured)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := nonceModifier(controller.Middleware(nextHandler), controller, "test-nonce")

	// Act
	// First send request to login endpoint to retrieve random state for the authentication.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header, "Location")
	redirectURL := resp.Header.Get("Location")
	parsedURL, err := url.Parse(redirectURL)
	require.NoError(t, err)
	state := parsedURL.Query().Get("state")

	// Send request to callback endpoint.
	req2 := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?state="+state, nil) // code is missing.
	w2 := httptest.NewRecorder()
	populateCookies(resp, req2)
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w2, req2)
	resp2 := w2.Result()
	resp2.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp2.StatusCode)
	// Check redirect Location header. It should redirect to login page showing brief error feedback message.
	require.Contains(t, resp2.Header, "Location")
	require.Contains(t, resp2.Header.Get("Location"), "/login/auth-err")
}

// Tests if GetMetadata works fine.
func TestGetMetadata(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	controller := NewController(Settings{IssuerURL: "https://test.idp.org", ClientID: "clientID", IdentityProviderName: "custom ID provider"}, db)
	require.NotNil(t, controller)

	// Act
	meta := controller.GetMetadata()

	// Assert
	require.NotNil(t, meta)
	require.EqualValues(t, "oidc", meta.GetID())
	require.NotEmpty(t, meta.GetName())
	require.NotEmpty(t, meta.GetDescription())
	require.Contains(t, meta.GetName(), "custom ID provider")
	require.Contains(t, meta.GetDescription(), "custom ID provider")
	_, err := meta.GetIcon()
	require.Error(t, err) // We don't expect to have icon returned by OIDC.
	controller.settings.IdentityProviderName = "OpenID Connect"
	controller.metadata = Metadata{settings: controller.settings}
	meta = controller.GetMetadata()
	require.Contains(t, meta.GetDescription(), "OpenID Provider")
}

// Test if OIDC controller configuration is using redirect URI setting.
func TestRedirectURISettingUsed(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID", ClientSecret: "client-secret", RedirectURI: "http://custom.uri.org:1234/stork/oidc/callback"}, db)
	require.NotNil(t, controller)

	// Act
	err = controller.Configure(url.URL{Scheme: "http", Host: "[::]:8080"}, &dbsession.SessionMgr{})

	// Assert
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())
	require.NotNil(t, controller.oauth2Config)
	require.EqualValues(t, "http://custom.uri.org:1234/stork/oidc/callback", controller.oauth2Config.RedirectURL)
}

// Test if OIDC controller configuration is using default redirect URI.
func TestRedirectURISettingNotUsed(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID", ClientSecret: "client-secret"}, db)
	require.NotNil(t, controller)

	// Act
	err = controller.Configure(url.URL{Scheme: "http", Host: "[::]:8080"}, &dbsession.SessionMgr{})

	// Assert
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())
	require.NotNil(t, controller.oauth2Config)
	require.EqualValues(t, "http://localhost:8080/oidc/callback", controller.oauth2Config.RedirectURL)
}

// Test that callback handler authorizes a user when OID Provider
// is manually configured and there was no Discovery
// during the process.
func TestCallbackEndpointAuthorizesUserNoDiscovery(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	var authEndpoint, tokenEndpoint, keysURI string
	authEndpoint = issuerURL + "/auth"
	tokenEndpoint = issuerURL + "/token"
	keysURI = issuerURL + "/keys"
	settings := Settings{
		IssuerURL:           issuerURL,
		ClientID:            "clientID",
		GroupsClaim:         "groups",
		MandatoryAllowGroup: "stork-users",
		IdentityProviderID:  "oidc",
		EnableGroupMapping:  true,
		GroupMapping: GroupMapping{
			SuperAdmin: CommaSeparatedStrings{"stork-super-admins"},
		},
		AuthorizationEndpoint: authEndpoint,
		TokenEndpoint:         tokenEndpoint,
		JWKSURI:               keysURI,
	}
	controller := NewController(settings, db)
	require.NotNil(t, controller)
	testSM, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	err = controller.Configure(url.URL{Scheme: "http", Path: "localhost"}, testSM)
	require.NoError(t, err)
	require.True(t, controller.IsConfigured())

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// empty handler
	})
	handler := nonceModifier(controller.Middleware(nextHandler), controller, "test-nonce")

	// Act
	// First send request to login endpoint to retrieve random state for the authentication.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+loginURLPath, nil)
	w := httptest.NewRecorder()
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header, "Location")
	redirectURL := resp.Header.Get("Location")
	parsedURL, err := url.Parse(redirectURL)
	require.NoError(t, err)
	state := parsedURL.Query().Get("state")

	// Send request to callback endpoint.
	req2 := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost"+callbackURLPath+"?code=foobar&state="+state, nil)
	w2 := httptest.NewRecorder()
	populateCookies(resp, req2)
	controller.authSessionManager.LoadAndSave(handler).ServeHTTP(w2, req2)
	resp2 := w2.Result()
	resp2.Body.Close()

	// Assert
	require.Equal(t, http.StatusFound, resp2.StatusCode)
	// Check redirect Location header. It should redirect to home "/" path.
	require.Contains(t, resp2.Header, "Location")
	require.EqualValues(t, "/", resp2.Header.Get("Location"))
	// Check if user was created in DB.
	dbUser, err := dbmodel.GetUserByExternalID(db, "oidc", "foo")
	require.NoError(t, err)
	require.NotNil(t, dbUser)
	dbUser, err = dbmodel.GetUserByID(db, dbUser.ID)
	require.NoError(t, err)
	require.NotNil(t, dbUser)
	require.EqualValues(t, "foo@example.org", dbUser.Email)
	require.NotNil(t, dbUser.Groups)
	require.Len(t, dbUser.Groups, 1)
	require.Equal(t, dbmodel.SuperAdminGroupID, dbUser.Groups[0].ID)
}

// Test that the auth_session cookie's Secure attribute is set correctly.
func TestConfigureAuthSessionCookieSecure(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	issuerURL, srvTeardown, err := oidctest.PrepareTestOIDCServer()
	require.NoError(t, err)
	defer srvTeardown()
	controller := NewController(Settings{IssuerURL: issuerURL, ClientID: "clientID", ClientSecret: "client-secret"}, db)
	require.NotNil(t, controller)

	t.Run("without TLS", func(t *testing.T) {
		// Act
		err = controller.Configure(url.URL{Scheme: "http", Host: "localhost:8080"}, &dbsession.SessionMgr{})

		// Assert
		require.NoError(t, err)
		require.NotNil(t, controller.authSessionManager)
		require.False(t, controller.authSessionManager.Cookie.Secure)
	})

	t.Run("with TLS", func(t *testing.T) {
		// Act
		err = controller.Configure(url.URL{Scheme: "https", Host: "localhost:8080"}, &dbsession.SessionMgr{})

		// Assert
		require.NoError(t, err)
		require.NotNil(t, controller.authSessionManager)
		require.True(t, controller.authSessionManager.Cookie.Secure)
	})
}
