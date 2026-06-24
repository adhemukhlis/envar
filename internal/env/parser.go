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
		vars[key] = parseValue(strings.TrimSpace(parts[1]))
	}
	return vars, scanner.Err()
}

func parseValue(val string) string {
	if val == "" {
		return ""
	}

	if val[0] == '"' || val[0] == '\'' {
		return parseQuotedValue(val, val[0])
	}

	if commentIdx := strings.Index(val, "#"); commentIdx != -1 {
		val = val[:commentIdx]
	}
	return strings.TrimSpace(val)
}

func parseQuotedValue(val string, quoteChar byte) string {
	closingIdx := -1
	escaped := false
	for i := 1; i < len(val); i++ {
		if escaped {
			escaped = false
			continue
		}
		if val[i] == '\\' {
			escaped = true
			continue
		}
		if val[i] == quoteChar {
			closingIdx = i
			break
		}
	}
	if closingIdx != -1 {
		content := val[1:closingIdx]
		return strings.ReplaceAll(content, `\`+string(quoteChar), string(quoteChar))
	}
	return val[1:]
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
