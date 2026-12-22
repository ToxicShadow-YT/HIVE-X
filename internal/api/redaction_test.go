package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/CarterPerez-dev/hive/pkg/types"
)

func TestRedactServiceDataMasksNestedSecretsAndPreservesEvidence(t *testing.T) {
	input := json.RawMessage(`{"username":"test-user","password":"synthetic-only","metadata":{"authorization":"Bearer fake-token","path":"/login","raw":"PASS ftp-secret; token=raw-token"},"command":"curl -u user:curl-secret https://example.test"}`)
	output := string(redactServiceData(input))
	for _, secret := range []string{"synthetic-only", "Bearer fake-token", "ftp-secret", "raw-token", "curl-secret"} {
		if strings.Contains(output, secret) {
			t.Fatalf("redacted output contains secret %q: %s", secret, output)
		}
	}
	for _, evidence := range []string{"[REDACTED]", "test-user", "/login", "https://example.test"} {
		if !strings.Contains(output, evidence) {
			t.Fatalf("redacted output lost %q: %s", evidence, output)
		}
	}
}

func TestRedactEventDoesNotMutateStoredEvent(t *testing.T) {
	event := &types.Event{ServiceData: json.RawMessage(`{"password":"synthetic-only"}`)}
	clean := redactEvent(event)
	if strings.Contains(string(clean.ServiceData), "synthetic-only") {
		t.Fatal("response event retained the password")
	}
	if !strings.Contains(string(event.ServiceData), "synthetic-only") {
		t.Fatal("redaction unexpectedly mutated the stored event")
	}
}
