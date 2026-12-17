package av

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

var sha256Pattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

type VerdictSchema struct {
	D8Constraints struct {
		ClosedStates               []string          `json:"closed_states"`
		ParameterMap               map[string]string `json:"parameter_map"`
		GovPrefixRequiresUniversal bool              `json:"gov_prefix_requires_universal"`
	} `json:"d8_constraints"`
}

func LoadVerdictSchema(schemaPath string) (*VerdictSchema, error) {
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("load verdict schema: %w", err)
	}
	var s VerdictSchema
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("parse verdict schema: %w", err)
	}
	return &s, nil
}

type Verdict struct {
	ClaimID       string          `json:"claim_id"`
	ClaimLevel    string          `json:"claim_level"`
	ClaimKappa    string          `json:"claim_kappa"`
	TheoryKappa   string          `json:"theory_kappa"`
	ConeState     string          `json:"cone_state"`
	Parameter     string          `json:"parameter,omitempty"`
	Cone          []string        `json:"cone,omitempty"`
	Method        string          `json:"method"`
	Witness       json.RawMessage `json:"witness,omitempty"`
	NegationProof string          `json:"negation_proof,omitempty"`
	ChainVerdict  string          `json:"chain_verdict"`
}

func ValidateVerdict(v *Verdict, schema *VerdictSchema) error {
	if v.ClaimID == "" || v.ClaimLevel == "" || v.Method == "" || v.ChainVerdict == "" {
		return errors.New("CLI_OUTPUT_SCHEMA_VIOLATION: missing required verdict field")
	}
	if v.ClaimLevel != "universal" && v.ClaimLevel != "instance" {
		return fmt.Errorf("CLI_OUTPUT_SCHEMA_VIOLATION: invalid claim_level %q", v.ClaimLevel)
	}
	if schema.D8Constraints.GovPrefixRequiresUniversal && strings.HasPrefix(v.ClaimID, "gov-") && v.ClaimLevel != "universal" {
		return errors.New("CLI_OUTPUT_SCHEMA_VIOLATION: gov-* claim must have claim_level='universal'")
	}
	if !sha256Pattern.MatchString(v.ClaimKappa) || !sha256Pattern.MatchString(v.TheoryKappa) {
		return errors.New("CLI_OUTPUT_SCHEMA_VIOLATION: invalid kappa format")
	}
	isClosed := false
	for _, cs := range schema.D8Constraints.ClosedStates {
		if v.ConeState == cs {
			isClosed = true
			break
		}
	}
	if isClosed {
		if v.Parameter != "" {
			return fmt.Errorf("CLI_OUTPUT_SCHEMA_VIOLATION: closed state %q must not carry parameter", v.ConeState)
		}
		if len(v.Cone) == 0 {
			return fmt.Errorf("CLI_OUTPUT_SCHEMA_VIOLATION: closed state %q requires non-empty cone", v.ConeState)
		}
		if v.ConeState == "closed_negation" && (len(v.Witness) == 0 || v.NegationProof == "") {
			return errors.New("CLI_OUTPUT_SCHEMA_VIOLATION: closed_negation requires witness and negation_proof")
		}
		return nil
	}
	expectedParam, ok := schema.D8Constraints.ParameterMap[v.ConeState]
	if !ok {
		return fmt.Errorf("CLI_OUTPUT_SCHEMA_VIOLATION: unknown cone_state %q", v.ConeState)
	}
	if len(v.Cone) > 0 {
		return fmt.Errorf("CLI_OUTPUT_SCHEMA_VIOLATION: non-closed state %q must not carry cone", v.ConeState)
	}
	if v.Parameter != expectedParam {
		return fmt.Errorf("CLI_OUTPUT_SCHEMA_VIOLATION: state %q requires parameter=%q, got %q", v.ConeState, expectedParam, v.Parameter)
	}
	return nil
}

// CheckArtifact invokes av-sdk check --json and validates the output against schemaPath.
//   - Output boundary gate: reads `transmission` ("local" | "processing" | "transmission", default "local")
//     directly from filePath and calls TransmissionAuthorized(label, declassifyReason) (replicated in Go
//     by convention with av-sdk::transmission_authorized). Direct references only; derivation-propagation
//     is not implemented.
//   - Channel constraint: av-sdk must write JSON only to stdout (no stderr) on exit 0/1/2.
//   - Schema assumption: schemaPath is resolved by the caller; absence fails closed (TOOL_ERROR),
//     and schema integrity is covered by scripts/audit.sh rather than re-checked at runtime.
func CheckArtifact(avSDKBin, schemaPath, filePath, declassifyReason string) (*Verdict, error) {
	if rawClaim, readErr := os.ReadFile(filePath); readErr == nil {
		var meta struct {
			Transmission string `json:"transmission"`
		}
		if json.Unmarshal(rawClaim, &meta) == nil {
			if err := TransmissionAuthorized(meta.Transmission, declassifyReason); err != nil {
				return nil, err
			}
		}
	}
	schema, err := LoadVerdictSchema(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("TOOL_ERROR: %w", err)
	}
	cmd := exec.Command(avSDKBin, "check", "--file", filePath, "--json")
	out, err := cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, fmt.Errorf("TOOL_ERROR: %w", err)
		}
	}
	if exitCode == 2 {
		return nil, fmt.Errorf("TOOL_ERROR: av-sdk exited 2: %s", strings.TrimSpace(string(out)))
	}
	if exitCode != 0 && exitCode != 1 {
		return nil, fmt.Errorf("TOOL_ERROR: unexpected exit code %d", exitCode)
	}
	var v Verdict
	if jsonErr := json.Unmarshal(out, &v); jsonErr != nil {
		return nil, fmt.Errorf("CLI_OUTPUT_NOT_JSON: %w", jsonErr)
	}
	if schemaErr := ValidateVerdict(&v, schema); schemaErr != nil {
		return nil, schemaErr
	}
	return &v, nil
}
