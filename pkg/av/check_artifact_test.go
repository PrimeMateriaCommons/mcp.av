package av

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateVerdictFromSchema(t *testing.T) {
	schemaPath := filepath.Join("..", "..", "..", ".av", "contracts", "verdict.av")
	schema, err := LoadVerdictSchema(schemaPath)
	if err != nil {
		t.Fatalf("failed to load verdict.av: %v", err)
	}

	valid := &Verdict{
		ClaimID:      "c1",
		ClaimLevel:   "universal",
		ClaimKappa:   "sha256:" + strings.Repeat("1", 64),
		TheoryKappa:  "sha256:" + strings.Repeat("a", 64),
		ConeState:    "unattempted",
		Parameter:    "workflow",
		Method:       "lean4-kernel",
		ChainVerdict: "NOT_EVALUATED",
	}
	if err := ValidateVerdict(valid, schema); err != nil {
		t.Fatalf("expected valid verdict, got %v", err)
	}

	badClosed := *valid
	badClosed.ConeState = "closed"
	badClosed.Parameter = ""
	if err := ValidateVerdict(&badClosed, schema); err == nil || !strings.Contains(err.Error(), "CLI_OUTPUT_SCHEMA_VIOLATION") {
		t.Fatalf("expected CLI_OUTPUT_SCHEMA_VIOLATION for closed without cone, got %v", err)
	}
}

func TestCheckArtifactTransmissionGate(t *testing.T) {
	tmp := t.TempDir()
	localClaim := filepath.Join(tmp, "local.av")
	if err := os.WriteFile(localClaim, []byte(`{"name":"local-test","transmission":"local"}`), 0o600); err != nil {
		t.Fatalf("write temp claim: %v", err)
	}
	schemaPath := filepath.Join("..", "..", "..", ".av", "contracts", "verdict.av")
	if _, err := CheckArtifact("nonexistent-av-sdk", schemaPath, localClaim, ""); err == nil || !strings.Contains(err.Error(), "TRANSMISSION_NOT_AUTHORIZED") {
		t.Fatalf("expected TRANSMISSION_NOT_AUTHORIZED for local claim, got %v", err)
	}
	if _, err := CheckArtifact("nonexistent-av-sdk", schemaPath, localClaim, "approved-review"); err == nil || strings.Contains(err.Error(), "TRANSMISSION_NOT_AUTHORIZED") {
		t.Fatalf("expected local+declassifyReason to pass gate, got %v", err)
	}
	txClaim := filepath.Join(tmp, "tx.av")
	if err := os.WriteFile(txClaim, []byte(`{"name":"tx-test","transmission":"transmission"}`), 0o600); err != nil {
		t.Fatalf("write temp claim: %v", err)
	}
	if _, err := CheckArtifact("nonexistent-av-sdk", schemaPath, txClaim, ""); err == nil || strings.Contains(err.Error(), "TRANSMISSION_NOT_AUTHORIZED") {
		t.Fatalf("expected transmission claim to pass gate, got %v", err)
	}
	defaultClaim := filepath.Join(tmp, "default.av")
	if err := os.WriteFile(defaultClaim, []byte(`{"name":"default-test"}`), 0o600); err != nil {
		t.Fatalf("write temp claim: %v", err)
	}
	if _, err := CheckArtifact("nonexistent-av-sdk", schemaPath, defaultClaim, ""); err == nil || !strings.Contains(err.Error(), "TRANSMISSION_NOT_AUTHORIZED") {
		t.Fatalf("expected missing transmission field to default to local and refuse, got %v", err)
	}
}
