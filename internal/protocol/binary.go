// Package protocol defines the binary protocol for envar communication.
package protocol

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// safeUint32 converts an int to uint32 with overflow protection.
func safeUint32(n int) (uint32, error) {
	if n < 0 || n > math.MaxUint32 {
		return 0, fmt.Errorf("value %d overflows uint32", n)
	}
	return uint32(n), nil
}

// WritePayload writes the environment variables to the writer using the binary protocol.
func WritePayload(w io.Writer, vars map[string]string) error {
	// Write the number of key-value pairs.
	count, err := safeUint32(len(vars))
	if err != nil {
		return fmt.Errorf("var count overflow: %w", err)
	}
	if err := binary.Write(w, binary.BigEndian, count); err != nil {
		return err
	}

	for k, v := range vars {
		// Write key length.
		keyLen, err := safeUint32(len(k))
		if err != nil {
			return fmt.Errorf("key length overflow: %w", err)
		}
		if err := binary.Write(w, binary.BigEndian, keyLen); err != nil {
			return err
		}
		// Write key bytes.
		if _, err := io.WriteString(w, k); err != nil {
			return err
		}
		// Write value length.
		valLen, err := safeUint32(len(v))
		if err != nil {
			return fmt.Errorf("value length overflow for key %q: %w", k, err)
		}
		if err := binary.Write(w, binary.BigEndian, valLen); err != nil {
			return err
		}
		// Write value bytes.
		if _, err := io.WriteString(w, v); err != nil {
			return err
		}
	}
	return nil
}

// ReadPayload reads the environment variables from the reader using the binary protocol.
func ReadPayload(r io.Reader) (map[string]string, error) {
	var numVars uint32
	if err := binary.Read(r, binary.BigEndian, &numVars); err != nil {
		return nil, err
	}

	vars := make(map[string]string)
	for i := uint32(0); i < numVars; i++ {
		// Read key length.
		var keyLen uint32
		if err := binary.Read(r, binary.BigEndian, &keyLen); err != nil {
			return nil, err
		}

		// Read key string.
		keyBytes := make([]byte, keyLen)
		if _, err := io.ReadFull(r, keyBytes); err != nil {
			return nil, err
		}
		key := string(keyBytes)

		// Read value length.
		var valLen uint32
		if err := binary.Read(r, binary.BigEndian, &valLen); err != nil {
			return nil, err
		}

		// Read value string.
		valBytes := make([]byte, valLen)
		if _, err := io.ReadFull(r, valBytes); err != nil {
			return nil, err
		}
		val := string(valBytes)

		vars[key] = val
	}

	return vars, nil
}
