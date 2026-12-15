package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/VictoriaMetrics-Community/mcp-victoriatraces/cmd/mcp-victoriatraces/config"
)

const toolNameTracesSummary = "traces_summary"

var (
	toolTracesSummary = mcp.NewTool(toolNameTracesSummary, append([]mcp.ToolOption{
		mcp.WithDescription("Query traces and return only their summaries (trace ID, root service and operation, start time, duration, span count, services and error count) without spans. " +
			"Use it instead of the `traces` tool to find traces (e.g. the slowest or failed ones), and then get the spans of the interesting traces with the `trace` tool. " +
			"Start time and duration are in microseconds. This tool uses `/select/jaeger/api/traces` endpoint of VictoriaTraces API."),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:           "Query trace summaries",
			ReadOnlyHint:    new(true),
			DestructiveHint: new(false),
			OpenWorldHint:   new(true),
		}),
	}, tracesQueryOptions...)...)
)

// jaegerTracesResponse is the part of the `/select/jaeger/api/traces` response needed for trace summaries.
type jaegerTracesResponse struct {
	Data []jaegerTrace `json:"data"`
}

type jaegerTrace struct {
	TraceID   string                   `json:"traceID"`
	Spans     []jaegerSpan             `json:"spans"`
	Processes map[string]jaegerProcess `json:"processes"`
}

type jaegerSpan struct {
	SpanID        string            `json:"spanID"`
	OperationName string            `json:"operationName"`
	References    []jaegerReference `json:"references"`
	StartTime     int64             `json:"startTime"`
	Duration      int64             `json:"duration"`
	Tags          []jaegerTag       `json:"tags"`
	ProcessID     string            `json:"processID"`
}

type jaegerReference struct {
	RefType string `json:"refType"`
	SpanID  string `json:"spanID"`
}

type jaegerTag struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type jaegerProcess struct {
	ServiceName string `json:"serviceName"`
}

type traceSummary struct {
	TraceID           string   `json:"traceID"`
	RootServiceName   string   `json:"rootServiceName"`
	RootOperationName string   `json:"rootOperationName"`
	StartTime         int64    `json:"startTime"`
	Duration          int64    `json:"duration"`
	SpanCount         int      `json:"spanCount"`
	ErrorCount        int      `json:"errorCount"`
	Services          []string `json:"services"`
}

type tracesSummaryResponse struct {
	Traces []traceSummary `json:"traces"`
	Total  int            `json:"total"`
}

func toolTracesSummaryHandler(ctx context.Context, cfg *config.Config, tcr mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	req, err := newTracesRequest(ctx, cfg, tcr)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	result := GetTextBodyForRequest(req, cfg)
	if result.IsError {
		return result, nil
	}
	body, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		return mcp.NewToolResultError("unexpected response content type"), nil
	}

	var resp jaegerTracesResponse
	if err := json.Unmarshal([]byte(body.Text), &resp); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to parse response: %v", err)), nil
	}

	summaries := tracesSummaryResponse{
		Traces: make([]traceSummary, 0, len(resp.Data)),
		Total:  len(resp.Data),
	}
	for _, t := range resp.Data {
		summaries.Traces = append(summaries.Traces, summarizeTrace(t))
	}

	data, err := json.Marshal(summaries)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal trace summaries: %v", err)), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}

// summarizeTrace returns the summary of the trace t.
// The root span is the earliest span without a parent span within the trace.
func summarizeTrace(t jaegerTrace) traceSummary {
	s := traceSummary{
		TraceID:   t.TraceID,
		SpanCount: len(t.Spans),
		Services:  []string{},
	}
	if len(t.Spans) == 0 {
		return s
	}

	spanIDs := make(map[string]struct{}, len(t.Spans))
	for _, span := range t.Spans {
		spanIDs[span.SpanID] = struct{}{}
	}

	var root *jaegerSpan
	var end int64
	s.StartTime = t.Spans[0].StartTime
	for i := range t.Spans {
		span := &t.Spans[i]
		s.StartTime = min(s.StartTime, span.StartTime)
		end = max(end, span.StartTime+span.Duration)
		if isErrorSpan(span) {
			s.ErrorCount++
		}
		if serviceName := t.Processes[span.ProcessID].ServiceName; serviceName != "" && !slices.Contains(s.Services, serviceName) {
			s.Services = append(s.Services, serviceName)
		}
		if hasParentSpan(span, spanIDs) {
			continue
		}
		if root == nil || span.StartTime < root.StartTime {
			root = span
		}
	}
	slices.Sort(s.Services)
	s.Duration = end - s.StartTime

	if root == nil {
		// Every span has a parent within the trace (e.g. a reference cycle), so fall back to the earliest span.
		root = &t.Spans[0]
		for i := range t.Spans {
			if t.Spans[i].StartTime < root.StartTime {
				root = &t.Spans[i]
			}
		}
	}
	s.RootServiceName = t.Processes[root.ProcessID].ServiceName
	s.RootOperationName = root.OperationName

	return s
}

func hasParentSpan(span *jaegerSpan, spanIDs map[string]struct{}) bool {
	for _, ref := range span.References {
		if ref.RefType != "CHILD_OF" {
			continue
		}
		if _, ok := spanIDs[ref.SpanID]; ok {
			return true
		}
	}
	return false
}

// isErrorSpan returns true if the span is marked as failed with `error=true` or `otel.status_code=ERROR` tags.
func isErrorSpan(span *jaegerSpan) bool {
	for _, tag := range span.Tags {
		switch tag.Key {
		case "error":
			if v, ok := tag.Value.(bool); ok && v {
				return true
			}
			if v, ok := tag.Value.(string); ok && strings.EqualFold(v, "true") {
				return true
			}
		case "otel.status_code":
			if v, ok := tag.Value.(string); ok && v == "ERROR" {
				return true
			}
		}
	}
	return false
}

func RegisterToolTracesSummary(s *server.MCPServer, c *config.Config) {
	if c.IsToolDisabled(toolNameTracesSummary) {
		return
	}
	s.AddTool(withCloudParams(c, toolTracesSummary), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return toolTracesSummaryHandler(ctx, c, request)
	})
}
