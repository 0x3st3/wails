package application

import (
	"regexp"
	"testing"
)

func TestWebviewDataStoreID(t *testing.T) {
	id := webviewDataStoreID("/data/paypal/profiles/a")
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(id) {
		t.Fatalf("id %q is not a version 5 UUID", id)
	}
	if again := webviewDataStoreID("/data/paypal/profiles/a/"); again != id {
		t.Fatalf("same path gave %q and %q", id, again)
	}
	if other := webviewDataStoreID("/data/paypal/profiles/b"); other == id {
		t.Fatal("different paths share a store")
	}
}
