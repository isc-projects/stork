package storkutil

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pkg/errors"
)

// List all file paths in a given directory. It looks only at the top level.
// Returned paths may be sorted lexicographically.
func ListFilePaths(directory string, sortByPath bool) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		err = errors.Wrapf(err, "cannot list hook directory: %s", directory)
		return nil, err
	}

	files := []string{}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		files = append(files, filepath.Join(directory, entry.Name()))
	}

	// Sorts files by name
	if sortByPath {
		sort.Slice(files, func(i, j int) bool {
			return files[i] < files[j]
		})
	}

	return files, nil
}

// Resolves a relative path against the directory of the current executable.
// If the path is already absolute, it is returned as-is.
func ResolveRelativePathToExec(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}

	execPath, err := os.Executable()
	if err != nil {
		return "", errors.Wrap(err, "cannot determine the executable path")
	}

	// Resolve symlinks to get the real executable location.
	execPath, err = filepath.EvalSymlinks(execPath)
	if err != nil {
		return "", errors.Wrap(err, "cannot resolve the executable symlinks")
	}

	execDir := filepath.Dir(execPath)
	resolved := filepath.Join(execDir, path)
	return filepath.Clean(resolved), nil
}

// Iterates over the specified paths and returns the first path that
// exists. If none of them exists, it returns a default path.
func GetFirstExistingPathOrDefault(defaultPath string, paths ...string) string {
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil || !errors.Is(err, os.ErrNotExist) {
			return path
		}
	}
	return defaultPath
}

// From the given file path, returns filename without an extension.
func GetBaseName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

// Copy a file altogether with its permissions. If the target file exists, it
// is overwritten.
func CopyFile(targetPath, sourcePath string) (err error) {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return errors.Wrap(err, "cannot open source file")
	}
	defer func() {
		closeErr := sourceFile.Close()
		if err == nil && closeErr != nil {
			err = errors.Wrapf(closeErr, "failed to close source file '%s'", sourcePath)
		}
	}()
	sourceBuffer := bufio.NewReader(sourceFile)

	sourceInfo, err := sourceFile.Stat()
	if err != nil {
		return errors.Wrap(err, "cannot stat source file")
	}
	sourceMode := sourceInfo.Mode().Perm()

	targetFile, err := os.OpenFile(
		targetPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, sourceMode,
	)
	if err != nil {
		return errors.Wrap(err, "cannot open target file")
	}
	defer func() {
		closeErr := targetFile.Close()
		if err == nil && closeErr != nil {
			err = errors.Wrapf(closeErr, "failed to close target file '%s'", targetPath)
		}
	}()
	// Umask may modify the file permissions when the file is created. We
	// reassign them again to ensure they are exactly the same as the ones
	// for the source file.
	err = os.Chmod(targetPath, sourceMode)
	if err != nil {
		return errors.Wrap(err, "cannot copy source file permissions")
	}

	targetBuffer := bufio.NewWriter(targetFile)

	_, err = io.Copy(targetBuffer, sourceBuffer)
	return errors.Wrapf(err,
		"cannot copy file from '%s' to '%s'", sourcePath, targetPath,
	)
}
