package tools

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/VictoriaMetrics-Community/mcp-victoriatraces/cmd/mcp-victoriatraces/config"
)

const toolNameTraces = "traces"

var (
	toolTraces = mcp.NewTool(toolNameTraces, append([]mcp.ToolOption{
		mcp.WithDescription("Query traces. This tool uses `/select/jaeger/api/traces` endpoint of VictoriaTraces API."),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:           "Query traces",
			ReadOnlyHint:    new(true),
			DestructiveHint: new(false),
			OpenWorldHint:   new(true),
		}),
	}, tracesQueryOptions...)...)

	// tracesQueryOptions are the arguments of the traces search, shared by the traces and traces_summary tools.
	tracesQueryOptions = []mcp.ToolOption{
		mcp.WithString("tenant",
			mcp.Title("Tenant name (Account ID and Project ID)"),
			mcp.Description("Name of the tenant for which the data will be displayed (format AccountID:ProjectID)"),
			mcp.DefaultString("0:0"),
			mcp.Pattern(`^([0-9]+)(:[0-9]+)$`),
		),
		mcp.WithString("service",
			mcp.Required(),
			mcp.Title("Service name"),
			mcp.Description("Service name"),
		),
		mcp.WithString("operation",
			mcp.Title("Span name (operation)"),
			mcp.Description("The span name (also known as the operation name in Jaeger)"),
			mcp.DefaultString(""),
		),
		mcp.WithNumber("start",
			mcp.Title("Start timestamp"),
			mcp.Description("Start timestamp in unix milliseconds."),
		),
		mcp.WithNumber("end",
			mcp.Title("End timestamp"),
			mcp.Description("End timestamp in unix milliseconds."),
		),
		mcp.WithString("minDuration",
			mcp.Title("Minimum duration"),
			mcp.Description("The minimum duration of the span, with units: ns, us, ms, s, m, or h."),
			mcp.Pattern(`^([0-9]+)(ns|us|ms|s|m|h)$`),
		),
		mcp.WithString("maxDuration",
			mcp.Title("Maximum duration"),
			mcp.Description("The maximum duration of the span, with units: ns, us, ms, s, m, or h."),
			mcp.Pattern(`^([0-9]+)(ns|us|ms|s|m|h)$`),
		),
		mcp.WithNumber("limit",
			mcp.Required(),
			mcp.Title("Trace limit"),
			mcp.Description("The maximum number of traces in query results, default 20."),
			mcp.DefaultNumber(20),
		),
	}
)

func toolTracesHandler(ctx context.Context, cfg *config.Config, tcr mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	req, err := newTracesRequest(ctx, cfg, tcr)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return GetTextBodyForRequest(req, cfg), nil
}

// newTracesRequest creates a request to the traces search endpoint from the tool arguments.
func newTracesRequest(ctx context.Context, cfg *config.Config, tcr mcp.CallToolRequest) (*http.Request, error) {
	service, err := GetToolReqParam[string](tcr, "service", true)
	if err != nil {
		return nil, err
	}

	operation, err := GetToolReqParam[string](tcr, "operation", false)
	if err != nil {
		return nil, err
	}

	start, err := GetToolReqParam[float64](tcr, "start", false)
	if err != nil {
		return nil, err
	}

	end, err := GetToolReqParam[float64](tcr, "end", false)
	if err != nil {
		return nil, err
	}

	minDuration, err := GetToolReqParam[string](tcr, "minDuration", false)
	if err != nil {
		return nil, err
	}

	maxDuration, err := GetToolReqParam[string](tcr, "maxDuration", false)
	if err != nil {
		return nil, err
	}

	limit, err := GetToolReqParam[float64](tcr, "limit", false)
	if err != nil {
		return nil, err
	}
	if limit == 0 {
		limit = 20
	}

	req, err := CreateSelectRequest(ctx, cfg, tcr, "traces")
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	q := req.URL.Query()
	q.Add("service", service)
	if operation != "" {
		q.Add("operation", operation)
	}
	if start > 0 {
		q.Add("start", fmt.Sprintf("%d", uint64(start*1000)))
	}
	if end > 0 {
		q.Add("end", fmt.Sprintf("%d", uint64(end*1000)))
	}
	if minDuration != "" {
		q.Add("minDuration", minDuration)
	}
	if maxDuration != "" {
		q.Add("maxDuration", maxDuration)
	}
	q.Add("limit", fmt.Sprintf("%d", uint64(limit)))
	req.URL.RawQuery = q.Encode()

	return req, nil
}

func RegisterToolTraces(s *server.MCPServer, c *config.Config) {
	if c.IsToolDisabled(toolNameTraces) {
		return
	}
	s.AddTool(withCloudParams(c, toolTraces), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return toolTracesHandler(ctx, c, request)
	})
}
