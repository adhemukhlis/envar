// Package main is the entrypoint for the envar server.
package main

import (
	"flag"
	"log"
	"os"
	"strconv"
	"strings"

	"envar/internal/crypto"
	"envar/internal/env"
	"envar/internal/server"
)

func main() {
	var cmd string
	// Support subcommand as the first argument.
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		cmd = os.Args[1]
		// Skip subcommand to parse remaining flags.
		os.Args = append([]string{os.Args[0]}, os.Args[2:]...)
	}

	envFile := flag.String("env-file", ".env", "Path to the .env file")
	port := flag.Int("port", 9000, "Port to listen on")
	secretFile := flag.String("secret-file", ".envar.encrypted", "Path to the encrypted secret file")
	flag.Parse()

	if cmd == "" {
		if flag.NArg() > 0 {
			cmd = flag.Arg(0)
		} else {
			cmd = "start"
		}
	}

	switch cmd {
	case "enc":
		runEnc(*envFile, *secretFile)
	case "start":
		runStart(*envFile, *secretFile, *port)
	default:
		log.Fatalf("Unknown command %q. Expected 'start' or 'enc'", cmd) //nolint:gosec // Taint is false positive for CLI command validation.
	}
}

func runEnc(envFilePath, secretFilePath string) {
	vars, err := env.LoadFile(envFilePath)
	if err != nil {
		log.Fatalf("Failed to load env file %s: %v", envFilePath, err)
	}

	secretKey := vars["SECRET_KEY"]
	if secretKey == "" {
		secretKey = os.Getenv("SECRET_KEY")
	}
	if secretKey == "" {
		log.Fatal("Error: SECRET_KEY is not defined in env file or OS environment variables")
	}

	// Exclude PORT and SECRET_KEY from the shared variables.
	filteredVars := make(map[string]string)
	for k, v := range vars {
		if k == "PORT" || k == "SECRET_KEY" {
			continue
		}
		filteredVars[k] = v
	}

	serialized := env.Serialize(filteredVars)
	encryptedStr, err := crypto.Encrypt([]byte(serialized), secretKey)
	if err != nil {
		log.Fatalf("Failed to encrypt environment variables: %v", err)
	}

	if err := os.WriteFile(secretFilePath, []byte(encryptedStr), 0o600); err != nil { //nolint:gosec // Path is configurable via CLI flag.
		log.Fatalf("Failed to write encrypted secret file %s: %v", secretFilePath, err)
	}

	log.Printf("Successfully encrypted environment variables from %s to %s", envFilePath, secretFilePath)
}

func runStart(envFilePath, secretFilePath string, defaultPort int) {
	// Attempt to load the env file if it exists to retrieve PORT and SECRET_KEY.
	var envVars map[string]string
	if _, err := os.Stat(envFilePath); err == nil {
		var errLoad error
		envVars, errLoad = env.LoadFile(envFilePath)
		if errLoad != nil {
			log.Fatalf("Failed to load env file %s: %v", envFilePath, errLoad)
		}
	}

	// Get the listening port.
	actualPort := defaultPort
	portSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			portSet = true
		}
	})

	if !portSet {
		if envPortStr, ok := envVars["PORT"]; ok {
			actualPort = getPortOrDefault(envPortStr, actualPort)
		} else if osPortStr := os.Getenv("PORT"); osPortStr != "" {
			actualPort = getPortOrDefault(osPortStr, actualPort)
		}
	}

	// Get the secret key.
	secretKey := envVars["SECRET_KEY"]
	if secretKey == "" {
		secretKey = os.Getenv("SECRET_KEY")
	}
	if secretKey == "" {
		log.Fatal("Error: SECRET_KEY is not defined in env file or OS environment variables, cannot decrypt secrets")
	}

	// Read the encrypted secret file.
	encryptedBytes, err := os.ReadFile(secretFilePath) //nolint:gosec // Path is configurable via CLI flag.
	if err != nil {
		log.Fatalf("Failed to read encrypted secret file %s: %v. Please run encryption mode first: ./bin/server enc", secretFilePath, err)
	}

	// Decrypt the variables.
	decryptedBytes, err := crypto.Decrypt(string(encryptedBytes), secretKey)
	if err != nil {
		log.Fatalf("Failed to decrypt environment variables from %s: %v", secretFilePath, err)
	}

	// Parse the decrypted variables.
	vars, err := env.ParseBytes(decryptedBytes)
	if err != nil {
		log.Fatalf("Failed to parse decrypted environment variables: %v", err)
	}

	// Ensure PORT and SECRET_KEY are excluded.
	delete(vars, "PORT")
	delete(vars, "SECRET_KEY")

	if err := server.Start(actualPort, vars); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func getPortOrDefault(envPortStr string, defaultPort int) int {
	p, err := strconv.Atoi(envPortStr)
	if err != nil {
		log.Printf("Warning: invalid PORT value: %q, using default %d", envPortStr, defaultPort) //nolint:gosec // Taint is false positive for port number format error.
		return defaultPort
	}
	return p
}
