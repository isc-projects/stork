package restservice

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"text/template"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"isc.org/stork/server/auth"
	dbsession "isc.org/stork/server/database/session"
	"isc.org/stork/server/eventcenter"
	"isc.org/stork/server/metrics"
)

var (
	_ http.Flusher        = (*loggingResponseWriter)(nil)
	_ http.ResponseWriter = (*loggingResponseWriter)(nil)
)

// An error indicating that the user is not logged in.
type authorizerErrorNotLogged struct{}

func (e *authorizerErrorNotLogged) Error() string {
	return "user is not logged in"
}

// An error indicating that the user is not authorized to access
// the resource.
type authorizerErrorNotAuthorized struct{}

func (e *authorizerErrorNotAuthorized) Error() string {
	return "user unauthorized"
}

// An error indicating that the session manager is not available.
type authorizerErrorSessionManagerNotAvailable struct{}

func (e *authorizerErrorSessionManagerNotAvailable) Error() string {
	return "session manager is not available"
}

// Struct for holding response details.
type responseData struct {
	status int
	size   int
}

// Our http.ResponseWriter implementation.
type loggingResponseWriter struct {
	rw           http.ResponseWriter // compose original http.ResponseWriter
	responseData *responseData
}

// http.ResponseWriter Write implementation wrapper that captures size
// of the response.
func (r *loggingResponseWriter) Write(b []byte) (int, error) {
	// write response using original http.ResponseWriter
	size, err := r.rw.Write(b)
	// capture size
	r.responseData.size += size
	return size, err
}

// http.ResponseWriter WriteHeader implementation wrapper
// that captures status code of the response.
func (r *loggingResponseWriter) WriteHeader(statusCode int) {
	// write status code using original http.ResponseWriter
	r.rw.WriteHeader(statusCode)
	// capture status code
	r.responseData.status = statusCode
}

// http.ResponseWriter Header implementation wrapper
// that returns the header.
func (r *loggingResponseWriter) Header() http.Header {
	return r.rw.Header()
}

// http.Flusher implementation wrapper.
func (r *loggingResponseWriter) Flush() {
	if flusher, ok := r.rw.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Install a middleware that traces ReST calls using logrus.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: consider using util.FormatRemoteAddress
		remoteAddr := r.RemoteAddr
		if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
			remoteAddr = realIP
		}
		entry := log.WithFields(log.Fields{
			"path":   r.RequestURI,
			"method": r.Method,
			"remote": remoteAddr,
		})

		responseData := &responseData{
			status: 0,
			size:   0,
		}
		lrw := &loggingResponseWriter{
			rw:           w, // compose original http.ResponseWriter
			responseData: responseData,
		}

		entry.Info("HTTP request incoming")

		start := time.Now()

		next.ServeHTTP(lrw, r)

		duration := time.Since(start)

		entry = entry.WithFields(log.Fields{
			"status":      responseData.status,
			"text_status": http.StatusText(responseData.status),
			"took":        duration,
			"size":        responseData.size,
		})
		entry.Info("HTTP request served")
	})
}

// Install a middleware that is serving static files for UI
// and assets/pkgs content ie. stork rpm and deb packages.
func fileServerMiddleware(next http.Handler, staticFilesDir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api") || r.URL.Path == "/swagger.json" {
			// Serve API request.
			next.ServeHTTP(w, r)
		} else {
			// The "r.URL.Path" is provided by the user and must be treated as
			// untrusted. Otherwise, it can be used to perform the Path
			// Traversal attack.
			// We use the os.Root helper to prevent attacker from providing a
			// path that points outside the static files directory. We call it
			// to check if the file exists and is accessible. If it it doesn't
			// exist, is unavailable or is outside of the static files
			// directory, we return without serving the file.
			// The verified path is passed to the "http.FileServer" that
			// additionally sanitizes the path on its own.
			staticRoot, err := os.OpenRoot(staticFilesDir)
			if err != nil {
				log.WithError(err).Errorf("Cannot open static files directory '%s'", staticFilesDir)
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, "Internal server error")
				return
			}
			defer staticRoot.Close()

			// The URL.Path is always starting with "/", so we trim it to get
			// a relative path to the static files directory.
			resourcePath := strings.TrimPrefix(r.URL.Path, "/")
			if resourcePath == "" {
				resourcePath = "index.html"
			}

			stat, err := staticRoot.Stat(resourcePath)
			switch {
			case os.IsNotExist(err):
				// The static-page-content subdirectory contains optional files that
				// can hold html to be embedded in different components. It is not an
				// error if these files do not exist. We return HTTP NoContent status
				// to indicate that the requested file does not exist.
				if strings.HasPrefix(resourcePath, "assets/static-page-content") {
					w.WriteHeader(http.StatusNoContent)
				} else {
					// Modify the request URL to point to index.html. The
					// http.ServerFile validates not only the provided path but
					// also the r.URL.Path, so we need to modify it to prevent
					// the file server from returning an error if the path
					// contains path traversal characters.
					// Note that we cannot set the r.URL.Path to "index.html"
					// because the http.ServerFile handles this path
					// differently and generate HTTP 301 Moved Permanently
					// response instead of serving the file.
					r.URL.Path = path.Clean(r.URL.Path)

					// If file does not exist then return content of index.html.
					http.ServeFile(w, r, path.Join(staticFilesDir, "index.html"))
				}
			case err != nil:
				// If there is an error other than file not existing, return
				// non-success status.
				log.WithError(err).Error("Cannot serve the requested file")
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, "Bad request")
			case stat.IsDir():
				r.URL.Path = path.Clean(r.URL.Path)
				// If the path is a directory, return content of index.html.
				http.ServeFile(w, r, path.Join(staticFilesDir, "index.html"))
			default:
				// If file exists then serve it.
				http.FileServer(http.Dir(staticFilesDir)).ServeHTTP(w, r)
			}
		}
	})
}

// Install a middleware that is serving `server-sent events` (SSE).
// It loads the session into the request context if session manager is set.
// The user must be already authenticated to subscribe to the SSE stream.
func sseMiddleware(next http.Handler, sessionManager *dbsession.SessionMgr, eventCenter eventcenter.EventCenter) http.Handler {
	var sseHandler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := authorize(sessionManager, r); err != nil {
			var (
				notLogged     authorizerErrorNotLogged
				notAuthorized authorizerErrorNotAuthorized
			)
			switch {
			case errors.Is(err, &notLogged):
				w.WriteHeader(http.StatusUnauthorized)
				return
			case errors.Is(err, &notAuthorized):
				w.WriteHeader(http.StatusForbidden)
				return
			default:
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		eventCenter.ServeHTTP(w, r, sessionManager.GetToken(r.Context()))
	})
	if sessionManager != nil {
		sseHandler = sessionManager.SessionMiddleware(sseHandler)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sse" && !strings.HasPrefix(r.URL.Path, "/sse/") {
			next.ServeHTTP(w, r)
			return
		}
		sseHandler.ServeHTTP(w, r)
	})
}

// Install a middleware that is serving Agent installer.
// Accepts a server address that should be a full URL to the Stork server
// (including scheme, port, and optionally a URL segment if Stork is served
// from a subdirectory) and a directory where static files are stored.
func agentInstallerMiddleware(next http.Handler, serverAddress url.URL, staticFilesDir string) http.Handler {
	// Agent installer as Bash script.
	const agentInstallerScript = `#!/bin/sh
set -e -x

rm -f /tmp/isc-stork-agent.{deb,rpm,apk}

{{ if .DebPath }}
if [ -e /etc/debian_version ]; then
    curl -fsS -o /tmp/isc-stork-agent.deb "{{.DebPath}}"
    DEBIAN_FRONTEND=noninteractive dpkg -i --force-confold /tmp/isc-stork-agent.deb
fi
{{ end }}
{{ if .ApkPath }}
if [ -e /etc/alpine-release ]; then
	wget -O /tmp/isc-stork-agent.apk "{{.ApkPath}}"
	apk add --allow-untrusted --no-cache --no-network /tmp/isc-stork-agent.apk
fi
{{ end }}
{{ if .RpmPath }}
if [ -e /etc/redhat-release ]; then
    curl -fsS -o /tmp/isc-stork-agent.rpm "{{.RpmPath}}"
    yum install -y /tmp/isc-stork-agent.rpm
fi
{{ end }}

if [ -e /etc/debian_version ] || [ -e /etc/redhat-release ]; then
	systemctl daemon-reload
	systemctl enable isc-stork-agent
	systemctl stop isc-stork-agent
	su stork-agent -s /bin/sh -c 'stork-agent register -u {{.ServerAddress}}'
	systemctl start isc-stork-agent
	systemctl status isc-stork-agent
fi

if [ -e /etc/alpine-release ]; then
	rc-update add isc-stork-agent
	rc-service --ifstarted isc-stork-agent stop
	su stork-agent -s /bin/sh -c 'stork-agent register -u {{.ServerAddress}}'
	rc-service isc-stork-agent start
	rc-service isc-stork-agent status
fi
`

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/stork-install-agent.sh") {
			pkgsRelativeDir := "assets/pkgs"
			pkgsDir := path.Join(staticFilesDir, pkgsRelativeDir)
			files, err := os.ReadDir(pkgsDir)
			if err != nil {
				msg := fmt.Sprintf("Problem reading '%s' directory with packages\n", pkgsDir)
				log.WithError(err).Error(msg)
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, msg)
				return
			}

			packageExtensions := []string{".deb", ".rpm", ".apk"}
			packageFiles := map[string]string{}
			for _, f := range files {
				if !strings.HasPrefix(f.Name(), "isc-stork-agent") {
					continue
				}

				for _, extension := range packageExtensions {
					if strings.HasSuffix(f.Name(), extension) {
						packageFiles[extension] = path.Join(pkgsRelativeDir, f.Name())
					}
				}
			}

			if len(packageFiles) == 0 {
				msg := fmt.Sprintf(
					"Cannot find any agent package in '%s' directory. You "+
						"must download the Stork agent packages from "+
						"CloudSmith and put them in that directory to make "+
						"stork-install-agent.sh work.\n",
					pkgsDir,
				)
				log.Error(msg)
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, msg)
				return
			} else if len(packageFiles) < len(packageExtensions) {
				var availableExtensions []string
				for extension := range packageFiles {
					availableExtensions = append(availableExtensions, extension)
				}

				log.Warningf(
					"Not all supported stork-agent package types are "+
						"available for the agent installation using a server "+
						"token. It will cause the agent installation errors "+
						"on the systems using packages other than these: %s",
					strings.Join(availableExtensions, ", "),
				)
			}

			data := map[string]string{
				"ServerAddress": serverAddress.String(),
			}

			for extension, path := range packageFiles {
				key := strings.TrimLeft(extension, ".")
				key = strings.ToUpper(key[0:1]) + key[1:] + "Path"
				data[key] = serverAddress.JoinPath(path).String()
			}

			t := template.Must(template.New("script").Parse(agentInstallerScript))
			err = t.Execute(w, data)
			if err != nil {
				msg := "Problem preparing install script"
				log.WithError(err).Error(msg)
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, msg)
				return
			}
		} else {
			// pass request to another handler
			next.ServeHTTP(w, r)
		}
	})
}

// Metric collector middleware that handles the metric endpoint.
func metricsMiddleware(next http.Handler, collector metrics.Collector) http.Handler {
	var handler http.Handler
	if collector != nil {
		// Proper handler
		handler = collector.GetHTTPHandler(next)
	} else {
		// Placeholder handler
		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
			help := "The metrics collector endpoint is disabled."
			_, _ = w.Write([]byte(help))
		})
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/metrics") {
			handler.ServeHTTP(w, r)
		} else {
			// pass request to another handler
			next.ServeHTTP(w, r)
		}
	})
}

// Middleware that trims the base URL from the request URL.
func trimBaseURLMiddleware(next http.Handler, baseURL string) http.Handler {
	if baseURL == "" || baseURL == "/" {
		// Nothing to do.
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path
		if !strings.HasPrefix(urlPath, "/") {
			urlPath = "/" + urlPath
		}
		if strings.HasPrefix(urlPath, baseURL) {
			urlPath = "/" + urlPath[len(baseURL):]
		}
		r.URL.Path = urlPath

		next.ServeHTTP(w, r)
	})
}

// Middleware that limits request body size.
// It is used to prevent DoS attacks by limiting the number of bytes received
// in the incoming HTTP requests. Accepts a maximum body size in bytes.
// The requests can have a body of any size, but if the server will try to
// read more bytes than the maximum body size, it will return an HTTP 413
// Entity Too Large status code.
// If the maximum body size is less than or equal to zero, the middleware is
// skipped.
func bodySizeLimiterMiddleware(next http.Handler, maxBodySize int64) http.Handler {
	if maxBodySize <= 0 {
		// No limit, so we can skip the middleware.
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body == nil || r.Body == http.NoBody {
			// No body.
			next.ServeHTTP(w, r)
			return
		}

		// Limit the body to the maximum value.
		r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)

		next.ServeHTTP(w, r)
	})
}

// Middleware that adds HTTP security headers to HTTP responses from the server.
func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Frame-Options", "DENY")
		w.Header().Add("X-Content-Type-Options", "nosniff")
		w.Header().Add("Strict-Transport-Security", "max-age=31536000; includeSubdomains")
		w.Header().Add("Content-Security-Policy", "frame-ancestors 'none';")

		next.ServeHTTP(w, r)
	})
}

// Middleware that provides cross-site/cross-origin request forgery (CSRF/CORF) protection
// using the builtin http.CrossOriginProtection from the Go standard library.
func crossOriginProtectionMiddleware(next http.Handler) http.Handler {
	cop := http.NewCrossOriginProtection()
	cop.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		msg := "CSRF/cross-origin protection check failed - request was blocked"
		log.WithFields(log.Fields{
			"origin":         r.Header.Get("Origin"),
			"sec-fetch-site": r.Header.Get("Sec-Fetch-Site"),
		}).Error(msg)
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, msg)
	}))
	return cop.Handler(next)
}

// Global middleware function provides a common place to setup middlewares for
// the server. It is invoked before everything.
func (r *RestAPI) GlobalMiddleware(handler http.Handler, serverAddress url.URL, staticFilesDir string, eventCenter eventcenter.EventCenter, maxBodySize int64) http.Handler {
	// last handler is executed first for incoming request
	handler = fileServerMiddleware(handler, staticFilesDir)
	handler = agentInstallerMiddleware(handler, serverAddress, staticFilesDir)
	handler = sseMiddleware(handler, r.SessionManager, eventCenter)
	handler = metricsMiddleware(handler, r.MetricsCollector)
	handler = r.OIDCControl.Middleware(handler)
	handler = crossOriginProtectionMiddleware(handler)
	handler = trimBaseURLMiddleware(handler, serverAddress.Path)
	handler = bodySizeLimiterMiddleware(handler, maxBodySize)
	handler = securityHeadersMiddleware(handler)
	handler = loggingMiddleware(handler)
	return handler
}

// Inner middleware function provides a common place to setup middlewares for
// the server. It is invoked after routing but before authentication, binding and validation.
func (r *RestAPI) innerMiddleware(handler http.Handler) http.Handler {
	// last handler is executed first for incoming request
	handler = r.SessionManager.SessionMiddleware(handler)
	return handler
}

// Checks if the user is logged in and authorized to access the system (has a session).
// It takes the session manager as a parameter.
func authorize(sessionManager *dbsession.SessionMgr, req *http.Request) error {
	if sessionManager == nil {
		return &authorizerErrorSessionManagerNotAvailable{}
	}
	ok, u := sessionManager.Logged(req.Context())
	if !ok {
		return &authorizerErrorNotLogged{}
	}
	ok, _ = auth.Authorize(u, req)
	if !ok {
		return &authorizerErrorNotAuthorized{}
	}
	return nil
}

// Checks if the user is authorized to access the system (has a session).
// It uses the session manager from the RestAPI instance.
func (r *RestAPI) authorizer(req *http.Request) error {
	return authorize(r.SessionManager, req)
}
