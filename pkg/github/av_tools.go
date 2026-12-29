package github

import (
	"context"
	"encoding/json"

	"github.com/github/github-mcp-server/v2/pkg/av"
	"github.com/github/github-mcp-server/v2/pkg/inventory"
	"github.com/github/github-mcp-server/v2/pkg/scopes"
	"github.com/github/github-mcp-server/v2/pkg/translations"
	"github.com/github/github-mcp-server/v2/pkg/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type AvCheckArtifactInput struct {
	AvBinary         string `json:"av_binary"`
	ClaimPath        string `json:"claim_path"`
	SchemaPath       string `json:"schema_path"`
	DeclassifyReason string `json:"declassify_reason,omitempty"`
}

type AvDirInput struct {
	AvDir string `json:"av_dir"`
}

type AvExecuteChannelInput struct {
	AvDir            string `json:"av_dir"`
	Component        string `json:"component"`
	TargetRelPath    string `json:"target_rel_path"`
	DeclassifyReason string `json:"declassify_reason,omitempty"`
}

type AvReaRunInput struct {
	ReaBinary string   `json:"rea_binary,omitempty"`
	Command   string   `json:"command"`
	Args      []string `json:"args,omitempty"`
}

// AvCheckArtifact creates a tool to verify an AV claim artifact against the verdict schema.
func AvCheckArtifact(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[AvCheckArtifactInput, av.Verdict](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "av_check_artifact",
			Description: t("TOOL_AV_CHECK_ARTIFACT_DESCRIPTION", "Run av-sdk check on a claim file and validate the resulting verdict against verdict.av."),
			InputSchema: contextToolInputSchema[AvCheckArtifactInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_AV_CHECK_ARTIFACT_TITLE", "Check AV artifact"),
				ReadOnlyHint: true,
			},
		},
		scopes.NoScopes(),
		func(_ context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input AvCheckArtifactInput) (*mcp.CallToolResult, av.Verdict, error) {
			res, err := av.CheckArtifact(input.AvBinary, input.ClaimPath, input.SchemaPath, input.DeclassifyReason)
			if err != nil {
				return utils.NewToolResultErrorFromErr("av_check_artifact failed", err), av.Verdict{}, nil
			}
			return marshalToolResultText("av_check_artifact", res), *res, nil
		},
	)
}

// AvListLibrary creates a tool to list declared components in library/manifest.json.
func AvListLibrary(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[AvDirInput, av.LibraryManifest](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "av_list_library",
			Description: t("TOOL_AV_LIST_LIBRARY_DESCRIPTION", "List declared components in library/manifest.json under an .av directory."),
			InputSchema: contextToolInputSchema[AvDirInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_AV_LIST_LIBRARY_TITLE", "List AV library"),
				ReadOnlyHint: true,
			},
		},
		scopes.NoScopes(),
		func(_ context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input AvDirInput) (*mcp.CallToolResult, av.LibraryManifest, error) {
			res, err := av.ListLibrary(input.AvDir)
			if err != nil {
				return utils.NewToolResultErrorFromErr("av_list_library failed", err), av.LibraryManifest{}, nil
			}
			return marshalToolResultText("av_list_library", res), *res, nil
		},
	)
}

// AvRunAudit creates a tool to run scripts/audit.sh under an .av directory.
func AvRunAudit(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[AvDirInput, av.AuditResult](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "av_run_audit",
			Description: t("TOOL_AV_RUN_AUDIT_DESCRIPTION", "Run scripts/audit.sh under an .av directory and return the audit result."),
			InputSchema: contextToolInputSchema[AvDirInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_AV_RUN_AUDIT_TITLE", "Run AV audit"),
				ReadOnlyHint: true,
			},
		},
		scopes.NoScopes(),
		func(_ context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input AvDirInput) (*mcp.CallToolResult, av.AuditResult, error) {
			res, err := av.RunAudit(input.AvDir)
			if err != nil {
				return utils.NewToolResultErrorFromErr("av_run_audit failed", err), av.AuditResult{}, nil
			}
			return marshalToolResultText("av_run_audit", res), *res, nil
		},
	)
}

// AvExecuteChannel creates a tool to validate an AV component adapter and path boundary.
// AvAudit is an alias for AvRunAudit — the ADR-0003 contract names the
// tool "av_audit"; both names map to the same audit implementation.
func AvAudit(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[AvDirInput, av.AuditResult](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "av_audit",
			Description: t("TOOL_AV_AUDIT_DESCRIPTION", "Run scripts/audit.sh under an .av directory and return the audit result (alias of av_run_audit)."),
			InputSchema: contextToolInputSchema[AvDirInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_AV_AUDIT_TITLE", "Run AV audit (alias)"),
				ReadOnlyHint: true,
			},
		},
		scopes.NoScopes(),
		func(_ context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input AvDirInput) (*mcp.CallToolResult, av.AuditResult, error) {
			res, err := av.RunAudit(input.AvDir)
			if err != nil {
				return utils.NewToolResultErrorFromErr("av_audit failed", err), av.AuditResult{}, nil
			}
			return marshalToolResultText("av_audit", res), *res, nil
		},
	)
}

func AvExecuteChannel(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[AvExecuteChannelInput, av.ChannelExecResult](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "av_execute_channel",
			Description: t("TOOL_AV_EXECUTE_CHANNEL_DESCRIPTION", "Validate an AV component adapter declaration and path boundary."),
			InputSchema: contextToolInputSchema[AvExecuteChannelInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_AV_EXECUTE_CHANNEL_TITLE", "Execute AV channel"),
				ReadOnlyHint: true,
			},
		},
		scopes.NoScopes(),
		func(_ context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input AvExecuteChannelInput) (*mcp.CallToolResult, av.ChannelExecResult, error) {
			res, err := av.ExecuteChannel(input.AvDir, input.Component, input.TargetRelPath, input.DeclassifyReason)
			if err != nil {
				return utils.NewToolResultErrorFromErr("av_execute_channel failed", err), av.ChannelExecResult{}, nil
			}
			return marshalToolResultText("av_execute_channel", res), *res, nil
		},
	)
}

// AvReaRun creates a tool to run a rea CLI subcommand and return its output.
func AvReaRun(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[AvReaRunInput, av.ReaResult](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "av_rea_run",
			Description: t("TOOL_AV_REA_RUN_DESCRIPTION", "Run a rea CLI subcommand (reverse-engineer anything) with optional arguments."),
			InputSchema: contextToolInputSchema[AvReaRunInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_AV_REA_RUN_TITLE", "Run REA CLI"),
				ReadOnlyHint: true,
			},
		},
		scopes.NoScopes(),
		func(_ context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input AvReaRunInput) (*mcp.CallToolResult, av.ReaResult, error) {
			res, err := av.ReaRun(input.ReaBinary, input.Command, input.Args)
			if err != nil {
				return utils.NewToolResultErrorFromErr("av_rea_run failed", err), av.ReaResult{}, nil
			}
			return marshalToolResultText("av_rea_run", res), *res, nil
		},
	)
}

func marshalToolResultText(toolName string, v any) *mcp.CallToolResult {
	encoded, err := json.Marshal(v)
	if err != nil {
		return utils.NewToolResultErrorFromErr(toolName+" marshal failed", err)
	}
	return utils.NewToolResultText(string(encoded))
}
