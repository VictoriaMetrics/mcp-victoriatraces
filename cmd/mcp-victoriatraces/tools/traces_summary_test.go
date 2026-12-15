package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/VictoriaMetrics-Community/mcp-victoriatraces/cmd/mcp-victoriatraces/config"
)

const testJaegerTracesResponse = `{
  "data": [
    {
      "traceID": "trace-1",
      "spans": [
        {
          "traceID": "trace-1", "spanID": "child-1", "operationName": "SELECT orders",
          "references": [{"refType": "CHILD_OF", "traceID": "trace-1", "spanID": "root-1"}],
          "startTime": 1000100, "duration": 500, "processID": "p2",
          "tags": [{"key": "otel.status_code", "type": "string", "value": "ERROR"}]
        },
        {
          "traceID": "trace-1", "spanID": "root-1", "operationName": "POST /api/v1/orders",
          "references": [{"refType": "CHILD_OF", "traceID": "trace-1", "spanID": "missing-parent"}],
          "startTime": 1000000, "duration": 1000, "processID": "p1",
          "tags": [{"key": "error", "type": "bool", "value": true}]
        },
        {
          "traceID": "trace-1", "spanID": "child-2", "operationName": "publish",
          "references": [{"refType": "FOLLOWS_FROM", "traceID": "trace-1", "spanID": "root-1"}],
          "startTime": 1000900, "duration": 300, "processID": "p1",
          "tags": [{"key": "error", "type": "bool", "value": false}]
        }
      ],
      "processes": {
        "p1": {"serviceName": "frontend", "tags": []},
        "p2": {"serviceName": "db", "tags": []}
      }
    },
    {
      "traceID": "trace-2",
      "spans": [],
      "processes": {}
    }
  ],
  "total": 2,
  "limit": 0,
  "offset": 0,
  "errors": null
}`

func TestSummarizeTraces(t *testing.T) {
	var resp jaegerTracesResponse
	if err := json.Unmarshal([]byte(testJaegerTracesResponse), &resp); err != nil {
		t.Fatalf("Failed to unmarshal test response: %v", err)
	}

	f := func(trace jaegerTrace, expected traceSummary) {
		t.Helper()
		if got := summarizeTrace(trace); !reflect.DeepEqual(got, expected) {
			t.Errorf("unexpected summary\ngot:  %+v\nwant: %+v", got, expected)
		}
	}

	// root span has a reference to the span missing in the trace; FOLLOWS_FROM is not treated as a parent
	f(resp.Data[0], traceSummary{
		TraceID:           "trace-1",
		RootServiceName:   "frontend",
		RootOperationName: "POST /api/v1/orders",
		StartTime:         1000000,
		Duration:          1200,
		SpanCount:         3,
		ErrorCount:        2,
		Services:          []string{"db", "frontend"},
	})

	// trace without spans
	f(resp.Data[1], traceSummary{
		TraceID:  "trace-2",
		Services: []string{},
	})
}

func TestToolTracesSummaryHandler(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/select/jaeger/api/traces" {
			http.NotFound(w, r)
			return
		}
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(testJaegerTracesResponse))
	}))
	defer srv.Close()

	t.Setenv("VT_INSTANCE_ENTRYPOINT", srv.URL)
	t.Setenv("VT_INSTANCE_CA_CERT", "")
	t.Setenv("VT_INSTANCE_CA_CERT_FILE", "")
	t.Setenv("VMC_API_KEY", "")
	cfg, err := config.InitConfig()
	if err != nil {
		t.Fatalf("Failed to init config: %v", err)
	}

	tcr := mcp.CallToolRequest{
		Header: http.Header{},
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"service":     "frontend",
			"minDuration": "500ms",
			"limit":       float64(5),
		}},
	}
	result, err := toolTracesSummaryHandler(context.Background(), cfg, tcr)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result.IsError {
		t.Fatalf("Expected no error result, got: %+v", result.Content)
	}
	if want := "limit=5&minDuration=500ms&service=frontend"; gotQuery != want {
		t.Errorf("Expected query %q, got %q", want, gotQuery)
	}

	text, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("Expected TextContent, got %T", result.Content[0])
	}
	var got tracesSummaryResponse
	if err := json.Unmarshal([]byte(text.Text), &got); err != nil {
		t.Fatalf("Failed to unmarshal tool result: %v", err)
	}
	if got.Total != 2 || len(got.Traces) != 2 {
		t.Fatalf("Expected 2 traces, got total=%d, traces=%d", got.Total, len(got.Traces))
	}
	if got.Traces[0].TraceID != "trace-1" || got.Traces[0].Duration != 1200 || got.Traces[0].RootOperationName != "POST /api/v1/orders" {
		t.Errorf("Unexpected first trace summary: %+v", got.Traces[0])
	}

	// missing required service argument
	tcr.Params.Arguments = map[string]any{"limit": float64(5)}
	result, err = toolTracesSummaryHandler(context.Background(), cfg, tcr)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if !result.IsError {
		t.Errorf("Expected error result for missing service")
	}
}
