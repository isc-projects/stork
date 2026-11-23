package agent

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"isc.org/stork/pki"
	storkutil "isc.org/stork/util"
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

// Returns the slice of all paths in the certPaths structure.
// They have a deterministic but unspecified order. It allows matching the
// paths of two objects in a loop. But we shouldn't rely on the position of the
// given path in the slice.
func (p *certPaths) getAll() []string {
	return []string{
		p.caPath,
		p.certPath,
		p.keyPath,
		p.tokenPath,
		p.fingerprintPath,
	}
}

// Returns a legacy set of the cert paths.
func newCertPathsLegacy() certPaths {
	rootDir := "/var/lib/stork-agent"
	return certPaths{
		caPath:          filepath.Join(rootDir, "certs", "ca.pem"),
		certPath:        filepath.Join(rootDir, "certs", "cert.pem"),
		keyPath:         filepath.Join(rootDir, "certs", "key.pem"),
		tokenPath:       filepath.Join(rootDir, "tokens", "agent-token.txt"),
		fingerprintPath: filepath.Join(rootDir, "tokens", "server-cert.sha256"),
	}
}

// Return a path set specified in the 2.5.1 version.
// The legacy paths were unintentionally changed in Stork 2.5.1. We decided
// to not revert them back.
func newCertPaths2_5_1() certPaths {
	rootDir := "/var/lib/stork-agent"
	return certPaths{
		caPath:          filepath.Join(rootDir, "root-cert.pem"),
		certPath:        filepath.Join(rootDir, "server-cert.pem"),
		keyPath:         filepath.Join(rootDir, "server-key.pem"),
		tokenPath:       filepath.Join(rootDir, "token.txt"),
		fingerprintPath: filepath.Join(rootDir, "server-cert.sha256"),
	}
}

// An utility structure to perform actions on the GRPC/TLS certificate files.
type CertStore struct {
	certPaths certPaths
}

// Constructs a new cert store instance. Uses the paths where the GRPC
// certificates, obtained from the server, are located.
func NewCertStoreDefault() *CertStore {
	paths := newCertPaths2_5_1()
	return newCertStore(paths)
}

// Constructs a new cert store instance. Accepts paths to the cert and token
// files.
func newCertStore(paths certPaths) *CertStore {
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
func (*CertStore) read(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrapf(err, "could not read the file: %s", path)
	}
	return content, nil
}

// Reads the agent token.
func (s *CertStore) readAgentTokenFile() ([]byte, error) {
	content, err := s.read(s.certPaths.tokenPath)
	err = errors.WithMessage(err, "could not read the agent token")
	return content, err
}

// Reads the cert file.
func (s *CertStore) readCert() ([]byte, error) {
	content, err := s.read(s.certPaths.certPath)
	err = errors.WithMessage(err, "could not read the cert")
	return content, err
}

// Reads the root CA file.
func (s *CertStore) readRootCA() ([]byte, error) {
	content, err := s.read(s.certPaths.caPath)
	err = errors.WithMessage(err, "could not read the root CA")
	return content, err
}

// Reads the private key file.
func (s *CertStore) readPrivateKey() ([]byte, error) {
	content, err := s.read(s.certPaths.keyPath)
	err = errors.WithMessage(err, "could not read the private key")
	return content, err
}

// Reads the server cert fingerprint file.
func (s *CertStore) readServerCertFingerprint() ([]byte, error) {
	content, err := s.read(s.certPaths.fingerprintPath)
	err = errors.WithMessage(err, "could not read the server cert fingerprint")
	return content, err
}

// Writes the content to a file. If the file exists, it is overwritten.
// The directory tree is created if needed.
func (s *CertStore) write(path string, content []byte) error {
	if err := s.removeIfExist(path); err != nil {
		return err
	}

	if err := s.createDirectoryTree(path); err != nil {
		return err
	}

	// This method is called only with a fixed set of paths that are hardcoded
	// in the production code.
	err := os.WriteFile(path, content, 0o600) // #nosec G703
	if err != nil {
		return errors.Wrapf(err, "could not write the file: %s", path)
	}
	return nil
}

// Writes the agent token.
func (s *CertStore) writeAgentToken(content []byte) error {
	err := s.write(s.certPaths.tokenPath, content)
	return errors.WithMessage(err, "could not write the agent token")
}

// Writes the cert file.
func (s *CertStore) writeCert(content []byte) error {
	err := s.write(s.certPaths.certPath, content)
	return errors.WithMessage(err, "could not write the cert")
}

// Writes the root CA.
func (s *CertStore) writeRootCA(content []byte) error {
	err := s.write(s.certPaths.caPath, content)
	return errors.WithMessage(err, "could not write the root CA")
}

// Writes the private key.
func (s *CertStore) writePrivateKey(content []byte) error {
	err := s.write(s.certPaths.keyPath, content)
	return errors.WithMessage(err, "could not write the private key")
}

// Writes the server cert fingerprint token.
func (s *CertStore) writeServerCertFingerprint(content []byte) error {
	err := s.write(s.certPaths.fingerprintPath, content)
	return errors.WithMessage(err, "could not write the server cert fingerprint")
}

// Checks if a given path exists on a filesystem.
// Returns an error if there is a problem with access to the path.
func (*CertStore) isExist(path string) (bool, error) {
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

// Removes a file if it exists.
func (s *CertStore) removeIfExist(path string) error {
	ok, err := s.isExist(path)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}

	if err = os.Remove(path); err != nil {
		return errors.Wrapf(err, "could not remove the file: %s", path)
	}

	return nil
}

// Creates a directory structure to a given file.
func (s *CertStore) createDirectoryTree(path string) error {
	directory := filepath.Dir(path)
	ok, err := s.isExist(directory)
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
	for _, path := range []string{s.certPaths.certPath, s.certPaths.caPath, s.certPaths.tokenPath} {
		if err = s.removeIfExist(path); err != nil {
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
	return s.removeIfExist(s.certPaths.fingerprintPath)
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
	return s.isExist(s.certPaths.fingerprintPath)
}

// Check if all files managed by the cert store are missing.
func (s *CertStore) IsEmpty() (bool, error) {
	for _, path := range s.certPaths.getAll() {
		ok, err := s.isExist(path)
		if err != nil || ok {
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

// Performs some checks on the cert store files and produce recommendations
// as log messages if any issues are found.
// Returns true if the agent can continue. Returns false if the cert store is
// in a state that requires manual action by an administrator.
func InspectCertStoreFiles() bool {
	return inspectNotMovedPaths(
		newCertPaths2_5_1(),
		newCertPathsLegacy(),
	)
}

// In Stork 2.5.1, we accidentally changed the paths to the cert files. It
// detects that the cert files are still saved in the old locations and
// produces some hints how to move them.
// Returns a boolean flag indicating if the execution should be continued.
func inspectNotMovedPaths(actualPaths certPaths, legacyPaths certPaths) bool {
	legacyCertStore := newCertStore(legacyPaths)

	if empty, err := legacyCertStore.IsEmpty(); err != nil || empty {
		// The legacy files are missing or unavailable. No extra actions
		// are needed.
		return true
	}

	actualCertStore := newCertStore(actualPaths)

	if err := actualCertStore.IsValid(); err == nil {
		// Actual cert store is valid.
		if err := legacyCertStore.IsValid(); err == nil {
			// Valid cert files are in the actual and legacy paths.
			// The administrator should select one of the set, move them into
			// the new locations and remove the old ones.
			log.WithFields(log.Fields{
				"new": actualPaths.getAll(),
				"old": legacyPaths.getAll(),
			}).Warnf(
				"You have two sets of certificates on the disk. The Stork" +
					" agent will use the 'new' ones. If the Stork agent fails" +
					" to connect to the Stork server on startup you can try" +
					" to move and rename the 'old' files into 'new' paths or" +
					" re-register the Stork agent. If the connection is" +
					" okay, delete the 'old' files." +
					" See: https://kb.isc.org/stork-cert-paths",
			)
		} else {
			// Legacy files exist but they are invalid.
			// The administrator should remove the legacy files.
			log.WithFields(log.Fields{"old": legacyPaths.getAll()}).Warn(
				"The 'old' certificate files generated by the" +
					" Stork agent earlier than 2.5.1 were detected on" +
					" the disk. They are no longer used and are incomplete." +
					" You should remove them." +
					" See: https://kb.isc.org/stork-cert-paths",
			)
		}
	} else if empty, err := actualCertStore.IsEmpty(); err == nil && !empty {
		// Actual cert store is invalid.
		if err := legacyCertStore.IsValid(); err == nil {
			// The actual files are broken but the legacy ones are valid.
			// The administrator should move the legacy files to the actual
			// locations.
			log.WithFields(log.Fields{
				"new": actualPaths.getAll(),
				"old": legacyPaths.getAll(),
			}).Warn(
				"You have two sets of certificates on the disk. The Stork" +
					" agent tries to use the 'new' ones but they are" +
					" incomplete or invalid. However, you still have the" +
					" certificate files generated by the previous Stork" +
					" version. You can try to move and rename the 'old'" +
					" files into the 'new' paths or re-register the Stork" +
					" agent." +
					" See: https://kb.isc.org/stork-cert-paths",
			)
			// The administrator probably moved the files but it doesn't rename
			// files correctly. Instruct the caller to terminate running the
			// agent and allow user to rename the files.
			return false
		} else {
			// The actual and legacy files exist but they are broken.
			// The administrator should remove all files and re-register.
			log.WithFields(log.Fields{
				"new": actualPaths.getAll(),
				"old": legacyPaths.getAll(),
			}).Warn(
				"You have two sets of certificates on the disk ('new' and" +
					" 'old') but both are incomplete or invalid. You should" +
					" remove them all and re-register the Stork agent." +
					" See: https://kb.isc.org/stork-cert-paths",
			)
		}
	} else {
		// Actual cert store is empty.
		if err := legacyCertStore.IsValid(); err == nil {
			// Only the legacy files exist and they are valid.
			// The administrator should move the legacy files to the actual
			// locations.
			log.WithFields(log.Fields{
				"new": actualPaths.getAll(),
				"old": legacyPaths.getAll(),
			}).Warn(
				"The 'old' certificate files generated by the" +
					" Stork agent earlier than 2.5.1 were detected on" +
					" the disk. Stork requires now the certificates to be in " +
					" the 'new' paths. To re-use the existing " +
					" certificates, please move them into the 'new'" +
					" locations." +
					" See: https://kb.isc.org/stork-cert-paths",
			)
			// Instruct the caller to terminate running the agent and allow
			// user to move the files.
			return false
		} else {
			// Only the legacy files exist but they are invalid.
			// The administrator should remove the legacy files and re-register.
			log.WithFields(log.Fields{"old": legacyPaths.getAll()}).Warn(
				"The 'old' certificate files generated by the" +
					" Stork agent earlier than 2.5.1 were detected on" +
					" the disk. However, they are incomplete or invalid." +
					" They cannot be re-used. Please remove them and" +
					" re-register the Stork agent." +
					" See: https://kb.isc.org/stork-cert-paths",
			)
		}
	}
	return true
}
