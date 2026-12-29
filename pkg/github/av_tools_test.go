package github

import (
	"context"
	"testing"

	"github.com/github/github-mcp-server/v2/pkg/inventory"
	"github.com/github/github-mcp-server/v2/pkg/translations"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestAvReaRunPopulatesContentInBothEras(t *testing.T) {
	tool := AvReaRun(translations.NullTranslationHelper)
	inv, err := inventory.NewBuilder().SetTools([]inventory.ServerTool{tool}).Build()
	require.NoError(t, err)

	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0.0"}, nil)
	server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			return next(ContextWithDeps(ctx, &BaseDeps{}), method, req)
		}
	})
	inv.RegisterAll(context.Background(), server, nil)

	ct, st := mcp.NewInMemoryTransports()
	ss, err := server.Connect(context.Background(), st, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = ss.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(context.Background(), ct, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	// Legacy era (no _meta.protocolVersion)
	legacyRes, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "av_rea_run",
		Arguments: map[string]any{"command": "--version"},
	})
	require.NoError(t, err)
	require.Len(t, legacyRes.Content, 1)
	require.NotEmpty(t, legacyRes.Content[0].(*mcp.TextContent).Text)

	// Modern era (_meta.protocolVersion = 2025-06-18)
	modernRes, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "av_rea_run",
		Arguments: map[string]any{"command": "--version"},
		Meta:      mcp.Meta{mcp.MetaKeyProtocolVersion: "2025-06-18"},
	})
	require.NoError(t, err)
	require.Len(t, modernRes.Content, 1)
	require.NotEmpty(t, modernRes.Content[0].(*mcp.TextContent).Text)
}
