package av

import (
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
