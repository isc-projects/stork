package agent

import (
	"io"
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

// Test that the slice of paths of cert paths is returned properly.
func TestCertPathsGetAll(t *testing.T) {
	// Arrange
	paths := certPaths{
		caPath:          "ca",
		certPath:        "cert",
		keyPath:         "key",
		tokenPath:       "token",
		fingerprintPath: "fingerprint",
	}

	// Act
	pathSlice := paths.getAll()

	// Assert
	require.Equal(t, []string{"ca", "cert", "key", "token", "fingerprint"}, pathSlice)
}

// Test that the default cert pats are correct.
func TestNewCertPathsDefault(t *testing.T) {
	// Arrange & Act
	paths := newCertPathsDefault()

	// Assert
	// Warning: If you must change these paths, you probably do something wrong.
	// The already existing deployments depend on these paths.
	require.Equal(t, "/var/lib/stork-agent/certs/ca.pem", paths.caPath)
	require.Equal(t, "/var/lib/stork-agent/certs/cert.pem", paths.certPath)
	require.Equal(t, "/var/lib/stork-agent/certs/key.pem", paths.keyPath)
	require.Equal(t, "/var/lib/stork-agent/tokens/agent-token.txt", paths.tokenPath)
	require.Equal(t, "/var/lib/stork-agent/tokens/server-cert.sha256", paths.fingerprintPath)
}

// Test that the 2.6.0 cert paths are correct.
func TestNewCertPaths2_6_0(t *testing.T) {
	// Arrange & Act
	paths := newCertPaths2_6_0()

	// Assert
	// Warning: If you must change these paths, you probably do something wrong.
	// The already existing deployments depend on these paths.
	require.Equal(t, "/var/lib/stork-agent/root-cert.pem", paths.caPath)
	require.Equal(t, "/var/lib/stork-agent/server-cert.pem", paths.certPath)
	require.Equal(t, "/var/lib/stork-agent/server-key.pem", paths.keyPath)
	require.Equal(t, "/var/lib/stork-agent/token.txt", paths.tokenPath)
	require.Equal(t, "/var/lib/stork-agent/server-cert.sha256", paths.fingerprintPath)
}

// Test that the default GRPC store is constructed properly.
func TestNewCertStoreDefault(t *testing.T) {
	// Arrange & Act
	store := NewCertStoreDefault()

	// Assert
	require.NotNil(t, store)
	paths := newCertPathsDefault()
	require.Equal(t, paths, store.certPaths)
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
	require.ErrorContains(t, err, "no such file or directory")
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

// Test that the cert store is not recognized as valid if any cert file is missing.
func TestCertStoreIsNotValidForMissingFiles(t *testing.T) {
	// Arrange
	pathGetters := map[string]func(s *CertStore) string{
		"key":                func(s *CertStore) string { return s.certPaths.keyPath },
		"cert":               func(s *CertStore) string { return s.certPaths.certPath },
		"root CA":            func(s *CertStore) string { return s.certPaths.caPath },
		"token":              func(s *CertStore) string { return s.certPaths.tokenPath },
		"server fingerprint": func(s *CertStore) string { return s.certPaths.fingerprintPath },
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

// Test that the paths are moved properly.
func TestMovePaths(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()

	mustWrite := func(name, content string) string {
		path, err := sb.Write(name, content)
		require.NoError(t, err)
		return path
	}

	primaryPaths := certPaths{
		caPath:          mustWrite(filepath.Join("primary", "ca.pem"), "first-ca"),
		certPath:        filepath.Join(sb.BasePath, "primary", "certs", "cert.pem"),
		keyPath:         filepath.Join(sb.BasePath, "primary", "certs", "key.pem"),
		tokenPath:       filepath.Join(sb.BasePath, "primary", "tokens", "token.sha256"),
		fingerprintPath: filepath.Join(sb.BasePath, "primary", "tokens", "fingerprint.sha256"),
	}

	validSecondaryPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()

	validCABytes, err := os.ReadFile(validSecondaryPaths.caPath)
	require.NoError(t, err)
	validCertBytes, err := os.ReadFile(validSecondaryPaths.certPath)
	require.NoError(t, err)
	validKeyBytes, err := os.ReadFile(validSecondaryPaths.keyPath)
	require.NoError(t, err)
	validTokenBytes, err := os.ReadFile(validSecondaryPaths.tokenPath)
	require.NoError(t, err)
	validFingerprintBytes, err := os.ReadFile(validSecondaryPaths.fingerprintPath)
	require.NoError(t, err)

	invalidSecondaryPaths := certPaths{
		caPath:          filepath.Join(sb.BasePath, "invalid", "ca.pem"),
		certPath:        filepath.Join(sb.BasePath, "invalid", "cert.pem"),
		keyPath:         filepath.Join(sb.BasePath, "invalid", "key.pem"),
		tokenPath:       mustWrite(filepath.Join("invalid", "token.sha256"), "invalid-token"),
		fingerprintPath: filepath.Join(sb.BasePath, "invalid", "fingerprint.sha256"),
	}

	emptySecondaryPaths := certPaths{
		caPath:          filepath.Join(sb.BasePath, "empty", "ca.pem"),
		certPath:        filepath.Join(sb.BasePath, "empty", "cert.pem"),
		keyPath:         filepath.Join(sb.BasePath, "empty", "key.pem"),
		tokenPath:       filepath.Join(sb.BasePath, "empty", "token.sha256"),
		fingerprintPath: filepath.Join(sb.BasePath, "empty", "fingerprint.sha256"),
	}

	// Act
	err = movePaths(primaryPaths, validSecondaryPaths, invalidSecondaryPaths, emptySecondaryPaths)

	// Assert
	require.NoError(t, err)

	requireContent := func(path string, content []byte) {
		bytes, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, content, bytes)
	}

	requireContent(primaryPaths.caPath, validCABytes)
	requireContent(primaryPaths.certPath, validCertBytes)
	requireContent(primaryPaths.keyPath, validKeyBytes)
	requireContent(primaryPaths.tokenPath, validTokenBytes)
	requireContent(primaryPaths.fingerprintPath, validFingerprintBytes)

	require.NoFileExists(t, validSecondaryPaths.caPath)
	require.NoFileExists(t, validSecondaryPaths.certPath)
	require.NoFileExists(t, validSecondaryPaths.keyPath)
	require.NoFileExists(t, validSecondaryPaths.tokenPath)
	require.NoFileExists(t, validSecondaryPaths.fingerprintPath)

	require.NoFileExists(t, invalidSecondaryPaths.caPath)
	require.NoFileExists(t, invalidSecondaryPaths.certPath)
	require.NoFileExists(t, invalidSecondaryPaths.keyPath)
	require.NoFileExists(t, invalidSecondaryPaths.tokenPath)
	require.NoFileExists(t, invalidSecondaryPaths.fingerprintPath)

	require.NoFileExists(t, emptySecondaryPaths.caPath)
	require.NoFileExists(t, emptySecondaryPaths.certPath)
	require.NoFileExists(t, emptySecondaryPaths.keyPath)
	require.NoFileExists(t, emptySecondaryPaths.tokenPath)
	require.NoFileExists(t, emptySecondaryPaths.fingerprintPath)
}

// Test the move paths algorithm for some real-world scenarios of updating
// the agent.
func TestMovePathsOnUpdate(t *testing.T) {
	// Arrange
	mustCopy := func(sb *testutil.Sandbox, sourcePath, targetName string) string {
		targetPath, err := sb.Join(targetName)
		require.NoError(t, err)

		sourceFile, err := os.Open(sourcePath)
		require.NoError(t, err)
		targetFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
		require.NoError(t, err)

		_, err = io.Copy(targetFile, sourceFile)
		require.NoError(t, err)

		return targetPath
	}

	requireContent := func(expectedPath, actualPath string) {
		expectedBytes, err := os.ReadFile(expectedPath)
		require.NoError(t, err)
		actualBytes, err := os.ReadFile(actualPath)
		require.NoError(t, err)
		require.Equal(t, expectedBytes, actualBytes)
	}

	validPaths, teardown, _ := GenerateSelfSignedCerts()
	defer teardown()

	// User upgrades 2.4.x -> 2.6.0 and renames certs and moves them to new
	// location and deletes not needed paths certs/ and tokens/. After that
	// upgrade to 2.7.0.
	t.Run("update 2.4.0 -> 2.6.0; cleanup 2.4.0 locations; update to 2.7.0", func(t *testing.T) {
		sb := testutil.NewSandbox()
		defer sb.Close()

		paths2_4_0 := certPaths{
			caPath:          filepath.Join(sb.BasePath, "2.4.0", "certs", "ca.pem"),
			certPath:        filepath.Join(sb.BasePath, "2.4.0", "certs", "cert.pem"),
			keyPath:         filepath.Join(sb.BasePath, "2.4.0", "certs", "key.pem"),
			tokenPath:       filepath.Join(sb.BasePath, "2.4.0", "tokens", "token.sha256"),
			fingerprintPath: filepath.Join(sb.BasePath, "2.4.0", "tokens", "fingerprint.sha256"),
		}

		paths2_6_0 := certPaths{
			caPath:          mustCopy(sb, validPaths.caPath, filepath.Join("2.6.0", "ca.pem", "ca")),
			certPath:        mustCopy(sb, validPaths.certPath, filepath.Join("2.6.0", "cert.pem")),
			keyPath:         mustCopy(sb, validPaths.keyPath, filepath.Join("2.6.0", "key.pem")),
			tokenPath:       mustCopy(sb, validPaths.tokenPath, filepath.Join("2.6.0", "token.sha256")),
			fingerprintPath: mustCopy(sb, validPaths.fingerprintPath, filepath.Join("2.6.0", "fingerprint.sha256")),
		}

		// Act
		err := movePaths(paths2_4_0, paths2_6_0)

		// Assert
		require.NoError(t, err)

		requireContent(validPaths.caPath, paths2_4_0.caPath)
		requireContent(validPaths.certPath, paths2_4_0.certPath)
		requireContent(validPaths.keyPath, paths2_4_0.keyPath)
		requireContent(validPaths.tokenPath, paths2_4_0.tokenPath)
		requireContent(validPaths.fingerprintPath, paths2_4_0.fingerprintPath)

		require.NoFileExists(t, paths2_6_0.caPath)
		require.NoFileExists(t, paths2_6_0.certPath)
		require.NoFileExists(t, paths2_6_0.keyPath)
		require.NoFileExists(t, paths2_6_0.tokenPath)
		require.NoFileExists(t, paths2_6_0.fingerprintPath)
	})

	// Same as A but user leaves the paths certs/ and tokens/ empty. After that upgrade to 2.7.0.
	t.Run("update 2.4.0 -> 2.6.0; update to 2.7.0", func(t *testing.T) {
		validPreviousPaths, teardown, _ := GenerateSelfSignedCerts()
		defer teardown()

		sb := testutil.NewSandbox()
		defer sb.Close()

		paths2_4_0 := certPaths{
			caPath:          mustCopy(sb, validPreviousPaths.caPath, filepath.Join("2.4.0", "certs", "ca.pem", "ca")),
			certPath:        mustCopy(sb, validPreviousPaths.certPath, filepath.Join("2.4.0", "certs", "cert.pem")),
			keyPath:         mustCopy(sb, validPreviousPaths.keyPath, filepath.Join("2.4.0", "certs", "key.pem")),
			tokenPath:       mustCopy(sb, validPreviousPaths.tokenPath, filepath.Join("2.4.0", "tokens", "token.sha256")),
			fingerprintPath: mustCopy(sb, validPreviousPaths.fingerprintPath, filepath.Join("2.4.0", "tokens", "fingerprint.sha256")),
		}

		paths2_6_0 := certPaths{
			caPath:          mustCopy(sb, validPaths.caPath, filepath.Join("2.6.0", "ca.pem", "ca")),
			certPath:        mustCopy(sb, validPaths.certPath, filepath.Join("2.6.0", "cert.pem")),
			keyPath:         mustCopy(sb, validPaths.keyPath, filepath.Join("2.6.0", "key.pem")),
			tokenPath:       mustCopy(sb, validPaths.tokenPath, filepath.Join("2.6.0", "token.sha256")),
			fingerprintPath: mustCopy(sb, validPaths.fingerprintPath, filepath.Join("2.6.0", "fingerprint.sha256")),
		}

		// Act
		err := movePaths(paths2_4_0, paths2_6_0)

		// Assert
		require.NoError(t, err)

		requireContent(validPaths.caPath, paths2_4_0.caPath)
		requireContent(validPaths.certPath, paths2_4_0.certPath)
		requireContent(validPaths.keyPath, paths2_4_0.keyPath)
		requireContent(validPaths.tokenPath, paths2_4_0.tokenPath)
		requireContent(validPaths.fingerprintPath, paths2_4_0.fingerprintPath)

		require.NoFileExists(t, paths2_6_0.caPath)
		require.NoFileExists(t, paths2_6_0.certPath)
		require.NoFileExists(t, paths2_6_0.keyPath)
		require.NoFileExists(t, paths2_6_0.tokenPath)
		require.NoFileExists(t, paths2_6_0.fingerprintPath)
	})

	// Fresh install of Stork 2.6.0. After that upgrade to this MR.
	t.Run("update 2.6.0 -> 2.7.0; without certs", func(t *testing.T) {
		sb := testutil.NewSandbox()
		defer sb.Close()

		paths2_4_0 := certPaths{
			caPath:          filepath.Join(sb.BasePath, "2.4.0", "certs", "ca.pem"),
			certPath:        filepath.Join(sb.BasePath, "2.4.0", "certs", "cert.pem"),
			keyPath:         filepath.Join(sb.BasePath, "2.4.0", "certs", "key.pem"),
			tokenPath:       filepath.Join(sb.BasePath, "2.4.0", "tokens", "token.sha256"),
			fingerprintPath: filepath.Join(sb.BasePath, "2.4.0", "tokens", "fingerprint.sha256"),
		}

		paths2_6_0 := certPaths{
			caPath:          filepath.Join(sb.BasePath, "2.6.0", "ca.pem"),
			certPath:        filepath.Join(sb.BasePath, "2.6.0", "cert.pem"),
			keyPath:         filepath.Join(sb.BasePath, "2.6.0", "key.pem"),
			tokenPath:       filepath.Join(sb.BasePath, "2.6.0", "token.sha256"),
			fingerprintPath: filepath.Join(sb.BasePath, "2.6.0", "fingerprint.sha256"),
		}

		// Act
		err := movePaths(paths2_4_0, paths2_6_0)

		// Assert
		require.NoError(t, err)

		require.NoFileExists(t, paths2_4_0.caPath)
		require.NoFileExists(t, paths2_4_0.certPath)
		require.NoFileExists(t, paths2_4_0.keyPath)
		require.NoFileExists(t, paths2_4_0.tokenPath)
		require.NoFileExists(t, paths2_4_0.fingerprintPath)

		require.NoFileExists(t, paths2_6_0.caPath)
		require.NoFileExists(t, paths2_6_0.certPath)
		require.NoFileExists(t, paths2_6_0.keyPath)
		require.NoFileExists(t, paths2_6_0.tokenPath)
		require.NoFileExists(t, paths2_6_0.fingerprintPath)
	})

	//  User upgrades 2.4.x -> 2.7.0 directly.
	t.Run("update 2.4.0 -> 2.7.0", func(t *testing.T) {
		sb := testutil.NewSandbox()
		defer sb.Close()

		paths2_4_0 := certPaths{
			caPath:          mustCopy(sb, validPaths.caPath, filepath.Join("2.4.0", "certs", "ca.pem")),
			certPath:        mustCopy(sb, validPaths.certPath, filepath.Join("2.4.0", "certs", "cert.pem")),
			keyPath:         mustCopy(sb, validPaths.keyPath, filepath.Join("2.4.0", "certs", "key.pem")),
			tokenPath:       mustCopy(sb, validPaths.tokenPath, filepath.Join("2.4.0", "tokens", "token.sha256")),
			fingerprintPath: mustCopy(sb, validPaths.fingerprintPath, filepath.Join("2.4.0", "tokens", "fingerprint.sha256")),
		}

		paths2_6_0 := certPaths{
			caPath:          filepath.Join(sb.BasePath, "2.6.0", "ca.pem"),
			certPath:        filepath.Join(sb.BasePath, "2.6.0", "cert.pem"),
			keyPath:         filepath.Join(sb.BasePath, "2.6.0", "key.pem"),
			tokenPath:       filepath.Join(sb.BasePath, "2.6.0", "token.sha256"),
			fingerprintPath: filepath.Join(sb.BasePath, "2.6.0", "fingerprint.sha256"),
		}

		// Act
		err := movePaths(paths2_4_0, paths2_6_0)

		// Assert
		require.NoError(t, err)

		requireContent(validPaths.caPath, paths2_4_0.caPath)
		requireContent(validPaths.certPath, paths2_4_0.certPath)
		requireContent(validPaths.keyPath, paths2_4_0.keyPath)
		requireContent(validPaths.tokenPath, paths2_4_0.tokenPath)
		requireContent(validPaths.fingerprintPath, paths2_4_0.fingerprintPath)

		require.NoFileExists(t, paths2_6_0.caPath)
		require.NoFileExists(t, paths2_6_0.certPath)
		require.NoFileExists(t, paths2_6_0.keyPath)
		require.NoFileExists(t, paths2_6_0.tokenPath)
		require.NoFileExists(t, paths2_6_0.fingerprintPath)
	})

	// Let's assume that after 2.4.x -> 2.6.0 upgrade the agent's first
	// registration never completes, e.g., due to server being unreachable when
	// agent started. The 2.6.0 agent has already written a new key file and
	// token file before contacting the server, but never got server cert or
	// root CA file. The complete 2.4 set is still in certs/ and tokens/, and
	// the server still knows the 2.4 token. Then the user upgrades to 2.7.0.
	t.Run("update 2.6.0 -> 2.7.0; valid old cert store and invalid new one", func(t *testing.T) {
		validPreviousPaths, teardown, _ := GenerateSelfSignedCerts()
		defer teardown()

		sb := testutil.NewSandbox()
		defer sb.Close()

		paths2_4_0 := certPaths{
			caPath:          mustCopy(sb, validPreviousPaths.caPath, filepath.Join("2.4.0", "certs", "ca.pem", "ca")),
			certPath:        mustCopy(sb, validPreviousPaths.certPath, filepath.Join("2.4.0", "certs", "cert.pem")),
			keyPath:         mustCopy(sb, validPreviousPaths.keyPath, filepath.Join("2.4.0", "certs", "key.pem")),
			tokenPath:       mustCopy(sb, validPreviousPaths.tokenPath, filepath.Join("2.4.0", "tokens", "token.sha256")),
			fingerprintPath: mustCopy(sb, validPreviousPaths.fingerprintPath, filepath.Join("2.4.0", "tokens", "fingerprint.sha256")),
		}

		// Three files are missing.
		paths2_6_0 := certPaths{
			caPath:          filepath.Join(sb.BasePath, "2.6.0", "ca.pem"),
			certPath:        filepath.Join(sb.BasePath, "2.6.0", "cert.pem"),
			keyPath:         mustCopy(sb, validPaths.keyPath, filepath.Join("2.6.0", "key.pem")),
			tokenPath:       mustCopy(sb, validPaths.tokenPath, filepath.Join("2.6.0", "token.sha256")),
			fingerprintPath: filepath.Join(sb.BasePath, "2.6.0", "fingerprint.sha256"),
		}

		// Act
		err := movePaths(paths2_4_0, paths2_6_0)

		// Assert
		require.NoError(t, err)

		// The certificate files are not moved.
		requireContent(validPreviousPaths.caPath, paths2_4_0.caPath)
		requireContent(validPreviousPaths.certPath, paths2_4_0.certPath)
		requireContent(validPreviousPaths.keyPath, paths2_4_0.keyPath)
		requireContent(validPreviousPaths.tokenPath, paths2_4_0.tokenPath)
		requireContent(validPreviousPaths.fingerprintPath, paths2_4_0.fingerprintPath)

		require.NoFileExists(t, paths2_6_0.caPath)
		require.NoFileExists(t, paths2_6_0.certPath)
		require.NoFileExists(t, paths2_6_0.keyPath)
		require.NoFileExists(t, paths2_6_0.tokenPath)
		require.NoFileExists(t, paths2_6_0.fingerprintPath)
	})
}
