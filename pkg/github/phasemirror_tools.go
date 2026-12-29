package github

import (
	"context"

	"github.com/github/github-mcp-server/v2/pkg/inventory"
	"github.com/github/github-mcp-server/v2/pkg/phasemirror"
	"github.com/github/github-mcp-server/v2/pkg/scopes"
	"github.com/github/github-mcp-server/v2/pkg/translations"
	"github.com/github/github-mcp-server/v2/pkg/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type PhaseMirrorListToolsInput struct {
	Binary string `json:"binary,omitempty"`
}

type PhaseMirrorCallInput struct {
	Binary    string         `json:"binary,omitempty"`
	Tool      string         `json:"tool"`
	Arguments map[string]any `json:"arguments,omitempty"`
}

// PhaseMirrorListTools lists tools exposed by the phase-mirror-mcp server.
func PhaseMirrorListTools(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[PhaseMirrorListToolsInput, phasemirror.Response](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "phase_mirror_list_tools",
			Description: t("TOOL_PHASE_MIRROR_LIST_TOOLS_DESCRIPTION", "List tools exposed by the phase-mirror-mcp stdio server."),
			InputSchema: contextToolInputSchema[PhaseMirrorListToolsInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_PHASE_MIRROR_LIST_TOOLS_TITLE", "Phase Mirror list tools"),
				ReadOnlyHint: true,
			},
		},
		scopes.NoScopes(),
		func(ctx context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input PhaseMirrorListToolsInput) (*mcp.CallToolResult, phasemirror.Response, error) {
			res, err := phasemirror.NewClient(input.Binary).ListTools(ctx)
			if err != nil {
				return utils.NewToolResultErrorFromErr("phase_mirror_list_tools failed", err), phasemirror.Response{}, nil
			}
			return marshalToolResultText("phase_mirror_list_tools", res), *res, nil
		},
	)
}

// PhaseMirrorCall invokes a tool on the phase-mirror-mcp server (e.g. verify_ledger, evaluate_esi_risk).
func PhaseMirrorCall(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[PhaseMirrorCallInput, phasemirror.Response](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "phase_mirror_call",
			Description: t("TOOL_PHASE_MIRROR_CALL_DESCRIPTION", "Invoke a tool on the phase-mirror-mcp stdio server (e.g. verify_ledger, evaluate_esi_risk)."),
			InputSchema: contextToolInputSchema[PhaseMirrorCallInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_PHASE_MIRROR_CALL_TITLE", "Phase Mirror call"),
				ReadOnlyHint: false,
			},
		},
		scopes.NoScopes(),
		func(ctx context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input PhaseMirrorCallInput) (*mcp.CallToolResult, phasemirror.Response, error) {
			res, err := phasemirror.NewClient(input.Binary).CallTool(ctx, input.Tool, input.Arguments)
			if err != nil {
				return utils.NewToolResultErrorFromErr("phase_mirror_call failed", err), phasemirror.Response{}, nil
			}
			return marshalToolResultText("phase_mirror_call", res), *res, nil
		},
	)
}
