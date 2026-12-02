package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"isc.org/stork/testutil"
)

// Returns a path for the output file in the sandbox.
// The sandbox is closed after the test ends.
func getOutputPath(t *testing.T) string {
	sb := testutil.NewSandbox()
	t.Cleanup(sb.Close)
	return filepath.Join(sb.BasePath, "output")
}

// Test that the include-free YAML file is processed properly.
func TestResolveWithoutIncludes(t *testing.T) {
	// Arrange
	outputPath := getOutputPath(t)

	// Act
	err := resolveYAMLIncludes("testdata/top.yaml", outputPath)

	// Assert
	require.NoError(t, err)
	content, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	require.EqualValues(t, "foo: 42", content)
}

// Test that the includes in the YAML file are resolved properly.
func TestResolveIncludes(t *testing.T) {
	// Arrange
	outputPath := getOutputPath(t)

	// Act
	err := resolveYAMLIncludes("testdata/nested.yaml", outputPath)

	// Assert
	require.NoError(t, err)
	content, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	require.Equal(t,
		"foo: 42\n"+
			"\nbaz:\n"+
			"# The key-value is indented by 2 spaces.\n"+
			"  bar: 24",
		string(content))
}

// Test that the include without path is ignored.
func TestResolveEmptyInclude(t *testing.T) {
	// Arrange
	outputPath := getOutputPath(t)

	// Act
	err := resolveYAMLIncludes("testdata/empty-include.yaml", outputPath)

	// Assert
	require.NoError(t, err)
	content, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	require.Equal(t,
		"$include:",
		string(content))
}

// Test that the include in invalid YAML file is resolved.
func TestResolveInvalidYAML(t *testing.T) {
	// Arrange
	outputPath := getOutputPath(t)

	// Act
	err := resolveYAMLIncludes("testdata/invalid.yaml", outputPath)

	// Assert
	require.NoError(t, err)
	content, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	require.Equal(t,
		":::::INVALID YAML:::::\n"+
			"foo: 42",
		string(content))
}

// Test that the an error is returned if the included path doesn't exist.
func TestResolveIncludeNotExists(t *testing.T) {
	// Arrange
	outputPath := getOutputPath(t)

	// Act
	err := resolveYAMLIncludes("testdata/non-existing-include.yaml", outputPath)

	// Assert
	// The error message must contain a location of the invalid include.
	require.ErrorContains(t, err, "in line '2' of file 'testdata/non-existing-include.yaml'")
	// The error message must contain the invalid include path.
	require.ErrorContains(t, err, "non-exist.yaml")
}

// Test that the CLI arguments are parsed and applied as expected.
func TestRunOK(t *testing.T) {
	// Arrange
	outputPath := getOutputPath(t)

	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{
		"yamlinc",
		"-input", "testdata/top.yaml",
		"-output", outputPath,
	}

	// Act
	status := run()

	// Assert
	require.Zero(t, status)
	content, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	require.EqualValues(t, "foo: 42", content)
}

// Test that the status 2 is returned if CLI arguments are incorrect.
func TestRunCLIError(t *testing.T) {
	// Arrange
	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{
		"yamlinc",
		"-input", "testdata/top.yaml",
		// Missing -output flag.
	}

	// Act
	status := run()

	// Assert
	require.Equal(t, 2, status)
}

// Test that the status 1 is returned if execution error occurred.
func TestRunExecutionError(t *testing.T) {
	// Arrange
	outputPath := getOutputPath(t)

	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{
		"yamlinc",
		"-input", "testdata/non-existing-include.yaml",
		"-output", outputPath,
	}

	// Act
	_, stderrBytes, err := testutil.CaptureOutput(func() {
		status := run()
		require.Equal(t, 1, status)
	})

	// Assert
	require.NoError(t, err)
	stderr := string(stderrBytes)
	// The error message must contain a location of the invalid include.
	require.Contains(t, stderr, "in line '2' of file 'testdata/non-existing-include.yaml'")
	// The error message must contain the invalid include path.
	require.Contains(t, stderr, "non-exist.yaml")
}

// Test that the help is printed for -help flag.
func TestRunPrintHelp(t *testing.T) {
	// Arrange
	defer testutil.CreateOsArgsRestorePoint()()
	os.Args = []string{
		"yamlinc",
		"-help",
	}

	// Act
	_, stderrBytes, err := testutil.CaptureOutput(func() {
		status := run()
		require.Zero(t, status)
	})

	// Assert
	stderr := string(stderrBytes)
	require.NoError(t, err)
	// The header is printed.
	require.Contains(t, stderr, "Usage of yamlinc")
	// The arguments are printed.
	require.Contains(t, stderr, "-input string")
	require.Contains(t, stderr, "-output string")
	// The include format is printed.
	require.Contains(t, stderr, "$include: <path_to_file>")
}
