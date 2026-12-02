// It is a small utility to resolve includes in the YAML files.
// It is a Go-written replacement for our Ruby/Rake replacement for the
// JavaScript yamlinc utility. It is used to merge the Swagger YAMLs into
// a single file.
//
// The motivation for reimplementing the original yamlinc in Ruby was to
// decouple the backend build from Node.js,making the toolchain required to
// compile Stork binaries smaller and simpler.
// The motivation for reimplementing it again in Go was to allow compiling
// Stork binaries using only the Go toolchain and by calling Go build in the
// standard way. So, Ruby could not be involved. We tried to implement it as a
// shell script, but due to recursion and regular expression matching, the
// result was not easily readable or maintainable.
package main

// In this tool, I used only the packages from the standard library. This
// means it uses different packages for error handling, logging, and CLI
// parsing than the primary Stork libraries. I didn't want to import any
// third-party packages here to avoid influencing any future refactoring of the
// primary packages. I believe it has no significant downsides, as this file is
// an internal-only utility.
import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// It is a format specified originally in the javanile/yamlinc library.
var includePattern = regexp.MustCompile(`^\s*\$include:\s*(\S+)\s*$`)

// Main function. It only wraps the run() function and calls os.Exit on the
// returned code. The os.Exit call is untestable (it causes panic).
func main() {
	os.Exit(run())
}

// Entry point. Parses the CLI flags and executes the logic.
// Exit codes: 1 - error, 2 - missing/invalid CLI flags.
func run() int {
	flagSet := flag.NewFlagSet("yamlinc", flag.ContinueOnError)
	// Setup logger to use the same output as the flag package.
	slog.SetDefault(slog.New(slog.NewTextHandler(flagSet.Output(), nil)))

	flagSet.Usage = func() {
		fmt.Fprint(
			flagSet.Output(),
			"Usage of yamlinc - tool to resolve YAML includes\n"+
				"\n"+
				"Resolves the includes in the YAML file recursively and"+
				" generates the final, compiled YAML file.\n"+
				"The include has the following format:\n"+
				"\n"+
				"    $include: <path_to_file>\n"+
				"\n"+
				"The path to the file is relative to the including file.\n"+
				"The include directive can be specified as a YAML hash key.\n"+
				"\n"+
				"Flags\n",
		)
		flagSet.PrintDefaults()
		fmt.Fprint(flagSet.Output(), "\n")
	}

	var inputPath, outputPath string
	flagSet.StringVar(&inputPath, "input", "", "input YAML file with includes")
	flagSet.StringVar(&outputPath, "output", "", "output YAML file")

	err := flagSet.Parse(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		slog.Error("Could not parse CLI flags", "error", err)
		return 2
	}

	if len(inputPath) == 0 {
		slog.Error("Include path must be provided")
	}
	if len(outputPath) == 0 {
		slog.Error("Output path must be provided")
	}
	if len(inputPath) == 0 || len(outputPath) == 0 {
		return 2
	}

	err = resolveYAMLIncludes(inputPath, outputPath)
	if err != nil {
		slog.Error("Failed to resolve includes", "error", err)
		return 1
	}
	return 0
}

// Resolves the includes in the YAML file recursively and generates the final,
// compiled YAML file.
//
// The include has the following format:
//
//	$include: <path_to_file>
//
// The path to the file is relative to the including file.
// The include directive can be specified as a YAML hash key.
//
// It doesn't parse the YAML file because it is possible to have multiple
// includes one-by-one in the same hash which is incompatible with YAML syntax.
// The function just looks for the include directive and replaces it with the
// content of the included file. It supports in-line comments.
//
// This implementation is trivial. It doesn't handle special cases. This tool
// was never design to be a general purpose utility. Missing parts are:
//
//   - It doesn't indent the included files. The includes must contain the proper
//     indentation.
//   - It has no protection against infinite recursion.
//   - It doesn't verify what files are included. Any file from the filesystem
//     can be included. (Idea: use os.Root if you want to achieve it.)
//   - It doesn't validate file after resolving.
func resolveYAMLIncludes(inputPath, outputPath string) error {
	resolvedLines, err := resolveIncludes(inputPath)
	if err != nil {
		err = fmt.Errorf("could not resolve the includes: %w", err)
		return err
	}

	outputContent := strings.Join(resolvedLines, "\n")
	err = os.WriteFile(outputPath, []byte(outputContent), 0o600)
	if err != nil {
		err = fmt.Errorf("could not write output file: %w", err)
		return err
	}
	return nil
}

// It is a helper function called recursively. It accepts a path to the YAML
// file, resolves the includes and return the combined lines.
func resolveIncludes(path string) ([]string, error) {
	baseDir := filepath.Dir(path)

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open file: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	var allResolvedLines []string
	lineIndex := -1
	for scanner.Scan() {
		lineIndex++
		line := scanner.Text()
		if match := includePattern.FindStringSubmatch(line); len(match) == 2 {
			include := match[1]
			includePath := filepath.Join(baseDir, include)

			resolvedLines, err := resolveIncludes(includePath)
			if err != nil {
				err = fmt.Errorf(
					"could not resolve include '%s' in line '%d' of file '%s': %w",
					include, lineIndex, path, err,
				)
				return nil, err
			}
			allResolvedLines = append(allResolvedLines, resolvedLines...)
		} else {
			allResolvedLines = append(allResolvedLines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		err = fmt.Errorf("an error occurred during resolving includes: %w", err)
		return nil, err
	}
	return allResolvedLines, nil
}
