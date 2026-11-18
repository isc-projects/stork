package storkutil

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	storktest "isc.org/stork/server/test"
	"isc.org/stork/testutil"
)

// Test that the listing function finds the expected paths.
func TestListFilePaths(t *testing.T) {
	// Arrange
	directory := "testdata/files"

	// Act
	paths, err := ListFilePaths(directory, false)

	// Assert
	require.NoError(t, err)
	require.Len(t, paths, 5)
}

// Test that the listing function returns an error if the directory doesn't
// exist.
func TestListFilePathsForInvalidDirectory(t *testing.T) {
	// Arrange
	sb := testutil.NewSandbox()
	defer sb.Close()
	directory := path.Join(sb.BasePath, "non-exist-directory")

	// Act
	paths, err := ListFilePaths(directory, false)

	// Assert
	require.Nil(t, paths)
	require.Error(t, err)
}

// Test that the listing function returns the paths relative to a given directory
// prefixed by this directory.
func TestListFilePathsStartWithDirectory(t *testing.T) {
	// Arrange
	directory := "testdata/files"

	// Act
	paths, _ := ListFilePaths(directory, false)

	// Assert
	for _, path := range paths {
		require.True(t, strings.HasPrefix(path, directory+"/"))
	}
}

// Test that the listing function search only in the top directory.
func TestListFilePathsOnlyTopLevel(t *testing.T) {
	// Arrange
	directory := "testdata/files"

	// Act
	paths, _ := ListFilePaths(directory, false)

	// Assert
	for _, path := range paths {
		require.NotContains(t, path, "/dir/")
	}
}

// Test that the returned paths are sorted if requested.
func TestListFilePathsSort(t *testing.T) {
	// Arrange
	directory := "testdata/files"

	// Act
	paths, _ := ListFilePaths(directory, true)

	// Assert
	for i := 1; i < len(paths); i++ {
		require.LessOrEqual(t, paths[i-1], paths[i])
	}
}

// Test that first directory is returned if all directories exist.
func TestGetFirstExistingPathOrDefaultFirstDirectory(t *testing.T) {
	sandbox := testutil.NewSandbox()
	defer sandbox.Close()
	dir0, err := sandbox.Join("dir0")
	require.NoError(t, err)
	dir1, err := sandbox.Join("dir1")
	require.NoError(t, err)
	dir2, err := sandbox.Join("dir2")
	require.NoError(t, err)
	require.Equal(t, dir0, GetFirstExistingPathOrDefault("default", dir0, dir1, dir2))
}

// Test that second directory is returned if first directory does not exist.
func TestGetFirstExistingPathOrDefaultSecondDirectory(t *testing.T) {
	sandbox := testutil.NewSandbox()
	defer sandbox.Close()
	dir1, err := sandbox.Join("dir1")
	require.NoError(t, err)
	dir2, err := sandbox.Join("dir2")
	require.NoError(t, err)
	require.Equal(t, dir1, GetFirstExistingPathOrDefault("default", "non-existing", dir1, dir2))
}

// Test that third directory is returned if first two directories do not exist.
func TestGetFirstExistingPathOrDefaultThirdDirectory(t *testing.T) {
	sandbox := testutil.NewSandbox()
	defer sandbox.Close()
	dir2, err := sandbox.Join("dir2")
	require.NoError(t, err)
	require.Equal(t, dir2, GetFirstExistingPathOrDefault("default", "non-existing", "another-non-existing", dir2))
}

// Test that the default directory is returned when no directories exist.
func TestGetFirstExistingPathOrDefaultDefaultDirectory(t *testing.T) {
	require.Equal(t, "default", GetFirstExistingPathOrDefault("default", "non-existing", "another-non-existing", "yet-another-non-existing"))
}

// Test that an absolute path is returned as-is.
func TestResolveRelativePathToExecAbsolutePath(t *testing.T) {
	// Arrange
	absPath := "/usr/lib/stork-server/hooks"

	// Act
	resolved, err := ResolveRelativePathToExec(absPath)

	// Assert
	require.NoError(t, err)
	require.Equal(t, absPath, resolved)
}

// Test that a relative path is resolved against the executable directory.
func TestResolveRelativePathToExecRelativePath(t *testing.T) {
	// Arrange
	relPath := "../lib/stork-server/hooks"

	// Act
	resolved, err := ResolveRelativePathToExec(relPath)

	// Assert
	require.NoError(t, err)
	require.True(t, filepath.IsAbs(resolved))

	execPath, _ := os.Executable()
	execPath, _ = filepath.EvalSymlinks(execPath)
	execDir := filepath.Dir(execPath)
	expected := filepath.Clean(filepath.Join(execDir, relPath))
	require.Equal(t, expected, resolved)
}

// Test that the filename without an extension is extracted from the path.
func TestGetBaseName(t *testing.T) {
	cases := []struct {
		name     string
		path     string
		expected string
	}{
		{"absolute path", "/etc/stork/server.env", "server"},
		{"relative path", "config/kea-dhcp4.conf", "kea-dhcp4"},
		{"file name only", "agent.log", "agent"},
		{"no extension", "/usr/bin/stork-agent", "stork-agent"},
		{"multiple extensions", "/tmp/backup.tar.gz", "backup.tar"},
		{"trailing dot", "/tmp/file.", "file"},
		{"dot in directory name", "/etc/kea.d/config", "config"},
		{"trailing slash", "/var/lib/stork/", "stork"},
		{"hidden file", "/home/user/.bashrc", ""},
		{"hidden file with extension", "/home/user/.config.json", ".config"},
		{"root", "/", "/"},
		{"empty path", "", "."},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.expected, GetBaseName(c.path))
		})
	}
}

// Test that the files are copied properly.
func TestCopyFile(t *testing.T) {
	// Arrange
	sandbox := testutil.NewSandbox()
	sourcePath, _ := sandbox.Write("source", "value")
	targetPath := filepath.Join(sandbox.BasePath, "target")

	t.Run("default permissions", func(t *testing.T) {
		// Act
		err := CopyFile(targetPath, sourcePath)

		// Assert
		require.NoError(t, err)
		targetContent, err := os.ReadFile(targetPath)
		require.NoError(t, err)
		require.Equal(t, targetContent, []byte("value"))
		targetInfo, err := os.Stat(targetPath)
		require.NoError(t, err)
		require.EqualValues(t, 0o644, targetInfo.Mode().Perm())
		// The source file remains the same.
		sourceContent, err := os.ReadFile(sourcePath)
		require.NoError(t, err)
		require.Equal(t, sourceContent, []byte("value"))
	})

	t.Run("readonly permissions", func(t *testing.T) {
		_ = os.Chmod(sourcePath, 0o400)
		_ = os.Remove(targetPath)

		// Act
		err := CopyFile(targetPath, sourcePath)

		// Assert
		require.NoError(t, err)
		targetContent, err := os.ReadFile(targetPath)
		require.NoError(t, err)
		require.Equal(t, targetContent, []byte("value"))
		targetInfo, err := os.Stat(targetPath)
		require.NoError(t, err)
		require.EqualValues(t, 0o400, targetInfo.Mode().Perm())
		// The source file remains the same.
		sourceContent, err := os.ReadFile(sourcePath)
		require.NoError(t, err)
		require.Equal(t, sourceContent, []byte("value"))
	})

	t.Run("all permissions", func(t *testing.T) {
		_ = os.Chmod(sourcePath, 0o777)
		_ = os.Remove(targetPath)

		// Act
		err := CopyFile(targetPath, sourcePath)

		// Assert
		require.NoError(t, err)
		targetContent, err := os.ReadFile(targetPath)
		require.NoError(t, err)
		require.Equal(t, targetContent, []byte("value"))
		targetInfo, err := os.Stat(targetPath)
		require.NoError(t, err)
		require.EqualValues(t, 0o777, targetInfo.Mode())
		// The source file remains the same.
		sourceContent, err := os.ReadFile(sourcePath)
		require.NoError(t, err)
		require.Equal(t, sourceContent, []byte("value"))
	})

	t.Run("existing target file with writable permissions", func(t *testing.T) {
		_ = os.Chmod(sourcePath, 0o644)
		_ = os.Remove(targetPath)
		_ = os.WriteFile(targetPath, []byte("target"), 0o644)

		// Act
		err := CopyFile(targetPath, sourcePath)

		// Assert
		require.NoError(t, err)
		targetContent, err := os.ReadFile(targetPath)
		require.NoError(t, err)
		require.Equal(t, targetContent, []byte("value"))
		// The source file remains the same.
		sourceContent, err := os.ReadFile(sourcePath)
		require.NoError(t, err)
		require.Equal(t, sourceContent, []byte("value"))
	})
}

// Test that the coping errors are handled. Checks some scenarios.
func TestCopyFileFail(t *testing.T) {
	// Arrange
	sandbox := testutil.NewSandbox()
	sourcePath, _ := sandbox.Write("source", "value")
	targetPath := filepath.Join(sandbox.BasePath, "target")
	nonExistPath := filepath.Join(sandbox.BasePath, "non-exist")
	unavailablePath := filepath.Join(sandbox.BasePath, "non-exist-dir", "unavailable")

	t.Run("missing source", func(t *testing.T) {
		// Act
		err := CopyFile(nonExistPath, targetPath)

		// Assert
		require.ErrorContains(t, err, "cannot open source file")
		require.ErrorContains(t, err, "no such file or directory")
		// The source file remains the same.
		sourceContent, err := os.ReadFile(sourcePath)
		require.NoError(t, err)
		require.Equal(t, sourceContent, []byte("value"))
	})

	t.Run("unavailable source", func(t *testing.T) {
		// Act
		err := CopyFile(targetPath, unavailablePath)

		// Assert
		require.ErrorContains(t, err, "cannot open source file")
		require.ErrorContains(t, err, "no such file or directory")
		// The source file remains the same.
		sourceContent, err := os.ReadFile(sourcePath)
		require.NoError(t, err)
		require.Equal(t, sourceContent, []byte("value"))
	})

	t.Run("unavailable target", func(t *testing.T) {
		// Act
		err := CopyFile(unavailablePath, sourcePath)

		// Assert
		require.ErrorContains(t, err, "cannot open target file")
		require.ErrorContains(t, err, "no such file or directory")
		// The source file remains the same.
		sourceContent, err := os.ReadFile(sourcePath)
		require.NoError(t, err)
		require.Equal(t, sourceContent, []byte("value"))
	})

	t.Run("existing target file with no writable permissions", func(t *testing.T) {
		storktest.SkipIfCurrentUserIgnoresFilePermissions(t)

		_ = os.Chmod(sourcePath, 0o644)
		existingTargetPath, _ := sandbox.Write("existing-target", "existing")
		_ = os.Chmod(existingTargetPath, 0o400)

		// Act
		err := CopyFile(existingTargetPath, sourcePath)

		// Assert
		require.ErrorContains(t, err, "cannot open target file")
		require.ErrorContains(t, err, "permission denied")
		// The source file remains the same.
		sourceContent, err := os.ReadFile(sourcePath)
		require.NoError(t, err)
		require.Equal(t, sourceContent, []byte("value"))
	})

	t.Run("source file with no writable permissions", func(t *testing.T) {
		storktest.SkipIfCurrentUserIgnoresFilePermissions(t)

		_ = os.Chmod(sourcePath, 0o000)

		// Act
		err := CopyFile(targetPath, sourcePath)

		// Assert
		require.ErrorContains(t, err, "cannot open source file")
		require.ErrorContains(t, err, "permission denied")
		// The source file remains the same.
		_ = os.Chmod(sourcePath, 0o400)
		sourceContent, err := os.ReadFile(sourcePath)
		require.NoError(t, err)
		require.Equal(t, sourceContent, []byte("value"))
	})
}
