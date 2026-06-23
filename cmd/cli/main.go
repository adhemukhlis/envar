// Package main is the entrypoint for the envar client.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"envar/internal/protocol"
)

var envarRegex = regexp.MustCompile(`\{\{envar\.([a-zA-Z0-9_-]+)\}\}`)

func main() {
	if err := run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		log.Fatal(err)
	}
}

func run() error {
	defaultAddr := "localhost:9000"
	if envAddr := os.Getenv("ENVAR_ADDR"); envAddr != "" {
		defaultAddr = envAddr
	}
	addr := flag.String("addr", defaultAddr, "Address of the envar server (can also be set via ENVAR_ADDR env var)")
	config := flag.String("config", ".envar", "Path to the .envar mapping file")
	exportMode := flag.Bool("export", false, "Print variables as shell export statements")
	flag.Parse()

	// Load mapping from config file.
	mapping, err := parseConfig(*config)
	if err != nil {
		return fmt.Errorf("failed to load config file %s: %w", *config, err)
	}

	// Connect to envar server.
	conn, err := net.Dial("tcp", *addr) //nolint:gosec // SSRF is by design as address is configurable.
	if err != nil {
		return fmt.Errorf("failed to connect to envar at %s: %w", *addr, err)
	}
	defer func() {
		if cerr := conn.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to close connection: %v\n", cerr)
		}
	}()

	// Read variables using binary protocol.
	serverVars, err := protocol.ReadPayload(conn)
	if err != nil {
		return fmt.Errorf("failed to read payload from server: %w", err)
	}

	// Expand templates from the mapping.
	vars, err := expandVars(mapping, serverVars)
	if err != nil {
		return fmt.Errorf("failed to expand variables: %w", err)
	}

	args := flag.Args()

	if *exportMode {
		exportVariables(vars)
		return nil
	}

	if len(args) == 0 {
		fmt.Printf("Successfully connected to envar (%s). Reading variables...\n", *addr)
		fmt.Printf("Received %d variables from server.\n\n", len(vars))
		for key, val := range vars {
			fmt.Printf("=> %s = %s\n", key, val)
		}
		fmt.Println("\nFinished reading all environment variables!")
		return nil
	}

	return runSubprocess(args, vars)
}

func exportVariables(vars map[string]string) {
	for key, val := range vars {
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		fmt.Printf("export %s=%q\n", key, val)
	}
}

func runSubprocess(args []string, vars map[string]string) error {
	// Subprocess runner mode: set environments and exec child process.
	for key, val := range vars {
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, val); err != nil {
			return fmt.Errorf("failed to set env var %s: %w", key, err)
		}
	}

	cmd := exec.Command(args[0], args[1:]...) //nolint:gosec // Subprocess runner by design.
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = os.Environ()

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to run command: %w", err)
	}
	return nil
}

func expandVars(mapping, serverVars map[string]string) (map[string]string, error) {
	result := make(map[string]string)
	for targetKey, templateVal := range mapping {
		// Find all matches for {{envar.VAR_NAME}}
		matches := envarRegex.FindAllStringSubmatch(templateVal, -1)
		for _, match := range matches {
			if len(match) < 2 {
				continue
			}
			serverKey := match[1]
			if _, exists := serverVars[serverKey]; !exists {
				return nil, fmt.Errorf("variable %q required by .envar mapping is not provided by Envar server", serverKey)
			}
		}

		// Perform the replacement
		expanded := envarRegex.ReplaceAllStringFunc(templateVal, func(match string) string {
			submatches := envarRegex.FindStringSubmatch(match)
			if len(submatches) < 2 {
				return match
			}
			return serverVars[submatches[1]]
		})
		result[targetKey] = expanded
	}
	return result, nil
}

func parseConfig(path string) (map[string]string, error) {
	f, err := os.Open(path) //nolint:gosec // Path comes from CLI flag — config file inclusion by design.
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to close %s: %v\n", path, cerr)
		}
	}()

	mapping := make(map[string]string)
	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		key, val, err := parseConfigLine(strings.TrimSpace(scanner.Text()), lineNum)
		if err != nil {
			return nil, err
		}
		if key != "" {
			mapping[key] = val
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if len(mapping) == 0 {
		return nil, errors.New("config file is empty")
	}

	return mapping, nil
}

func parseConfigLine(line string, lineNum int) (string, string, error) {
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", nil
	}

	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid format at line %d: must be KEY=VALUE", lineNum)
	}

	key := strings.TrimSpace(parts[0])
	val := strings.TrimSpace(parts[1])

	if key == "" {
		return "", "", fmt.Errorf("invalid format at line %d: key cannot be empty", lineNum)
	}
	if val == "" {
		return "", "", fmt.Errorf("invalid format at line %d: value cannot be empty", lineNum)
	}

	// Remove surrounding quotes if they exist (standard behavior for .env files).
	if len(val) >= 2 && (val[0] == '"' && val[len(val)-1] == '"' || val[0] == '\'' && val[len(val)-1] == '\'') {
		val = val[1 : len(val)-1]
	}

	return key, val, nil
}
