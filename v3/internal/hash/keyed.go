package hash

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"sync"
)

// BindingKeyEnv names the environment variable that, when set to a hex-encoded
// key, switches binding-method IDs from FNV to a keyed HMAC so the method table
// differs on every release build. Unset (every dev build, and the default CI
// path) keeps FNV, so the committed obfuscated bindings file is unchanged.
const BindingKeyEnv = "WAILS_BINDING_KEY"

// KeyedID derives a binding-method ID as the first 4 bytes (big-endian) of
// HMAC-SHA256(key, fqn).
func KeyedID(key []byte, fqn string) uint32 {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(fqn))
	return binary.BigEndian.Uint32(mac.Sum(nil)[:4])
}

// DecodeBindingKey decodes and validates a hex binding key. An empty string
// means "no key" (FNV); a malformed or too-short value is an error. Callers
// should validate at startup so a bad key fails the generate run with a clear
// message instead of silently producing an FNV table that the client rejects.
func DecodeBindingKey(hexKey string) ([]byte, error) {
	if hexKey == "" {
		return nil, nil
	}
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, fmt.Errorf("must be hex-encoded: %w", err)
	}
	if len(key) < 16 {
		return nil, fmt.Errorf("must be at least 16 bytes, have %d", len(key))
	}
	return key, nil
}

var decodedBindingKey = sync.OnceValue(func() []byte {
	key, err := DecodeBindingKey(os.Getenv(BindingKeyEnv))
	if err != nil {
		// GenerateBindings validates the key up front, so this only fires if
		// the generator is driven directly with a malformed key.
		panic(fmt.Sprintf("invalid %s: %v", BindingKeyEnv, err))
	}
	return key
})

// MethodID returns the binding ID for fqn: a keyed HMAC when BindingKeyEnv is
// set, FNV otherwise.
func MethodID(fqn string) uint32 {
	if key := decodedBindingKey(); len(key) > 0 {
		return KeyedID(key, fqn)
	}
	return Fnv(fqn)
}
