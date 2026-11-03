package agent

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
	"isc.org/stork/pki"
	storkutil "isc.org/stork/util"
)

// Type of the certificate path. It is used to access the path in the
// certPaths structure.
type pathType int

const (
	rootCAPathType pathType = iota
	certPathType
	privateKeyPathType
	agentTokenPathType
	serverCertFingerprintPathType
)

// Handy interface to pass all certificate paths to the CertStore constructor.
// It is used in tests to pass the paths of the temporary, self-signed
// certificates.
type certPaths struct {
	caPath          string
	certPath        string
	keyPath         string
	tokenPath       string
	fingerprintPath string
}

// Creates a new certPaths structure with paths pointed to the given directory.
func newCertPaths(dir string) certPaths {
	return certPaths{
		caPath:          filepath.Join(dir, "certs", "root-cert.pem"),
		certPath:        filepath.Join(dir, "certs", "server-cert.pem"),
		keyPath:         filepath.Join(dir, "certs", "server-key.pem"),
		tokenPath:       filepath.Join(dir, "tokens", "agent-token.txt"),
		fingerprintPath: filepath.Join(dir, "tokens", "server-cert.sha256"),
	}
}

// Returns the path by given type. Returns an error if the type is unknown.
func (p *certPaths) getPathByType(pathType pathType) (string, error) {
	switch pathType {
	case rootCAPathType:
		return p.caPath, nil
	case certPathType:
		return p.certPath, nil
	case privateKeyPathType:
		return p.keyPath, nil
	case agentTokenPathType:
		return p.tokenPath, nil
	case serverCertFingerprintPathType:
		return p.fingerprintPath, nil
	default:
		return "", errors.Errorf("unknown path type: %d", pathType)
	}
}

// An utility structure to perform actions on the GRPC/TLS certificate files.
// It may contain multiple sets of paths. The first set is used for writing new
// files. The other sets are used for reading existing files in case the paths
// specified in the first set don't exist.
type CertStore struct {
	certPaths []certPaths
}

// Constructs a new cert store instance. Uses the paths where the GRPC
// certificates, obtained from the server, are located.
func NewCertStoreDefault() *CertStore {
	rootDir := "/var/lib/stork-agent"

	return newCertStore(
		certPaths{
			caPath:          filepath.Join(rootDir, "certs", "ca.pem"),
			certPath:        filepath.Join(rootDir, "certs", "cert.pem"),
			keyPath:         filepath.Join(rootDir, "certs", "key.pem"),
			tokenPath:       filepath.Join(rootDir, "tokens", "agent-token.txt"),
			fingerprintPath: filepath.Join(rootDir, "tokens", "server-cert.sha256"),
		},
		// Incorrect paths unintentionally changed in Stork 2.6.0. They are
		// kept here for backward compatibility.
		certPaths{
			caPath:          filepath.Join(rootDir, "root-cert.pem"),
			certPath:        filepath.Join(rootDir, "server-cert.pem"),
			keyPath:         filepath.Join(rootDir, "server-key.pem"),
			tokenPath:       filepath.Join(rootDir, "token.txt"),
			fingerprintPath: filepath.Join(rootDir, "server-cert.sha256"),
		},
	)
}

// Constructs a new cert store instance with paths pointed to the given
// directory. It accepts multiple path sets. The cert store searches for the
// first existing file in the given path sets. The new files are written to the
// first path set.
func newCertStore(primaryPaths certPaths, secondaryPaths ...certPaths) *CertStore {
	paths := []certPaths{primaryPaths}
	paths = append(paths, secondaryPaths...)
	return &CertStore{
		certPaths: paths,
	}
}

// Checks if the file content is a valid certificate in a PEM format.
func (*CertStore) isValidCert(content []byte) error {
	_, err := pki.ParseCert(content)
	return err
}

// Checks if the file content is a valid private key in a PEM format.
func (*CertStore) isValidPrivateKey(content []byte) error {
	_, err := pki.ParsePrivateKey(content)
	return err
}

// Checks if the file content is a valid agent token.
func (*CertStore) isValidToken(content []byte) error {
	if len(content) == 0 {
		return errors.New("file could not be empty")
	}
	return nil
}

// Checks if the file content is a valid server cert fingerprint.
func (*CertStore) isValidServerCertFingerprint(content []byte) error {
	if len(content) == 0 {
		return errors.New("file could not be empty")
	}
	fingerprint := storkutil.HexToBytes(string(content))
	if len(fingerprint) == 0 {
		return errors.New("file content is not a valid hex string")
	}
	if len(fingerprint) != 32 {
		return errors.New("file content is not a valid 32-byte fingerprint")
	}

	return nil
}

// Reads the file content.
func (s *CertStore) read(pathType pathType) ([]byte, error) {
	var path string
	path, err := s.isExist(pathType)
	if err != nil {
		return nil, err
	}
	if path == "" {
		recommendedPath, err := s.certPaths[0].getPathByType(pathType)
		if err != nil {
			return nil, err
		}

		err = errors.Wrapf(os.ErrNotExist, "file '%s' in unavailable", recommendedPath)
		return nil, err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrapf(err, "could not read the file: %s", path)
	}
	return content, nil
}

// Reads the agent token.
func (s *CertStore) readAgentTokenFile() ([]byte, error) {
	content, err := s.read(agentTokenPathType)
	err = errors.WithMessage(err, "could not read the agent token")
	return content, err
}

// Reads the cert file.
func (s *CertStore) readCert() ([]byte, error) {
	content, err := s.read(certPathType)
	err = errors.WithMessage(err, "could not read the cert")
	return content, err
}

// Reads the root CA file.
func (s *CertStore) readRootCA() ([]byte, error) {
	content, err := s.read(rootCAPathType)
	err = errors.WithMessage(err, "could not read the root CA")
	return content, err
}

// Reads the private key file.
func (s *CertStore) readPrivateKey() ([]byte, error) {
	content, err := s.read(privateKeyPathType)
	err = errors.WithMessage(err, "could not read the private key")
	return content, err
}

// Reads the server cert fingerprint file.
func (s *CertStore) readServerCertFingerprint() ([]byte, error) {
	content, err := s.read(serverCertFingerprintPathType)
	err = errors.WithMessage(err, "could not read the server cert fingerprint")
	return content, err
}

// Writes the content to a file. If the file exists, it is overwritten.
// The directory tree is created if needed.
func (s *CertStore) write(pathType pathType, content []byte) error {
	if err := s.removeIfExist(pathType); err != nil {
		return err
	}

	path, err := s.certPaths[0].getPathByType(pathType)
	if err != nil {
		return err
	}

	if err := s.createDirectoryTree(path); err != nil {
		return err
	}

	// This method is called only with a fixed set of paths that are hardcoded
	// in the production code.
	err = os.WriteFile(path, content, 0o600) // #nosec G703
	if err != nil {
		return errors.Wrapf(err, "could not write the file: %s", path)
	}
	return nil
}

// Writes the agent token.
func (s *CertStore) writeAgentToken(content []byte) error {
	err := s.write(agentTokenPathType, content)
	return errors.WithMessage(err, "could not write the agent token")
}

// Writes the cert file.
func (s *CertStore) writeCert(content []byte) error {
	err := s.write(certPathType, content)
	return errors.WithMessage(err, "could not write the cert")
}

// Writes the root CA.
func (s *CertStore) writeRootCA(content []byte) error {
	err := s.write(rootCAPathType, content)
	return errors.WithMessage(err, "could not write the root CA")
}

// Writes the private key.
func (s *CertStore) writePrivateKey(content []byte) error {
	err := s.write(privateKeyPathType, content)
	return errors.WithMessage(err, "could not write the private key")
}

// Writes the server cert fingerprint token.
func (s *CertStore) writeServerCertFingerprint(content []byte) error {
	err := s.write(serverCertFingerprintPathType, content)
	return errors.WithMessage(err, "could not write the server cert fingerprint")
}

// Checks if a path of a given type exists on a filesystem. Returns the first
// existing path or an empty string if none of the paths exist. Returns an
// error if there is a problem with access to the path.
func (s *CertStore) isExist(pathType pathType) (string, error) {
	for _, paths := range s.certPaths {
		path, err := paths.getPathByType(pathType)
		if err != nil {
			return "", err
		}

		ok, err := s.isExistPath(path)
		if err != nil {
			return "", err
		}
		if ok {
			return path, nil
		}
	}
	return "", nil
}

// Checks if a given path exists on a filesystem.
// Returns an error if there is a problem with access to the path.
func (*CertStore) isExistPath(path string) (bool, error) {
	_, err := os.Stat(path)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	default:
		return false, errors.Wrapf(err, "could not stat the file: %s", path)
	}
}

// Removes a file if it exists from all locations specified by the path sets.
func (s *CertStore) removeIfExist(pathType pathType) error {
	for _, paths := range s.certPaths {
		path, err := paths.getPathByType(pathType)
		if err != nil {
			return err
		}

		ok, err := s.isExistPath(path)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}

		if err = os.Remove(path); err != nil {
			return errors.Wrapf(err, "could not remove the file: %s", path)
		}
	}

	return nil
}

// Creates a directory structure to a given file.
func (s *CertStore) createDirectoryTree(path string) error {
	directory := filepath.Dir(path)
	ok, err := s.isExistPath(directory)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	if err := os.MkdirAll(directory, 0o700); err != nil {
		return errors.Wrapf(err, "could not create a directory tree: %s", directory)
	}
	return nil
}

// Reads the content of the agent token file.
// Returns an error if the file is not available or the content is invalid.
func (s *CertStore) ReadToken() (string, error) {
	content, err := s.readAgentTokenFile()
	if err != nil {
		return "", err
	}
	if err = s.isValidToken(content); err != nil {
		return "", err
	}
	return string(content), nil
}

// Reads and parses the root CA file.
func (s *CertStore) ReadRootCA() (*x509.CertPool, error) {
	certPool := x509.NewCertPool()
	ca, err := s.readRootCA()
	if err != nil {
		return nil, err
	}

	// Append the client certificates from the CA.
	if ok := certPool.AppendCertsFromPEM(ca); !ok {
		err = errors.New("failed to append root CA")
		return nil, err
	}
	return certPool, nil
}

// Reads and parses the certificate and private key files. Combines them into
// a single TLS certificate.
func (s *CertStore) ReadTLSCert() (*tls.Certificate, error) {
	keyPEM, err := s.readPrivateKey()
	if err != nil {
		return nil, err
	}
	certPEM, err := s.readCert()
	if err != nil {
		return nil, err
	}
	certificate, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		err = errors.Wrapf(err, "could not setup TLS key pair")
		return nil, err
	}
	return &certificate, nil
}

// Reads the server cert fingerprint file.
func (s *CertStore) ReadServerCertFingerprint() ([32]byte, error) {
	content, err := s.readServerCertFingerprint()
	if err != nil {
		return [32]byte{}, err
	}
	if err = s.isValidServerCertFingerprint(content); err != nil {
		return [32]byte{}, err
	}
	return [32]byte(storkutil.HexToBytes(string(content))), nil
}

// Generates a new private key and writes it to the file.
// After that, it removes the certificate, root CA, and agent token files,
// so they must be requested again.
func (s *CertStore) CreateKey() error {
	keyPEM, err := pki.GenKey()
	if err != nil {
		return err
	}
	err = s.writePrivateKey(keyPEM)
	if err != nil {
		return err
	}

	// Invalidate cert, root CA and token.
	for _, pathType := range []pathType{certPathType, rootCAPathType, agentTokenPathType} {
		if err = s.removeIfExist(pathType); err != nil {
			return err
		}
	}
	return nil
}

// Generates the CSR (Certificate Signing Request) for a given common name.
// Returns CSR serialized to the PEM format, fingerprint of CSR or error.
func (s *CertStore) GenerateCSR(commonName string) (csrPEM []byte, fingerprint [32]byte, err error) {
	keyPEM, err := s.readPrivateKey()
	if err != nil {
		err = errors.WithMessage(err, "could not read the private key")
		return
	}

	csrPEM, fingerprint, err = pki.GenCSRUsingKey("agent", commonName, keyPEM)
	if err != nil {
		err = errors.WithMessagef(err, "could not generate CSR and private key for '%s' common name", commonName)
		return
	}

	return
}

// Writes the provided fingerprint to the agent token file.
// The fingerprint is saved as hex bytes.
func (s *CertStore) WriteFingerprintAsToken(fingerprint [32]byte) error {
	fingerprintHex := []byte(storkutil.BytesToHex(fingerprint[:]))
	if err := s.isValidToken(fingerprintHex); err != nil {
		return err
	}
	return s.writeAgentToken(fingerprintHex)
}

// Writes the given root CA in the PEM format to a file.
// It fails if the provided content is not a valid certificate file.
func (s *CertStore) WriteRootCAPEM(rootCAPEM []byte) error {
	if err := s.isValidCert(rootCAPEM); err != nil {
		err = errors.WithMessage(err, "the provided root CA PEM content is invalid")
		return err
	}
	return s.writeRootCA(rootCAPEM)
}

// Writes the given cert in the PEM format to a file.
// It fails if the provided content is not a valid certificate file.
func (s *CertStore) WriteCertPEM(certPEM []byte) error {
	if err := s.isValidCert(certPEM); err != nil {
		err = errors.WithMessage(err, "the provided TLS cert content is invalid")
		return err
	}
	return s.writeCert(certPEM)
}

// Writes the given server cert fingerprint to a file.
func (s *CertStore) WriteServerCertFingerprint(fingerprint [32]byte) error {
	fingerprintHex := []byte(storkutil.BytesToHex(fingerprint[:]))
	return s.writeServerCertFingerprint(fingerprintHex)
}

// Removes the server cert fingerprint file.
//
// This function is used currently only for testing purposes. It is necessary
// because is it called by the tests located in another package. The members
// of the CertStore structure are not exported, so the cleanup cannot be done
// directly by the tests.
func (s *CertStore) RemoveServerCertFingerprint() error {
	return s.removeIfExist(serverCertFingerprintPathType)
}

// Checks if all files managed by the cert store are valid (they exist and
// have proper contents). Returns an error that describes all occurred
// problems. Returns nil if all is OK.
func (s *CertStore) IsValid() error {
	var validationErrors []error
	content, err := s.readCert()
	if err != nil {
		validationErrors = append(validationErrors, err)
	} else if err = s.isValidCert(content); err != nil {
		validationErrors = append(validationErrors, err)
	}

	content, err = s.readRootCA()
	if err != nil {
		validationErrors = append(validationErrors, err)
	} else if err = s.isValidCert(content); err != nil {
		validationErrors = append(validationErrors, err)
	}

	content, err = s.readPrivateKey()
	if err != nil {
		validationErrors = append(validationErrors, err)
	} else if err = s.isValidPrivateKey(content); err != nil {
		validationErrors = append(validationErrors, err)
	}

	content, err = s.readAgentTokenFile()
	if err != nil {
		validationErrors = append(validationErrors, err)
	} else if err = s.isValidToken(content); err != nil {
		validationErrors = append(validationErrors, err)
	}

	content, err = s.readServerCertFingerprint()
	if err != nil {
		validationErrors = append(validationErrors, err)
	} else if err = s.isValidServerCertFingerprint(content); err != nil {
		validationErrors = append(validationErrors, err)
	}

	return storkutil.CombineErrors("cert store is not valid", validationErrors)
}

// Check if the server cert fingerprint file exists.
func (s *CertStore) IsServerCertFingerprintFileExist() (bool, error) {
	path, err := s.isExist(serverCertFingerprintPathType)
	return path != "", err
}

// Check if all files managed by the cert store are missing.
func (s *CertStore) IsEmpty() (bool, error) {
	for _, pathType := range []pathType{certPathType, rootCAPathType, privateKeyPathType, agentTokenPathType, serverCertFingerprintPathType} {
		path, err := s.isExist(pathType)
		if err != nil || path != "" {
			return false, err
		}
	}
	return true, nil
}

// Read root CA SHA256 fingerprint. If the file does not exist, it returns zero
// fingerprint.
func (s *CertStore) ReadRootCAFingerprint() ([32]byte, error) {
	rootCAPEM, err := s.readRootCA()
	if errors.Is(err, os.ErrNotExist) {
		return [32]byte{}, nil
	} else if err != nil {
		return [32]byte{}, err
	}

	fingerprint, err := pki.CalculateFingerprintFromPEM(rootCAPEM)
	if err != nil {
		return [32]byte{}, errors.WithMessage(err,
			"could not calculate fingerprint for Root CA cert",
		)
	}
	return fingerprint, nil
}
