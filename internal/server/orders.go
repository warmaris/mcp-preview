package server

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/warmaris/mcppreview/internal/app/core"
	"github.com/warmaris/mcppreview/internal/app/orders"
	"log/slog"
)

func (s *Server) ListOrders(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	token := getTokenFromContext(ctx)
	if token.ID == 0 {
		return mcp.NewToolResultError("unauthorized"), nil
	}

	res, err := s.orderService.ListOrdersForCustomer(ctx, token.ID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get customer's orders", "err", err, "customer_id", token.ID)

		return mcp.NewToolResultError("internal error"), nil
	}

	return &mcp.CallToolResult{
		Content: mapOrdersToContent(res),
	}, nil
}

func (s *Server) GetCodeForPickUp(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	token := getTokenFromContext(ctx)
	if token.ID == 0 {
		return mcp.NewToolResultError("unauthorized"), nil
	}

	orderID, err := req.RequireFloat("order_id")
	if err != nil {
		return mcp.NewToolResultError("invalid order id"), nil
	}

	res, err := s.orderService.GetQRCodeForPickUp(ctx, token.ID, uint64(orderID))

	var orderErr orders.OrderError
	if errors.As(err, &orderErr) {
		return mcp.NewToolResultError(orderErr.Msg), nil
	}

	if err != nil {
		slog.ErrorContext(ctx, "failed to get customer's order", "err", err, "customer_id", token.ID)

		return mcp.NewToolResultError("internal error"), nil
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.ImageContent{
				Type:     "image",
				Data:     res,
				MIMEType: "image/png",
			},
		},
	}, nil
}

func mapOrderToContent(order core.Order) mcp.Content {
	data, _ := json.Marshal(order)
	return mcp.TextContent{
		Type: "text",
		Text: string(data),
	}
}

func mapOrdersToContent(orders []core.Order) []mcp.Content {
	res := make([]mcp.Content, 0, len(orders))
	for _, order := range orders {
		res = append(res, mapOrderToContent(order))
	}

	return res
}
