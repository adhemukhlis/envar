// Package env provides functions to parse environment variable files.
package env

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"
)

// LoadFile reads a .env file and returns a map of variables.
func LoadFile(path string) (map[string]string, error) {
	content, err := os.ReadFile(path) //nolint:gosec // Path comes from CLI flag — file inclusion by design.
	if err != nil {
		return nil, fmt.Errorf("read env file: %w", err)
	}
	return ParseBytes(content)
}

// ParseBytes parses environment variable content from a byte slice.
func ParseBytes(content []byte) (map[string]string, error) {
	vars := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		// Remove surrounding quotes if they exist (standard behavior for .env files).
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}

		vars[key] = val
	}
	return vars, scanner.Err()
}

// Serialize serializes a map of environment variables to a standard KEY=VALUE string.
// Keys are sorted alphabetically to ensure deterministic output.
func Serialize(vars map[string]string) string {
	keys := make([]string, 0, len(vars))
	for k := range vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&sb, "%s=%s\n", k, vars[k])
	}
	return sb.String()
}
