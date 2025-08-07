package server

import (
	"context"
	"fmt"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/warmaris/mcppreview/internal/metrics"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"time"
)

func ObserveDurationMiddleware(next mcpserver.ToolHandlerFunc) mcpserver.ToolHandlerFunc {
	return func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		start := time.Now()
		res, err := next(ctx, r)
		duration := time.Since(start)
		toolName := r.Params.Name

		metrics.ObserveToolInvocationTime(toolName, duration.Seconds())
		if err != nil || res.IsError {
			metrics.IncToolInvocationFailure(toolName)
		} else {
			metrics.IncToolInvocationSuccess(toolName)
		}

		return res, err
	}
}

func CollectTraceMiddleware(next mcpserver.ToolHandlerFunc) mcpserver.ToolHandlerFunc {
	return func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		toolName := r.Params.Name
		tCtx, span := otel.Tracer("mcp_tools").Start(ctx, fmt.Sprintf("server.Tool/%s", toolName))
		defer span.End()

		res, err := next(tCtx, r)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}

		if res.IsError {
			rErr := getErrFromToolResponse(res)
			span.RecordError(rErr)
			span.SetStatus(codes.Error, rErr.Error())
		}

		return res, err
	}
}

func getErrFromToolResponse(r *mcp.CallToolResult) error {
	if !r.IsError {
		return nil
	}

	if len(r.Content) == 0 {
		return fmt.Errorf("tool returned error with empty content")
	}

	res := r.Content[0]
	if val, ok := res.(mcp.TextContent); ok {
		return fmt.Errorf("tool error: %s", val.Text)
	}

	return fmt.Errorf("tool returned error with non-text content")
}
