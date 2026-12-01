package rancher

import (
	"encoding/json"
	"strings"
	"testing"
)

// Rancher 2.12 rejects caBundle: "" (format: byte), so an empty one is left out.
func TestRegistryOmitsEmptyCaBundle(t *testing.T) {
	b, err := json.Marshal(Registry{AuthConfigSecretName: "auth", InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "caBundle") {
		t.Fatalf("empty caBundle sent: %s", b)
	}
	b, err = json.Marshal(Registry{AuthConfigSecretName: "auth", CaBundle: "LS0tLS1C"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"caBundle":"LS0tLS1C"`) {
		t.Fatalf("caBundle dropped: %s", b)
	}
}
