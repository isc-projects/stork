package restservice

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	dbmodel "isc.org/stork/server/database/model"
	dbsession "isc.org/stork/server/database/session"
	dbtest "isc.org/stork/server/database/test"
	storktest "isc.org/stork/server/test"
	storktestdbmodel "isc.org/stork/server/test/dbmodel"
	"isc.org/stork/testutil"
)

// Check if fileServerMiddleware works and handles requests correctly.
func TestFileServerMiddleware(t *testing.T) {
	sb := testutil.NewSandbox()
	defer sb.Close()
	staticRoot, _ := sb.JoinDir("public")
	_, _ = sb.Join("public/file.ext")
	_, _ = sb.Write("public/index.html", "index")
	_, _ = sb.JoinDir("public/dir")
	_, _ = sb.Join("private/file.ext")
	_, _ = sb.JoinDir("private/dir")
	err := os.Symlink(
		filepath.Join(sb.BasePath, "private", "file.ext"),
		filepath.Join(sb.BasePath, "public", "link"),
	)
	require.NoError(t, err)

	apiRequestReceived := false
	apiHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiRequestReceived = true
	})

	handler := fileServerMiddleware(apiHandler, staticRoot)

	requireIsIndex := func(resp *http.Response) {
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.EqualValues(t, http.StatusOK, resp.StatusCode)
		require.False(t, apiRequestReceived)
		require.Equal(t, "index", string(body))
	}

	t.Run("request non-existing static file", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/abc", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		defer resp.Body.Close()
		requireIsIndex(resp)
	})

	t.Run("request existing static file", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/file.ext", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.EqualValues(t, http.StatusOK, resp.StatusCode)
		require.False(t, apiRequestReceived)
	})

	t.Run("request some API URL, it should be forwarded to apiHandler", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/api/users", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		require.True(t, apiRequestReceived)
	})

	t.Run("request for swagger.json also should be forwarded to apiHandler", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/swagger.json", nil)
		w := httptest.NewRecorder()
		apiRequestReceived = false
		handler.ServeHTTP(w, req)
		require.True(t, apiRequestReceived)
	})

	t.Run("request non-existing static content file directory", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/assets/static-page-content/xyz.abc", nil)
		w := httptest.NewRecorder()
		apiRequestReceived = false
		handler.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.EqualValues(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("request a root directory, it should return index.html content", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		defer resp.Body.Close()
		requireIsIndex(resp)
	})

	t.Run("request a directory inside the static files directory", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/dir", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		defer resp.Body.Close()
		requireIsIndex(resp)
	})

	t.Run("request a file outside of the static files directory using path traversal", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/../private/file.ext", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.EqualValues(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("request a directory outside of the static files directory using path traversal", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/../private/dir", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.EqualValues(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("request a file outside of the static files directory by a symlink in a public directory", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/link", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.EqualValues(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("static files directory doesn't exist", func(t *testing.T) {
		handler := fileServerMiddleware(apiHandler, filepath.Join(staticRoot, "non-exist"))
		require.NotNil(t, handler)
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/file.ext", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.EqualValues(t, http.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("static files directory doesn't exist - api calls still work", func(t *testing.T) {
		handler := fileServerMiddleware(apiHandler, filepath.Join(staticRoot, "non-exist"))
		require.NotNil(t, handler)
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/api/version", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.EqualValues(t, http.StatusOK, resp.StatusCode)
	})
}

// Check if innerMiddleware works.
func TestInnerMiddleware(t *testing.T) {
	db, settings, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	rapi, err := NewRestAPI(db, settings)
	require.NoError(t, err)
	sm, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer sm.Close()
	rapi.SessionManager = sm

	handler := rapi.innerMiddleware(nil)
	require.NotNil(t, handler)
}

// Check if SSE middleware works and handles requests correctly for
// authenticated users.
func TestSSEMiddleware(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	requestReceived := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestReceived = true
	})

	fec := &storktestdbmodel.FakeEventCenter{}

	// Create a session manager.
	sm, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer sm.Close()

	// Get the default admin user.
	user, err := dbmodel.GetUserByID(db, 1)
	require.NoError(t, err)
	ctx, err := sm.Load(t.Context(), "")
	require.NoError(t, err)

	// Log the user in.
	err = sm.LoginHandler(ctx, user)
	require.NoError(t, err)

	handler := sseMiddleware(nextHandler, sm, fec)

	// Send SSE request.
	req := httptest.NewRequestWithContext(ctx, "GET", "http://localhost/sse", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.EqualValues(t, http.StatusOK, resp.StatusCode)
	require.False(t, requestReceived)

	// Send request to another endpoint. It should be forwarded to nextHandler.
	req = httptest.NewRequestWithContext(ctx, "GET", "http://localhost/api/users", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	require.True(t, requestReceived)
	require.Equal(t, sm.GetToken(ctx), fec.Token)
}

// Check if SSE middleware returns HTTP status code 401 for unauthenticated users.
func TestSSEMiddlewareUnauthenticated(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	requestReceived := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestReceived = true
	})

	fec := &storktestdbmodel.FakeEventCenter{}

	// Create a session manager.
	sm, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer sm.Close()

	handler := sseMiddleware(nextHandler, sm, fec)
	handler = sm.SessionMiddleware(handler)

	// Send SSE request.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/sse", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.EqualValues(t, http.StatusUnauthorized, resp.StatusCode)

	// Make sure the next handler was not called.
	require.False(t, requestReceived)
}

// Check if SSE middleware returns HTTP status code 403 for users that are
// not in any groups.
func TestSSEMiddlewareAuthorizerNoGroups(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	requestReceived := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestReceived = true
	})

	fec := &storktestdbmodel.FakeEventCenter{}

	// Create a session manager.
	sm, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer sm.Close()

	// Create the user that has no groups.
	conflict, err := dbmodel.CreateUserWithPassword(db, &dbmodel.SystemUser{
		ID:       1024,
		Login:    "test",
		Name:     "Test",
		Lastname: "User",
		Email:    "test@example.com",
		Groups:   []*dbmodel.SystemGroup{},
	}, "test")
	require.False(t, conflict)
	require.NoError(t, err)

	// Get the user.
	user, err := dbmodel.GetUserByID(db, 1024)
	require.NoError(t, err)
	ctx, err := sm.Load(t.Context(), "")
	require.NoError(t, err)

	// Log the user in.
	err = sm.LoginHandler(ctx, user)
	require.NoError(t, err)

	handler := sseMiddleware(nextHandler, sm, fec)

	// Send SSE request.
	req := httptest.NewRequestWithContext(ctx, "GET", "http://localhost/sse", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.EqualValues(t, http.StatusForbidden, resp.StatusCode)
	require.False(t, requestReceived)
}

// Check that the SSE middleware returns HTTP status code 500 when the session
// manager is nil.
func TestSSEMiddlewareNoSessionManager(t *testing.T) {
	requestReceived := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestReceived = true
	})

	fec := &storktestdbmodel.FakeEventCenter{}

	// The middleware gets nil session manager.
	handler := sseMiddleware(nextHandler, nil, fec)

	// Send SSE request.
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/sse", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()
	require.EqualValues(t, http.StatusInternalServerError, resp.StatusCode)

	// Make sure the next handler was not called.
	require.False(t, requestReceived)
}

// Check if agentInstallerMiddleware works and handles requests correctly.
func TestAgentInstallerMiddleware(t *testing.T) {
	requestReceived := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestReceived = true
	})

	sb := testutil.NewSandbox()
	defer sb.Close()

	url := url.URL{
		Scheme: "http",
		Host:   "localhost",
		Path:   "/",
	}

	handler := agentInstallerMiddleware(nextHandler, url, sb.BasePath)

	// let do some request but when there is no folder with static content
	t.Run("missing package folder", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/stork-install-agent.sh", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.EqualValues(t, 500, resp.StatusCode)
		require.False(t, requestReceived)
	})

	// prepare folders
	packagesDir, _ := sb.JoinDir("assets/pkgs")

	t.Run("empty package directory", func(t *testing.T) {
		// let do some request
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/stork-install-agent.sh", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		resp := w.Result()
		resp.Body.Close()
		require.EqualValues(t, 404, resp.StatusCode)
		require.False(t, requestReceived)
	})

	t.Run("only DEB package in the package directory", func(t *testing.T) {
		f, err := os.Create(path.Join(packagesDir, "isc-stork-agent.deb"))
		require.NoError(t, err)
		f.Close()
		defer os.Remove(f.Name())

		// let do some request
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/stork-install-agent.sh", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		resp := w.Result()
		defer resp.Body.Close()
		contentRaw, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		content := string(contentRaw)

		require.EqualValues(t, 200, resp.StatusCode)
		require.False(t, requestReceived)
		require.Contains(t, content, "http://localhost/assets/pkgs/isc-stork-agent.deb")
		require.NotContains(t, content, "http://localhost/assets/pkgs/isc-stork-agent.rpm")
		require.NotContains(t, content, "http://localhost/assets/pkgs/isc-stork-agent.apk")
		require.EqualValues(t, 2, strings.Count(content, "/etc/debian_version"))
		require.EqualValues(t, 1, strings.Count(content, "/etc/redhat-release"))
		require.EqualValues(t, 1, strings.Count(content, "/etc/alpine-release"))
	})

	t.Run("only RPM package in the package directory", func(t *testing.T) {
		f, err := os.Create(path.Join(packagesDir, "isc-stork-agent.rpm"))
		require.NoError(t, err)
		f.Close()
		defer os.Remove(f.Name())

		// let do some request
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/stork-install-agent.sh", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		resp := w.Result()
		defer resp.Body.Close()
		contentRaw, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		content := string(contentRaw)

		require.EqualValues(t, 200, resp.StatusCode)
		require.False(t, requestReceived)
		require.Contains(t, content, "http://localhost/assets/pkgs/isc-stork-agent.rpm")
		require.NotContains(t, content, "http://localhost/assets/pkgs/isc-stork-agent.deb")
		require.NotContains(t, content, "http://localhost/assets/pkgs/isc-stork-agent.apk")
		require.EqualValues(t, 1, strings.Count(content, "/etc/debian_version"))
		require.EqualValues(t, 2, strings.Count(content, "/etc/redhat-release"))
		require.EqualValues(t, 1, strings.Count(content, "/etc/alpine-release"))
	})

	t.Run("only APK package in the package directory", func(t *testing.T) {
		f, err := os.Create(path.Join(packagesDir, "isc-stork-agent.apk"))
		require.NoError(t, err)
		f.Close()
		defer os.Remove(f.Name())

		// let do some request
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/stork-install-agent.sh", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		resp := w.Result()
		defer resp.Body.Close()
		contentRaw, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		content := string(contentRaw)

		require.EqualValues(t, 200, resp.StatusCode)
		require.False(t, requestReceived)
		require.Contains(t, content, "http://localhost/assets/pkgs/isc-stork-agent.apk")
		require.NotContains(t, content, "http://localhost/assets/pkgs/isc-stork-agent.deb")
		require.NotContains(t, content, "http://localhost/assets/pkgs/isc-stork-agent.rpm")
		require.EqualValues(t, 1, strings.Count(content, "/etc/debian_version"))
		require.EqualValues(t, 1, strings.Count(content, "/etc/redhat-release"))
		require.EqualValues(t, 2, strings.Count(content, "/etc/alpine-release"))
	})

	t.Run("all packages in the package directory", func(t *testing.T) {
		// create all packages
		for _, extension := range []string{".deb", ".rpm", ".apk"} {
			f, err := os.Create(path.Join(packagesDir, "isc-stork-agent"+extension))
			require.NoError(t, err)
			f.Close()
			defer os.Remove(f.Name())
		}

		// let do some request
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/stork-install-agent.sh", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		resp := w.Result()
		defer resp.Body.Close()
		contentRaw, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		content := string(contentRaw)

		require.EqualValues(t, 200, resp.StatusCode)
		require.False(t, requestReceived)
		require.EqualValues(t, 2, strings.Count(content, "/etc/debian_version"))
		require.EqualValues(t, 2, strings.Count(content, "/etc/redhat-release"))
		require.EqualValues(t, 2, strings.Count(content, "/etc/alpine-release"))
		// The request is made over HTTP, the script should contain the same
		// scheme in the URL.
		require.Contains(t, content, "stork-agent register -u http://localhost")
		require.Contains(t, content, "curl -fsS -o /tmp/isc-stork-agent.rpm \"http://localhost/assets/pkgs/isc-stork-agent.rpm\"")
		require.Contains(t, content, "curl -fsS -o /tmp/isc-stork-agent.deb \"http://localhost/assets/pkgs/isc-stork-agent.deb\"")
		require.Contains(t, content, "wget -O /tmp/isc-stork-agent.apk \"http://localhost/assets/pkgs/isc-stork-agent.apk\"")
	})

	t.Run("all packages in the package directory - HTTPS", func(t *testing.T) {
		// create all packages
		for _, extension := range []string{".deb", ".rpm", ".apk"} {
			f, err := os.Create(path.Join(packagesDir, "isc-stork-agent"+extension))
			require.NoError(t, err)
			f.Close()
			defer os.Remove(f.Name())
		}

		// change handler to use HTTPS server address
		url := url
		url.Scheme = "https"
		handler := agentInstallerMiddleware(nextHandler, url, sb.BasePath)

		// let do some request
		req := httptest.NewRequestWithContext(t.Context(), "GET", "https://localhost/stork-install-agent.sh", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		resp := w.Result()
		defer resp.Body.Close()
		contentRaw, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		content := string(contentRaw)

		require.EqualValues(t, 200, resp.StatusCode)
		require.False(t, requestReceived)
		// The request is made over HTTPS, the script should contain the same
		// scheme in the URL.
		require.Contains(t, content, "stork-agent register -u https://localhost")
		require.Contains(t, content, "curl -fsS -o /tmp/isc-stork-agent.rpm \"https://localhost/assets/pkgs/isc-stork-agent.rpm\"")
		require.Contains(t, content, "curl -fsS -o /tmp/isc-stork-agent.deb \"https://localhost/assets/pkgs/isc-stork-agent.deb\"")
		require.Contains(t, content, "wget -O /tmp/isc-stork-agent.apk \"https://localhost/assets/pkgs/isc-stork-agent.apk\"")
	})

	t.Run("unsupported request", func(t *testing.T) {
		// let request something else, it should be forwarded to nextHandler
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/api/users", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		require.True(t, requestReceived)
	})
}

// Check if the installation script is not generated from data provided by the
// user in the HTTP request (to avoid code injection).
func TestAgentInstallerMiddlewareServerAddressFromConfig(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()
	_, _ = sb.Write("assets/pkgs/isc-stork-agent.deb", "")

	requestReceived := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestReceived = true
	})

	url := url.URL{
		Scheme: "https",
		Host:   "stork.example.com:8443",
		Path:   "/subdir",
	}

	handler := agentInstallerMiddleware(nextHandler, url, sb.BasePath)

	// Act
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/stork-install-agent.sh", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	resp := w.Result()
	defer resp.Body.Close()
	require.EqualValues(t, 200, resp.StatusCode)
	require.False(t, requestReceived)

	contentRaw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	content := string(contentRaw)

	// The script should contain the server address from the configuration,
	// not from the HTTP Host header.
	require.Contains(t, content, "https://stork.example.com:8443/subdir")
	require.NotContains(t, content, "localhost")
	require.NotContains(t, content, "http://")
}

// Check if metricsMiddleware works and handles requests correctly.
func TestMetricsMiddleware(t *testing.T) {
	// Arrange
	metrics := storktest.NewFakeMetricsCollector()
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	handler := metricsMiddleware(nextHandler, metrics)

	// Act
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/metrics", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	require.EqualValues(t, 1, metrics.RequestCount)
}

// Check if metricsMiddleware returns placeholder when the endpoint is disabled.
func TestMetricsMiddlewarePlaceholder(t *testing.T) {
	// Arrange
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	handler := metricsMiddleware(nextHandler, nil)

	// Act
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/metrics", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	content, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()

	// Assert
	require.NoError(t, err)
	require.EqualValues(t, 503, resp.StatusCode)
	require.EqualValues(t, "The metrics collector endpoint is disabled.", content)
}

// Dumb response writer struct with functions to enable testing
// loggingResponseWriter.
type dumbRespWriter struct{}

func (r *dumbRespWriter) Write(b []byte) (int, error) {
	return len(b), nil
}

func (r *dumbRespWriter) WriteHeader(statusCode int) {
}

func (r *dumbRespWriter) Header() http.Header {
	return map[string][]string{}
}

// Check if helpers to logging middleware works.
func TestLoggingMiddlewareHelpers(t *testing.T) {
	lrw := &loggingResponseWriter{
		rw:           &dumbRespWriter{},
		responseData: &responseData{},
	}

	// check write
	size, err := lrw.Write([]byte("abc"))
	require.NoError(t, err)
	require.EqualValues(t, 3, size)

	// check WriteHeader
	lrw.WriteHeader(400)

	// check Header
	hdr := lrw.Header()
	require.Empty(t, hdr)

	// Flush should cause no panic.
	require.NotPanics(t, lrw.Flush)
}

// Test the file middleware. Includes the test to check if the middleware
// is not vulnerable to the Path Traversal attack used to check if a given path
// exists on the filesystem.
func TestFileServerMiddlewareExtensive(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()
	_, _ = sb.Write("restricted/secret", "password")
	_, _ = sb.Write("public/index.html", "index")
	_, _ = sb.JoinDir("public/directory")
	publicDirectory, _ := sb.Write("public/file", "open")
	publicDirectory = path.Dir(publicDirectory)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	middleware := fileServerMiddleware(nextHandler, publicDirectory)

	requestFileContent := func(path string) (string, int, error) {
		request := httptest.NewRequestWithContext(t.Context(), "GET", fmt.Sprintf("http://localhost/%s", path), nil)
		writer := httptest.NewRecorder()
		middleware.ServeHTTP(writer, request)
		response := writer.Result()
		content, err := io.ReadAll(response.Body)
		defer response.Body.Close()
		return string(content), response.StatusCode, err
	}

	t.Run("access to the public file", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("file")

		// Assert
		require.Equal(t, "open", content)
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, err)
	})

	t.Run("access to the public file with traversal", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("directory/../file")

		// Assert
		require.Equal(t, "open", content)
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, err)
	})

	t.Run("access to the public file with traversal through non-existing directory", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("non-existing/../file")

		// Assert
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, "index", content)
		require.NoError(t, err)
	})

	t.Run("access to the index", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("")

		// Assert
		require.Equal(t, "index", content)
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, err)
	})

	t.Run("access to the non-exist file", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("foobar")

		// Assert
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, "index", content)
		require.NoError(t, err)
	})

	t.Run("access to the restricted file", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("../restricted/secret")

		// Assert
		require.Equal(t, "Bad request", content)
		require.Equal(t, http.StatusBadRequest, status)
		require.NoError(t, err)
	})

	t.Run("access to the restricted directory using a relative path", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("../restricted")

		// Assert
		require.Equal(t, "Bad request", content)
		require.Equal(t, http.StatusBadRequest, status)
		require.NoError(t, err)
	})

	t.Run("access to the restricted file using a relative path", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("../restricted/secret")

		// Assert
		require.Equal(t, "Bad request", content)
		require.Equal(t, http.StatusBadRequest, status)
		require.NoError(t, err)
	})

	t.Run("access to the non-existing file with traversal", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("public/directory/../foobar")

		// Assert
		require.Equal(t, "index", content)
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, err)
	})

	t.Run("access to the restricted directory", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("../restricted")

		// Assert
		require.Equal(t, "Bad request", content)
		require.Equal(t, http.StatusBadRequest, status)
		require.NoError(t, err)
	})

	t.Run("access to the restricted non-existing file", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("../restricted/foobar")

		// Assert
		require.Equal(t, "Bad request", content)
		require.Equal(t, http.StatusBadRequest, status)
		require.NoError(t, err)
	})

	t.Run("access to the restricted non-existing file using a relative path", func(t *testing.T) {
		// Act
		content, status, err := requestFileContent("../restricted/foobar")

		// Assert
		require.Equal(t, "Bad request", content)
		require.Equal(t, http.StatusBadRequest, status)
		require.NoError(t, err)
	})
}

// Test that the trim base URL middleware is not created if the base URL is
// root or empty.
func TestTrimBaseURLMiddlewareNotApplicable(t *testing.T) {
	// Arrange
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

	t.Run("root as base URL", func(t *testing.T) {
		// Act
		middleware := trimBaseURLMiddleware(nextHandler, "/")

		// Assert
		require.Equal(t, reflect.ValueOf(nextHandler).Pointer(), reflect.ValueOf(middleware).Pointer())
	})

	t.Run("empty base URL", func(t *testing.T) {
		// Act
		middleware := trimBaseURLMiddleware(nextHandler, "")

		// Assert
		require.Equal(t, reflect.ValueOf(nextHandler).Pointer(), reflect.ValueOf(middleware).Pointer())
	})
}

// Test that the trim base URL middleware works properly.
func TestTrimBaseURLMiddleware(t *testing.T) {
	// Arrange
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	middleware := trimBaseURLMiddleware(nextHandler, "/base/")

	request := func(path string) *url.URL {
		path = strings.TrimPrefix(path, "/")
		request := httptest.NewRequestWithContext(t.Context(), "GET", fmt.Sprintf("http://localhost/%s", path), nil)
		writer := httptest.NewRecorder()
		middleware.ServeHTTP(writer, request)
		return request.URL
	}

	t.Run("no base URL in the request URL", func(t *testing.T) {
		// Act
		url := request("/foobar")

		// Assert
		require.EqualValues(t, "/foobar", url.Path)
	})

	t.Run("root as the request URL", func(t *testing.T) {
		// Act
		url := request("/")

		// Assert
		require.EqualValues(t, "/", url.Path)
	})

	t.Run("trim base URL from the request URL to root", func(t *testing.T) {
		// Act
		url := request("/base/")

		// Assert
		require.EqualValues(t, "/", url.Path)
	})

	t.Run("trim base URL from the request URL to subdirectory", func(t *testing.T) {
		// Act
		url := request("/base/endpoint")

		// Assert
		require.EqualValues(t, "/endpoint", url.Path)
	})
}

// Test that the request body size is limited by the middleware.
func TestMaxBodySizeMiddleware(t *testing.T) {
	// Arrange
	// Creates a middleware that limits the request body size to 1024 bytes.
	// Returns the created middleware and a function to get the body of the
	// incoming request.
	createMiddleware := func() (http.Handler, func() io.ReadCloser) {
		var outputRequest *http.Request
		nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			outputRequest = r
		})
		middleware := bodySizeLimiterMiddleware(nextHandler, 1024)
		return middleware, func() io.ReadCloser {
			if outputRequest == nil {
				return nil
			}
			return outputRequest.Body
		}
	}

	request := func(body string) *http.Request {
		req := httptest.NewRequestWithContext(t.Context(), "POST", "http://localhost/", strings.NewReader(body))
		return req
	}

	t.Run("request body size is within the limit", func(t *testing.T) {
		// Act
		middleware, getBody := createMiddleware()
		req := request(strings.Repeat("a", 1024))
		writer := httptest.NewRecorder()
		middleware.ServeHTTP(writer, req)

		// Assert
		resp := writer.Result()
		require.EqualValues(t, 200, resp.StatusCode)
		incomingBody := getBody()
		defer incomingBody.Close()
		_, err := io.ReadAll(incomingBody)
		require.NoError(t, err)
	})

	t.Run("request body size exceeds the limit", func(t *testing.T) {
		// Act
		middleware, getBody := createMiddleware()
		req := request(strings.Repeat("a", 1025))
		writer := httptest.NewRecorder()
		middleware.ServeHTTP(writer, req)

		// Assert
		resp := writer.Result()
		require.EqualValues(t, 200, resp.StatusCode)
		incomingBody := getBody()
		defer incomingBody.Close()
		// Check that the body is truncated to the limit.
		buffer := make([]byte, 1024)
		n, err := io.ReadAtLeast(incomingBody, buffer, 1024)
		require.NoError(t, err)
		require.EqualValues(t, 1024, n)

		// Read a byte above the content length to ensure no more data is
		// available.
		_, err = io.ReadAtLeast(incomingBody, buffer, 1)
		require.Error(t, err, "http: request body too large")
	})

	t.Run("request body size is zero", func(t *testing.T) {
		// Act
		middleware, getBody := createMiddleware()
		req := request("")
		writer := httptest.NewRecorder()
		middleware.ServeHTTP(writer, req)

		// Assert
		resp := writer.Result()
		// Zero content length is treated as an unknown content length.
		require.EqualValues(t, 200, resp.StatusCode)
		incomingBody := getBody()
		defer incomingBody.Close()
		content, err := io.ReadAll(incomingBody)
		require.NoError(t, err)
		require.Empty(t, content)
	})

	t.Run("request body is empty", func(t *testing.T) {
		// Act
		middleware, getBody := createMiddleware()
		req := httptest.NewRequestWithContext(t.Context(), "POST", "http://localhost/", nil)
		writer := httptest.NewRecorder()
		middleware.ServeHTTP(writer, req)

		// Assert
		resp := writer.Result()
		require.EqualValues(t, 200, resp.StatusCode)
		incomingBody := getBody()
		require.Equal(t, http.NoBody, incomingBody)
	})

	t.Run("request content length exceeds the limit", func(t *testing.T) {
		// Act
		middleware, getBody := createMiddleware()
		req := request("foo")
		req.ContentLength = 2048 // Set content length to 2048 bytes.
		writer := httptest.NewRecorder()
		middleware.ServeHTTP(writer, req)

		// Assert
		resp := writer.Result()
		require.EqualValues(t, 200, resp.StatusCode)
		incomingBody := getBody()
		defer incomingBody.Close()
		content, err := io.ReadAll(incomingBody)
		require.NoError(t, err)
		require.EqualValues(t, "foo", content)
	})

	t.Run("request body exceeds the limit but content length does not", func(t *testing.T) {
		// Act
		middleware, getBody := createMiddleware()
		req := request(strings.Repeat("a", 2048)) // Body is 2048 bytes.
		req.ContentLength = 1024                  // Content length is set to 1024 bytes.
		writer := httptest.NewRecorder()
		middleware.ServeHTTP(writer, req)

		// Assert
		resp := writer.Result()
		require.EqualValues(t, 200, resp.StatusCode)
		incomingBody := getBody()
		defer incomingBody.Close()
		// Check that the body is truncated to the content length.
		buffer := make([]byte, 1024)
		n, err := io.ReadAtLeast(incomingBody, buffer, 1024)

		require.NoError(t, err)
		require.EqualValues(t, 1024, n)

		// Read a byte above the content length to ensure no more data is
		// available.
		_, err = io.ReadAtLeast(incomingBody, buffer, 1)
		require.Error(t, err, "http: request body too large")
	})

	t.Run("content length is unknown", func(t *testing.T) {
		// Act
		middleware, getBody := createMiddleware()
		req := request("foo")
		req.ContentLength = -1 // Set content length to unknown.
		writer := httptest.NewRecorder()
		middleware.ServeHTTP(writer, req)

		// Assert
		resp := writer.Result()
		require.EqualValues(t, 200, resp.StatusCode)
		incomingBody := getBody()
		defer incomingBody.Close()
		content, err := io.ReadAll(incomingBody)
		require.NoError(t, err)
		require.EqualValues(t, "foo", content)
	})
}

// Check if HTTP security headers are added to the response by middleware.
func TestSecurityHeadersMiddleware(t *testing.T) {
	// Arrange
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

	// Act
	handler := securityHeadersMiddleware(nextHandler)
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/api/version", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()
	resp.Body.Close()

	// Assert
	require.Contains(t, resp.Header, "X-Frame-Options")
	require.Contains(t, resp.Header, "X-Content-Type-Options")
	require.Contains(t, resp.Header, "Strict-Transport-Security")
	require.Contains(t, resp.Header, "Content-Security-Policy")
	require.Contains(t, resp.Header.Get("X-Frame-Options"), "DENY")
	require.Contains(t, resp.Header.Get("X-Content-Type-Options"), "nosniff")
	require.Contains(t, resp.Header.Get("Strict-Transport-Security"), "max-age=")
	require.Contains(t, resp.Header.Get("Strict-Transport-Security"), "includeSubdomains")
	require.Contains(t, resp.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'")
}

// Check if crossOriginProtectionMiddleware works as expected for different Sec-Fetch-Site header combinations.
func TestCrossOriginProtectionMiddleware(t *testing.T) {
	// Arrange
	var nextCalled bool
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})
	handler := crossOriginProtectionMiddleware(nextHandler)

	t.Run("Sec-Fetch-Site same-origin in POST is allowed", func(t *testing.T) {
		// Arrange
		nextCalled = false
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/api/subnets", nil)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		w := httptest.NewRecorder()

		// Act
		handler.ServeHTTP(w, req)

		// Assert
		require.True(t, nextCalled)
		resp := w.Result()
		defer resp.Body.Close()
		require.NotEqual(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("Sec-Fetch-Site none in POST is allowed", func(t *testing.T) {
		// Arrange
		nextCalled = false
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/api/subnets", nil)
		req.Header.Set("Sec-Fetch-Site", "none")
		w := httptest.NewRecorder()

		// Act
		handler.ServeHTTP(w, req)

		// Assert
		require.True(t, nextCalled)
		resp := w.Result()
		defer resp.Body.Close()
		require.NotEqual(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("cross-site POST is blocked", func(t *testing.T) {
		// Arrange
		nextCalled = false
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/api/subnets", nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		w := httptest.NewRecorder()

		// Act
		handler.ServeHTTP(w, req)

		// Assert
		require.False(t, nextCalled)
		resp := w.Result()
		defer resp.Body.Close()
		require.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("same-site (different subdomain) POST is blocked", func(t *testing.T) {
		// Arrange
		nextCalled = false
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/api/subnets", nil)
		req.Header.Set("Sec-Fetch-Site", "same-site")
		w := httptest.NewRecorder()

		// Act
		handler.ServeHTTP(w, req)

		// Assert
		require.False(t, nextCalled)
		resp := w.Result()
		defer resp.Body.Close()
		require.Equal(t, http.StatusForbidden, resp.StatusCode)
	})
}

// Check that safe HTTP methods (GET, HEAD, OPTIONS) are always allowed by crossOriginProtectionMiddleware
// even for a cross-site request, since they are never supposed to perform any state changing action.
func TestCrossOriginProtectionMiddlewareAllowsSafeMethods(t *testing.T) {
	// Arrange
	var nextCalled bool
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})
	handler := crossOriginProtectionMiddleware(nextHandler)
	w := httptest.NewRecorder()

	// Act + Assert
	req1 := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://localhost/api/subnets", nil)
	req1.Header.Set("Sec-Fetch-Site", "cross-site")
	handler.ServeHTTP(w, req1)
	require.True(t, nextCalled)

	nextCalled = false
	req2 := httptest.NewRequestWithContext(t.Context(), http.MethodHead, "http://localhost/api/subnets", nil)
	req2.Header.Set("Sec-Fetch-Site", "cross-site")
	handler.ServeHTTP(w, req2)
	require.True(t, nextCalled)

	nextCalled = false
	req3 := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "http://localhost/api/subnets", nil)
	req3.Header.Set("Sec-Fetch-Site", "cross-site")
	handler.ServeHTTP(w, req3)
	require.True(t, nextCalled)
}

// Check the Origin/Host fallback used by crossOriginProtectionMiddleware
// when the Sec-Fetch-Site header is absent (older browsers).
func TestCrossOriginProtectionMiddlewareOriginHostFallback(t *testing.T) {
	// Arrange
	var nextCalled bool
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})
	handler := crossOriginProtectionMiddleware(nextHandler)
	w := httptest.NewRecorder()

	// Act + Assert

	// No Sec-Fetch-Site, Origin matches Host, is allowed.
	req1 := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/api/subnets", nil)
	req1.Header.Set("Origin", "http://localhost")
	handler.ServeHTTP(w, req1)
	require.True(t, nextCalled)

	// No Sec-Fetch-Site, Origin doesn't match Host, is blocked.
	nextCalled = false
	req2 := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/api/subnets", nil)
	req2.Header.Set("Origin", "http://evil.example.org")
	handler.ServeHTTP(w, req2)
	require.False(t, nextCalled)
	resp := w.Result()
	defer resp.Body.Close()
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

// Check that a non-browser client (no Sec-Fetch-Site, no Origin headers in the request),
// e.g., stork-agent plain net/http client or cURL is allowed through to any endpoint.
func TestCrossOriginProtectionMiddlewareAllowsNonBrowserClients(t *testing.T) {
	// Arrange
	var nextCalled bool
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})
	handler := crossOriginProtectionMiddleware(nextHandler)
	w := httptest.NewRecorder()

	// Act + Assert
	req1 := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/api/machines", nil)
	handler.ServeHTTP(w, req1)
	require.True(t, nextCalled)

	nextCalled = false
	req2 := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/api/machines/1/ping", nil)
	handler.ServeHTTP(w, req2)
	require.True(t, nextCalled)

	nextCalled = false
	req3 := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "http://localhost/api/daemons/1", nil)
	handler.ServeHTTP(w, req3)
	require.True(t, nextCalled)
}

// Check that path that stork-agent calls is still protected by crossOriginProtectionMiddleware
// against an actual cross-site browser request.
func TestCrossOriginProtectionMiddlewareStillBlocksBrowserCrossSiteOnAgentPaths(t *testing.T) {
	// Arrange
	var nextCalled bool
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})
	handler := crossOriginProtectionMiddleware(nextHandler)
	// POST /machines endpoint may be normally called by stork-agent plain net/http client.
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/api/machines", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(w, req)

	// Assert
	require.False(t, nextCalled)
	resp := w.Result()
	defer resp.Body.Close()
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

// Test that the authorizer returns specific error when the session manager is not available.
func TestAuthorizerNoSessionManager(t *testing.T) {
	// Create a RestAPI instance with no session manager.
	api := &RestAPI{}
	req := httptest.NewRequestWithContext(t.Context(), "GET", "http://localhost/api/subnets", nil)
	err := api.authorizer(req)
	require.ErrorIs(t, err, &authorizerErrorSessionManagerNotAvailable{})
}

// Test that the authorizer returns specific error when the user is not logged in.
func TestAuthorizerNoSession(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Create a session manager but no session.
	sessionManager, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer sessionManager.Close()

	ctx, err := sessionManager.Load(t.Context(), "")
	require.NoError(t, err)

	api := &RestAPI{
		SessionManager: sessionManager,
	}
	req := httptest.NewRequestWithContext(ctx, "GET", "http://localhost/api/subnets", nil)
	err = api.authorizer(req)
	require.ErrorIs(t, err, &authorizerErrorNotLogged{})
}

// Test that the authorizer returns specific error when the user is not authorized to access the resource.
func TestAuthorizerNoAuthorization(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	sessionManager, err := dbsession.NewSessionMgr(db, false, nil)
	require.NoError(t, err)
	defer sessionManager.Close()

	ctx, err := sessionManager.Load(t.Context(), "")
	require.NoError(t, err)

	// Log the user in.
	sessionManager.LoginHandler(ctx, &dbmodel.SystemUser{
		ID:       1024,
		Login:    "test",
		Name:     "Test",
		Lastname: "User",
		Email:    "test@example.com",
		Groups:   []*dbmodel.SystemGroup{},
	})

	api := &RestAPI{
		SessionManager: sessionManager,
	}
	req := httptest.NewRequestWithContext(ctx, "GET", "http://localhost/api/subnets", nil)
	err = api.authorizer(req)
	require.ErrorIs(t, err, &authorizerErrorNotAuthorized{})
}

// Test that the error message is correct when the user is not logged in.
func TestAuthorizerErrorNotLogged(t *testing.T) {
	err := &authorizerErrorNotLogged{}
	require.Equal(t, "user is not logged in", err.Error())
}

// Test that the error message is correct when the user is not authorized
// to access the resource.
func TestAuthorizerErrorNotAuthorized(t *testing.T) {
	err := &authorizerErrorNotAuthorized{}
	require.Equal(t, "user unauthorized", err.Error())
}

// Test that the error message is correct when the session manager is not available.
func TestAuthorizerErrorSessionManagerNotAvailable(t *testing.T) {
	err := &authorizerErrorSessionManagerNotAvailable{}
	require.Equal(t, "session manager is not available", err.Error())
}
