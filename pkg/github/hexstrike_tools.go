package github

import (
	"context"

	"github.com/github/github-mcp-server/v2/pkg/hexstrike"
	"github.com/github/github-mcp-server/v2/pkg/inventory"
	"github.com/github/github-mcp-server/v2/pkg/scopes"
	"github.com/github/github-mcp-server/v2/pkg/translations"
	"github.com/github/github-mcp-server/v2/pkg/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type HexstrikeHealthInput struct {
	ServerURL string `json:"server_url,omitempty"`
}

type HexstrikeCommandInput struct {
	ServerURL string `json:"server_url,omitempty"`
	Command   string `json:"command"`
	UseCache  bool   `json:"use_cache,omitempty"`
}

type HexstrikeRunToolInput struct {
	ServerURL string         `json:"server_url,omitempty"`
	Tool      string         `json:"tool"`
	Params    map[string]any `json:"params,omitempty"`
}

// HexstrikeHealth checks the health of the HexStrike AI server.
func HexstrikeHealth(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[HexstrikeHealthInput, hexstrike.Response](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "hexstrike_health",
			Description: t("TOOL_HEXSTRIKE_HEALTH_DESCRIPTION", "Check the health status of the HexStrike AI server."),
			InputSchema: contextToolInputSchema[HexstrikeHealthInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_HEXSTRIKE_HEALTH_TITLE", "HexStrike health"),
				ReadOnlyHint: true,
			},
		},
		scopes.NoScopes(),
		func(ctx context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input HexstrikeHealthInput) (*mcp.CallToolResult, hexstrike.Response, error) {
			res, err := hexstrike.NewClient(input.ServerURL).Health(ctx)
			if err != nil {
				return utils.NewToolResultErrorFromErr("hexstrike_health failed", err), hexstrike.Response{}, nil
			}
			return marshalToolResultText("hexstrike_health", res), *res, nil
		},
	)
}

// HexstrikeCommand executes a shell command through the HexStrike AI server.
func HexstrikeCommand(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[HexstrikeCommandInput, hexstrike.Response](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "hexstrike_command",
			Description: t("TOOL_HEXSTRIKE_COMMAND_DESCRIPTION", "Execute a command via the HexStrike AI server (/api/command)."),
			InputSchema: contextToolInputSchema[HexstrikeCommandInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_HEXSTRIKE_COMMAND_TITLE", "HexStrike command"),
				ReadOnlyHint: false,
			},
		},
		scopes.NoScopes(),
		func(ctx context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input HexstrikeCommandInput) (*mcp.CallToolResult, hexstrike.Response, error) {
			res, err := hexstrike.NewClient(input.ServerURL).ExecuteCommand(ctx, input.Command, input.UseCache)
			if err != nil {
				return utils.NewToolResultErrorFromErr("hexstrike_command failed", err), hexstrike.Response{}, nil
			}
			return marshalToolResultText("hexstrike_command", res), *res, nil
		},
	)
}

// HexstrikeRunTool invokes a named HexStrike AI tool endpoint (/api/tools/<tool>).
func HexstrikeRunTool(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[HexstrikeRunToolInput, hexstrike.Response](
		ToolsetMetadataContext,
		mcp.Tool{
			Name:        "hexstrike_run_tool",
			Description: t("TOOL_HEXSTRIKE_RUN_TOOL_DESCRIPTION", "Invoke a HexStrike AI tool endpoint (/api/tools/<tool>) with JSON parameters."),
			InputSchema: contextToolInputSchema[HexstrikeRunToolInput](nil),
			Annotations: &mcp.ToolAnnotations{
				Title:        t("TOOL_HEXSTRIKE_RUN_TOOL_TITLE", "HexStrike run tool"),
				ReadOnlyHint: false,
			},
		},
		scopes.NoScopes(),
		func(ctx context.Context, _ ToolDependencies, _ *mcp.CallToolRequest, input HexstrikeRunToolInput) (*mcp.CallToolResult, hexstrike.Response, error) {
			res, err := hexstrike.NewClient(input.ServerURL).RunTool(ctx, input.Tool, input.Params)
			if err != nil {
				return utils.NewToolResultErrorFromErr("hexstrike_run_tool failed", err), hexstrike.Response{}, nil
			}
			return marshalToolResultText("hexstrike_run_tool", res), *res, nil
		},
	)
}
