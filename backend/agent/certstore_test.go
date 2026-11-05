package agent

import (
	"os"
	"path"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"isc.org/stork/testutil"
	storkutil "isc.org/stork/util"
)

// Creates a new certPaths structure with paths pointed to the given directory.
func newCertPaths(dir string) certPaths {
	return certPaths{
		caPath:          filepath.Join(dir, "certs", "ca.pem"),
		certPath:        filepath.Join(dir, "certs", "cert.pem"),
		keyPath:         filepath.Join(dir, "certs", "key.pem"),
		tokenPath:       filepath.Join(dir, "tokens", "agent-token.txt"),
		fingerprintPath: filepath.Join(dir, "tokens", "server-cert.sha256"),
	}
}

// Test that the cert paths are returned properly for each type of path.
func TestCertPathsGetPathByType(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()
	certPaths := newCertPaths(sb.BasePath)

	t.Run("private key", func(t *testing.T) {
		// Act
		path, err := certPaths.getPathByType(privateKeyPathType)

		// Assert
		require.NoError(t, err)
		require.Equal(t, certPaths.keyPath, path)
	})

	t.Run("root CA", func(t *testing.T) {
		// Act
		path, err := certPaths.getPathByType(rootCAPathType)

		// Assert
		require.NoError(t, err)
		require.Equal(t, certPaths.caPath, path)
	})

	t.Run("server certificate", func(t *testing.T) {
		// Act
		path, err := certPaths.getPathByType(certPathType)

		// Assert
		require.NoError(t, err)
		require.Equal(t, certPaths.certPath, path)
	})

	t.Run("agent token", func(t *testing.T) {
		// Act
		path, err := certPaths.getPathByType(agentTokenPathType)

		// Assert
		require.NoError(t, err)
		require.Equal(t, certPaths.tokenPath, path)
	})

	t.Run("server certificate fingerprint", func(t *testing.T) {
		// Act
		path, err := certPaths.getPathByType(serverCertFingerprintPathType)

		// Assert
		require.NoError(t, err)
		require.Equal(t, certPaths.fingerprintPath, path)
	})

	t.Run("unknown type", func(t *testing.T) {
		// Act
		path, err := certPaths.getPathByType(pathType(42))

		// Assert
		require.ErrorContains(t, err, "unknown path type")
		require.Empty(t, path)
	})
}

// Test that the default GRPC store is constructed properly.
func TestNewCertStoreDefault(t *testing.T) {
	// Arrange & Act
	store := NewCertStoreDefault()

	// Assert
	require.NotNil(t, store)
	require.Len(t, store.certPaths, 2)

	// Warning: If you must change these paths, you probably do something wrong.
	// The already existing deployments depend on these paths.
	require.Equal(t, "/var/lib/stork-agent/certs/key.pem", store.certPaths[0].keyPath)
	require.Equal(t, "/var/lib/stork-agent/certs/cert.pem", store.certPaths[0].certPath)
	require.Equal(t, "/var/lib/stork-agent/certs/ca.pem", store.certPaths[0].caPath)
	require.Equal(t, "/var/lib/stork-agent/tokens/agent-token.txt", store.certPaths[0].tokenPath)
	require.Equal(t, "/var/lib/stork-agent/tokens/server-cert.sha256", store.certPaths[0].fingerprintPath)

	require.Equal(t, "/var/lib/stork-agent/server-key.pem", store.certPaths[1].keyPath)
	require.Equal(t, "/var/lib/stork-agent/server-cert.pem", store.certPaths[1].certPath)
	require.Equal(t, "/var/lib/stork-agent/root-cert.pem", store.certPaths[1].caPath)
	require.Equal(t, "/var/lib/stork-agent/token.txt", store.certPaths[1].tokenPath)
	require.Equal(t, "/var/lib/stork-agent/server-cert.sha256", store.certPaths[1].fingerprintPath)
}

// Test that the store reads and parses a proper root CA certificate.
func TestReadRootCA(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	// Act
	pool, err := store.ReadRootCA()

	// Assert
	require.NoError(t, err)
	require.NotNil(t, pool)
}

// Test that the store reads and parses a proper TLS certificate pair.
func TestReadTLSCert(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	// Act
	cert, err := store.ReadTLSCert()

	// Assert
	require.NoError(t, err)
	require.NotNil(t, cert)
}

// Test that the store reads and parses a proper agent token.
func TestReadAgentToken(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	// Act
	token, err := store.ReadToken()

	// Assert
	require.NoError(t, err)
	require.NotNil(t, token)
	require.Equal(t,
		"1800000000000000000000000000000000000000000000000000000000000000",
		token,
	)
}

// Test that the store reads and parses a proper server certificate fingerprint.
func TestReadServerCertFingerprint(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	// Act
	fingerprint, err := store.ReadServerCertFingerprint()

	// Assert
	require.NoError(t, err)
	require.NotNil(t, fingerprint)
	require.Equal(t, [32]byte{42}, fingerprint)
}

// Test that the store reads the certificate files from the secondary paths
// when the primary paths don't exist.
func TestReadFromSecondaryPaths(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()
	notExistingPath := path.Join(sb.BasePath, "not-existing")

	actualCertPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(
		certPaths{
			caPath:          actualCertPaths.caPath,
			certPath:        notExistingPath,
			keyPath:         notExistingPath,
			tokenPath:       notExistingPath,
			fingerprintPath: notExistingPath,
		},
		certPaths{
			caPath:          notExistingPath,
			certPath:        actualCertPaths.certPath,
			keyPath:         actualCertPaths.keyPath,
			tokenPath:       notExistingPath,
			fingerprintPath: notExistingPath,
		},
		certPaths{
			caPath:          notExistingPath,
			certPath:        notExistingPath,
			keyPath:         notExistingPath,
			tokenPath:       actualCertPaths.tokenPath,
			fingerprintPath: actualCertPaths.fingerprintPath,
		},
	)

	// Act
	pool, errRootCA := store.ReadRootCA()
	cert, errCert := store.ReadTLSCert()
	token, errToken := store.ReadToken()
	fingerprint, errFingerprint := store.ReadServerCertFingerprint()

	// Assert
	require.NoError(t, errRootCA)
	require.NoError(t, errCert)
	require.NoError(t, errToken)
	require.NoError(t, errFingerprint)

	require.NotNil(t, pool)
	require.NotNil(t, cert)
	require.NotNil(t, token)
	require.Equal(t,
		"1800000000000000000000000000000000000000000000000000000000000000",
		token,
	)
	require.NotNil(t, fingerprint)
	require.Equal(t, [32]byte{42}, fingerprint)
}

// Test that the store reads the last specified path when the same type of path
// is specified multiple times.
func TestReadDuplicatedPaths(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()

	certPathsPrimary, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()

	certPathsSecondary, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()

	store := newCertStore(
		certPaths{
			caPath:          certPathsPrimary.caPath,
			certPath:        certPathsPrimary.certPath,
			keyPath:         certPathsPrimary.keyPath,
			tokenPath:       certPathsPrimary.tokenPath,
			fingerprintPath: certPathsPrimary.fingerprintPath,
		},
		certPaths{
			caPath:          certPathsSecondary.caPath,
			certPath:        certPathsSecondary.certPath,
			keyPath:         certPathsSecondary.keyPath,
			tokenPath:       certPathsSecondary.tokenPath,
			fingerprintPath: certPathsSecondary.fingerprintPath,
		},
	)

	storePrimary := newCertStore(certPathsPrimary)
	storeSecondary := newCertStore(certPathsSecondary)

	// Act
	pool, err := store.ReadRootCA()

	// Assert
	require.NoError(t, err)
	require.NotNil(t, pool)

	primaryPool, _ := storePrimary.ReadRootCA()
	secondaryPool, _ := storeSecondary.ReadRootCA()

	require.False(t, primaryPool.Equal(pool))
	require.True(t, secondaryPool.Equal(pool))
}

// Test that the performing the key regeneration changes the content of the
// key file and removes other store files.
func TestCreateKey(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	initialKey, _ := os.ReadFile(certPaths.keyPath)

	// Act
	err := store.CreateKey()

	// Assert
	require.NoError(t, err)
	actualHash, _ := os.ReadFile(certPaths.keyPath)
	require.NotEqual(t, initialKey, actualHash)
	require.NoFileExists(t, certPaths.certPath)
	require.NoFileExists(t, certPaths.caPath)
	require.NoFileExists(t, certPaths.tokenPath)
}

// Test that the generating CSR works properly.
func TestGenerateCSR(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	testCases := []string{"hostname", "10.0.0.1"}
	for _, testCase := range testCases {
		t.Run(testCase, func(t *testing.T) {
			// Act
			csr, fingerprint, err := store.GenerateCSR(testCase)

			// Assert
			require.NoError(t, err)
			require.NotNil(t, csr)
			require.NotNil(t, fingerprint)
		})
	}
}

// Test that the generating CSR fails if the private key is missing.
func TestGenerateCSRForMissingPrivateKey(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	_ = os.Remove(certPaths.keyPath)
	store := newCertStore(certPaths)

	// Act
	csr, _, err := store.GenerateCSR("foobar")

	// Assert
	require.ErrorContains(t, err, "could not read the private key")
	require.ErrorContains(t, err, "file does not exist")
	require.Nil(t, csr)
}

// Test that the fingerprint is saved properly into the agent token file.
func TestWriteFingerprintAsToken(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	var fingerprint [32]byte
	for i := 0; i < len(fingerprint); i++ {
		fingerprint[i] = byte(i)
	}
	expectedToken := storkutil.BytesToHex(fingerprint[:])

	// Act
	err := store.WriteFingerprintAsToken(fingerprint)

	// Assert
	require.NoError(t, err)
	actualTokenRaw, err := os.ReadFile(certPaths.tokenPath)
	require.NoError(t, err)
	require.Equal(t, expectedToken, string(actualTokenRaw))
}

// Test that the root CA file in the PEM format is saved properly.
func TestWriteRootCAPEM(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)
	pem, _ := os.ReadFile(certPaths.caPath)

	// Act
	err := store.WriteRootCAPEM(pem)

	// Assert
	require.NoError(t, err)
}

// Test that the invalid root CA file cannot be saved.
func TestWriteRootCAPEMInvalid(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	// Act
	err := store.WriteRootCAPEM([]byte("invalid"))

	// Assert
	require.ErrorContains(t, err, "content is invalid")
}

// Test that the certificate file in the PEM format is saved properly.
func TestWriteCertPEM(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)
	pem, _ := os.ReadFile(certPaths.certPath)

	// Act
	err := store.WriteCertPEM(pem)

	// Assert
	require.NoError(t, err)
}

// Test that the invalid certificate file cannot be saved.
func TestWriteCertPEMInvalid(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	// Act
	err := store.WriteCertPEM([]byte("invalid"))

	// Assert
	require.ErrorContains(t, err, "content is invalid")
}

// Test that the server certificate fingerprint is saved properly.
func TestWriteServerCertFingerprint(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)
	fingerprint := [32]byte{42, 42, 42}

	// Act
	err := store.WriteServerCertFingerprint(fingerprint)

	// Assert
	require.NoError(t, err)
	savedFingerprint, _ := store.ReadServerCertFingerprint()
	require.Equal(t, fingerprint, savedFingerprint)
}

// Test that the files are written only into the primary paths. The files
// from the secondary paths should be removed.
func TestWriteToCertStoreWithSecondaryPaths(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()
	notExistingPath := path.Join(sb.BasePath, "not-existing")
	targetPaths := newCertPaths(path.Join(sb.BasePath, "target"))

	actualCertPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(
		targetPaths,
		certPaths{
			caPath:          actualCertPaths.caPath,
			certPath:        notExistingPath,
			keyPath:         notExistingPath,
			tokenPath:       notExistingPath,
			fingerprintPath: notExistingPath,
		},
		certPaths{
			caPath:          notExistingPath,
			certPath:        actualCertPaths.certPath,
			keyPath:         actualCertPaths.keyPath,
			tokenPath:       notExistingPath,
			fingerprintPath: notExistingPath,
		},
		certPaths{
			caPath:          notExistingPath,
			certPath:        notExistingPath,
			keyPath:         notExistingPath,
			tokenPath:       actualCertPaths.tokenPath,
			fingerprintPath: actualCertPaths.fingerprintPath,
		},
	)

	caPEM, _ := os.ReadFile(actualCertPaths.caPath)
	certPEM, _ := os.ReadFile(actualCertPaths.certPath)
	keyPEM, _ := os.ReadFile(actualCertPaths.keyPath)
	tokenPEM, _ := os.ReadFile(actualCertPaths.tokenPath)

	// Act
	caErr := store.WriteRootCAPEM(caPEM)
	certErr := store.WriteCertPEM(certPEM)
	keyErr := store.writePrivateKey(keyPEM)
	tokenErr := store.writeAgentToken(tokenPEM)

	// Assert
	require.NoError(t, caErr)
	require.NoError(t, certErr)
	require.NoError(t, keyErr)
	require.NoError(t, tokenErr)

	require.FileExists(t, targetPaths.caPath)
	require.FileExists(t, targetPaths.certPath)
	require.FileExists(t, targetPaths.keyPath)
	require.FileExists(t, targetPaths.tokenPath)
	// The fingerprint file is not rewritten in this test.
	require.NoFileExists(t, targetPaths.fingerprintPath)

	require.NoFileExists(t, actualCertPaths.caPath)
	require.NoFileExists(t, actualCertPaths.certPath)
	require.NoFileExists(t, actualCertPaths.keyPath)
	require.NoFileExists(t, actualCertPaths.tokenPath)
	require.FileExists(t, actualCertPaths.fingerprintPath)
}

// Test that the store writes the files into the primary paths and removes
// the files from the secondary paths even if the files exist for primary
// and secondary paths both.
func TestWriteDuplicatedPaths(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()

	targetPaths := newCertPaths(filepath.Join(sb.BasePath, "target"))

	certPathsFirst, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()

	certPathsSecond, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()

	store := newCertStore(
		targetPaths,
		certPaths{
			caPath:          certPathsFirst.caPath,
			certPath:        certPathsFirst.certPath,
			keyPath:         certPathsFirst.keyPath,
			tokenPath:       certPathsFirst.tokenPath,
			fingerprintPath: certPathsFirst.fingerprintPath,
		},
		certPaths{
			caPath:          certPathsSecond.caPath,
			certPath:        certPathsSecond.certPath,
			keyPath:         certPathsSecond.keyPath,
			tokenPath:       certPathsSecond.tokenPath,
			fingerprintPath: certPathsSecond.fingerprintPath,
		},
	)

	caPEM, _ := os.ReadFile(certPathsFirst.caPath)
	certPEM, _ := os.ReadFile(certPathsFirst.certPath)
	keyPEM, _ := os.ReadFile(certPathsFirst.keyPath)
	tokenBytes, _ := os.ReadFile(certPathsFirst.tokenPath)

	// Act
	errCA := store.WriteRootCAPEM(caPEM)
	errCert := store.WriteCertPEM(certPEM)
	errKey := store.writePrivateKey(keyPEM)
	errToken := store.writeAgentToken(tokenBytes)
	errFingerprint := store.WriteServerCertFingerprint([32]byte{42})

	// Assert
	require.NoError(t, errCA)
	require.NoError(t, errCert)
	require.NoError(t, errKey)
	require.NoError(t, errToken)
	require.NoError(t, errFingerprint)

	require.FileExists(t, targetPaths.caPath)
	require.FileExists(t, targetPaths.certPath)
	require.FileExists(t, targetPaths.keyPath)
	require.FileExists(t, targetPaths.tokenPath)
	require.FileExists(t, targetPaths.fingerprintPath)

	require.NoFileExists(t, certPathsFirst.caPath)
	require.NoFileExists(t, certPathsFirst.certPath)
	require.NoFileExists(t, certPathsFirst.keyPath)
	require.NoFileExists(t, certPathsFirst.tokenPath)
	require.NoFileExists(t, certPathsFirst.fingerprintPath)

	require.NoFileExists(t, certPathsSecond.caPath)
	require.NoFileExists(t, certPathsSecond.certPath)
	require.NoFileExists(t, certPathsSecond.keyPath)
	require.NoFileExists(t, certPathsSecond.tokenPath)
	require.NoFileExists(t, certPathsSecond.fingerprintPath)
}

// Test that the cert store is recognized as valid if all certificate files
// are valid.
func TestCertStoreIsValid(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	// Act
	err := store.IsValid()

	// Assert
	require.NoError(t, err)
}

// Test that the cert store is recognized as valid if all certificate files
// are valid even if the secondary paths are used.
func TestCertStoreIsValidWithSecondaryPaths(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()
	notExistingPath := path.Join(sb.BasePath, "not-existing")

	actualCertPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(
		certPaths{
			caPath:          actualCertPaths.caPath,
			certPath:        notExistingPath,
			keyPath:         notExistingPath,
			tokenPath:       notExistingPath,
			fingerprintPath: notExistingPath,
		},
		certPaths{
			caPath:          notExistingPath,
			certPath:        actualCertPaths.certPath,
			keyPath:         actualCertPaths.keyPath,
			tokenPath:       notExistingPath,
			fingerprintPath: notExistingPath,
		},
		certPaths{
			caPath:          notExistingPath,
			certPath:        notExistingPath,
			keyPath:         notExistingPath,
			tokenPath:       actualCertPaths.tokenPath,
			fingerprintPath: actualCertPaths.fingerprintPath,
		},
	)

	// Act
	err := store.IsValid()

	// Assert
	require.NoError(t, err)
}

// Test that the cert store is not recognized as valid if any cert file is missing.
func TestCertStoreIsNotValidForMissingFiles(t *testing.T) {
	// Arrange
	pathGetters := map[string]func(s *CertStore) string{
		"key":                func(s *CertStore) string { return s.certPaths[0].keyPath },
		"cert":               func(s *CertStore) string { return s.certPaths[0].certPath },
		"root CA":            func(s *CertStore) string { return s.certPaths[0].caPath },
		"token":              func(s *CertStore) string { return s.certPaths[0].tokenPath },
		"server fingerprint": func(s *CertStore) string { return s.certPaths[0].fingerprintPath },
	}
	for label, pathGetter := range pathGetters {
		t.Run(label, func(t *testing.T) {
			certPaths, teardown, _ := GenerateSelfSignedCerts()
			defer teardown()
			store := newCertStore(certPaths)
			_ = os.Remove(pathGetter(store))

			// Act
			err := store.IsValid()

			// Assert
			require.ErrorContains(t, err, "store is not valid")
		})
	}
}

// Test that the cert store is recognized as empty if all cert files don't
// exist.
func TestCertStoreIsEmpty(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()

	certPaths := newCertPaths(sb.BasePath)
	store := newCertStore(certPaths)

	// Act
	isEmpty, err := store.IsEmpty()

	// Assert
	require.NoError(t, err)
	require.True(t, isEmpty)
}

// Test that the cert store is recognized as empty if all cert files don't
// exist even if the secondary paths are used.
func TestCertStoreIsEmptyWithSecondaryPaths(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()
	notExistingPath := path.Join(sb.BasePath, "not-existing")

	actualCertPaths := newCertPaths(sb.BasePath)
	store := newCertStore(
		certPaths{
			caPath:          actualCertPaths.caPath,
			certPath:        notExistingPath,
			keyPath:         notExistingPath,
			tokenPath:       notExistingPath,
			fingerprintPath: notExistingPath,
		},
		certPaths{
			caPath:          notExistingPath,
			certPath:        actualCertPaths.certPath,
			keyPath:         actualCertPaths.keyPath,
			tokenPath:       notExistingPath,
			fingerprintPath: notExistingPath,
		},
		certPaths{
			caPath:          notExistingPath,
			certPath:        notExistingPath,
			keyPath:         notExistingPath,
			tokenPath:       actualCertPaths.tokenPath,
			fingerprintPath: actualCertPaths.fingerprintPath,
		},
	)

	// Act
	isEmpty, err := store.IsEmpty()

	// Assert
	require.NoError(t, err)
	require.True(t, isEmpty)
}

// Test that the cert store is not recognized as empty is any cert file exists.
func TestCertStoreIsNotEmpty(t *testing.T) {
	// Arrange
	_, thisFilePath, _, ok := runtime.Caller(0)
	require.True(t, ok)

	sb := testutil.NewSandbox()
	defer sb.Close()

	certPaths := newCertPaths(sb.BasePath)

	pathPointers := map[string]*string{
		"key":                &certPaths.keyPath,
		"root CA":            &certPaths.caPath,
		"cert":               &certPaths.certPath,
		"token":              &certPaths.tokenPath,
		"server fingerprint": &certPaths.fingerprintPath,
	}

	for label, pathPointer := range pathPointers {
		t.Run(label, func(t *testing.T) {
			*pathPointer = thisFilePath

			store := newCertStore(certPaths)

			// Act
			isEmpty, err := store.IsEmpty()

			// Assert
			require.NoError(t, err)
			require.False(t, isEmpty)
		})
	}
}

// Test that the cert store is not recognized as empty is any cert file exists
// when the secondary paths are used.
func TestCertStoreIsNotEmptyWithSecondaryPaths(t *testing.T) {
	// Arrange
	_, thisFilePath, _, ok := runtime.Caller(0)
	require.True(t, ok)

	sb := testutil.NewSandbox()
	defer sb.Close()
	notExistingPath := path.Join(sb.BasePath, "not-existing")

	actualCertPaths := newCertPaths(sb.BasePath)

	pathPointers := map[string]*string{
		"key":                &actualCertPaths.keyPath,
		"root CA":            &actualCertPaths.caPath,
		"cert":               &actualCertPaths.certPath,
		"token":              &actualCertPaths.tokenPath,
		"server fingerprint": &actualCertPaths.fingerprintPath,
	}

	for label, pathPointer := range pathPointers {
		t.Run(label, func(t *testing.T) {
			*pathPointer = thisFilePath

			store := newCertStore(
				certPaths{
					caPath:          actualCertPaths.caPath,
					certPath:        notExistingPath,
					keyPath:         notExistingPath,
					tokenPath:       notExistingPath,
					fingerprintPath: notExistingPath,
				},
				certPaths{
					caPath:          notExistingPath,
					certPath:        actualCertPaths.certPath,
					keyPath:         actualCertPaths.keyPath,
					tokenPath:       notExistingPath,
					fingerprintPath: notExistingPath,
				},
				certPaths{
					caPath:          notExistingPath,
					certPath:        notExistingPath,
					keyPath:         notExistingPath,
					tokenPath:       actualCertPaths.tokenPath,
					fingerprintPath: actualCertPaths.fingerprintPath,
				},
			)

			// Act
			isEmpty, err := store.IsEmpty()

			// Assert
			require.NoError(t, err)
			require.False(t, isEmpty)
		})
	}
}

// Test that the server cert fingerprint is removed properly.
func TestRemoveServerCertFingerprint(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	// Act
	// The fingerprint file exists.
	errExists := store.RemoveServerCertFingerprint()
	// The fingerprint file does not exist. Removing it should not cause an
	// error.
	errNotExists := store.RemoveServerCertFingerprint()

	// Assert
	require.NoError(t, errExists)
	require.NoError(t, errNotExists)
}

// Test that the fingerprint of the CA certificate is read properly.
func TestReadCACertFingerprint(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	// Act
	actualFingerprint, err := store.ReadRootCAFingerprint()

	// Assert
	require.NoError(t, err)
	require.NotEqual(t, [32]byte{}, actualFingerprint)
}

// Test that the fingerprint is zero if the CA certificate is missing.
func TestReadCACertFingerprintForMissingCA(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	sb := testutil.NewSandbox()
	defer sb.Close()

	certPaths.caPath = path.Join(sb.BasePath, "root-ca-not-exists.pem")
	store := newCertStore(certPaths)

	// Act
	fingerprint, err := store.ReadRootCAFingerprint()

	// Assert
	require.NoError(t, err)
	require.Equal(t, [32]byte{}, fingerprint)
}

// Test that the fingerprint cannot be read from the invalid CA cert.
func TestReadCACertFingerprintForInvalidCA(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)
	_ = os.WriteFile(certPaths.caPath, []byte("invalid"), 0o644)

	// Act
	fingerprint, err := store.ReadRootCAFingerprint()

	// Assert
	require.ErrorContains(t, err, "could not calculate fingerprint for Root CA cert")
	require.Zero(t, fingerprint)
}

// Test that the existence of the server certificate fingerprint file is
// recognized properly.
func TestIsServerCertFingerprintFileExist(t *testing.T) {
	// Arrange
	certPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()
	store := newCertStore(certPaths)

	t.Run("exists", func(t *testing.T) {
		// Act
		exists, err := store.IsServerCertFingerprintFileExist()

		// Assert
		require.NoError(t, err)
		require.True(t, exists)
	})

	t.Run("not exists", func(t *testing.T) {
		// Arrange
		_ = os.Remove(certPaths.fingerprintPath)

		// Act
		exists, err := store.IsServerCertFingerprintFileExist()

		// Assert
		require.NoError(t, err)
		require.False(t, exists)
	})
}
