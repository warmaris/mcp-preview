package server

import (
	"context"
	"fmt"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/warmaris/mcppreview/internal/app/core"
)

type OrderService interface {
	ListOrdersForCustomer(ctx context.Context, customerID uint64) ([]core.Order, error)
	GetQRCodeForPickUp(ctx context.Context, customerID, orderID uint64) (string, error)
}

type Server struct {
	mcp *mcpserver.MCPServer

	orderService OrderService
}

func NewServer(mcp *mcpserver.MCPServer, orderService OrderService) *Server {
	srv := &Server{
		mcp:          mcp,
		orderService: orderService,
	}

	srv.setupHandlers()

	return srv
}

func (s *Server) setupHandlers() {
	s.mcp.AddTool(mcp.NewTool(
		"list_orders",
		mcp.WithDescription("Shows a list of orders for the customer"),
	), s.ListOrders)

	s.mcp.AddTool(mcp.NewTool(
		"get_qr_code",
		mcp.WithDescription("Shows a QR code for picking up the order. User should show it to a delivery employee to receive the order."),
		mcp.WithNumber("order_id", mcp.Description("The order ID")),
	), s.GetCodeForPickUp)
}

func (s *Server) Run(streamPort int) error {
	return mcpserver.NewStreamableHTTPServer(s.mcp,
		mcpserver.WithEndpointPath("/mcp"),
		mcpserver.WithHTTPContextFunc(AuthMiddlewareContext),
	).Start(fmt.Sprintf(":%d", streamPort))
}
