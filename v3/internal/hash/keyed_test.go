package hash

import "testing"

func TestKeyedIDDiffersFromFnvAndByKey(t *testing.T) {
	const fqn = "github.com/example/app.Service.Method"
	k1 := []byte("0123456789abcdef0123456789abcdef")
	k2 := []byte("fedcba9876543210fedcba9876543210")

	if KeyedID(k1, fqn) == Fnv(fqn) {
		t.Fatal("keyed ID equals FNV; key had no effect")
	}
	if KeyedID(k1, fqn) == KeyedID(k2, fqn) {
		t.Fatal("different keys produced the same ID")
	}
	if KeyedID(k1, fqn) != KeyedID(k1, fqn) {
		t.Fatal("keyed ID is not deterministic")
	}
	if KeyedID(k1, "a.B.C") == KeyedID(k1, "a.B.D") {
		t.Fatal("different FQNs produced the same ID")
	}
}

func TestDecodeBindingKey(t *testing.T) {
	if k, err := DecodeBindingKey(""); err != nil || k != nil {
		t.Fatalf("empty key: got (%v, %v), want (nil, nil)", k, err)
	}
	if _, err := DecodeBindingKey("nothex!!"); err == nil {
		t.Fatal("malformed hex accepted")
	}
	if _, err := DecodeBindingKey("00112233"); err == nil {
		t.Fatal("too-short key accepted")
	}
	k, err := DecodeBindingKey("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
	if len(k) != 16 {
		t.Fatalf("decoded length = %d, want 16", len(k))
	}
}
