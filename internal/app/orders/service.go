package orders

import (
	"context"
	"encoding/base64"
	"fmt"
	"github.com/skip2/go-qrcode"
	"github.com/warmaris/mcppreview/internal/app/core"
	"strings"
	"time"
)

type Storage interface {
	ListOrdersForCustomer(ctx context.Context, customerID uint64) ([]core.Order, error)
	GetOrder(ctx context.Context, customerID, orderID uint64) (core.Order, error)
}

type Service struct {
	storage Storage
}

func NewService(storage Storage) *Service {
	return &Service{storage: storage}
}

func (s *Service) ListOrdersForCustomer(ctx context.Context, customerID uint64) ([]core.Order, error) {
	res, err := s.storage.ListOrdersForCustomer(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("listing orders for customer %d: %w", customerID, err)
	}

	return res, nil
}

func (s *Service) GetQRCodeForPickUp(ctx context.Context, customerID, orderID uint64) (string, error) {
	order, err := s.storage.GetOrder(ctx, customerID, orderID)
	if err != nil {
		return "", fmt.Errorf("getting order for customer %d: %w", customerID, err)
	}
	if order.Status == core.OrderStatusDelivered {
		return "", OrderError{Msg: "order already delivered"}
	}
	if order.Status != core.OrderStatusAwaitingPickUp {
		return "", OrderError{Msg: fmt.Sprintf("picking up is not awailable, order is %s", strings.ToLower(string(order.Status)))}
	}

	claim := OrderPickUpClaim{
		ID:         order.ID,
		CustomerID: customerID,
		UntilTime:  today(),
	}
	data, _ := claim.MarshalBinary()

	var png []byte
	png, err = qrcode.Encode(string(data), qrcode.Medium, 256)
	if err != nil {
		return "", fmt.Errorf("creating qr code: %w", err)
	}

	return base64.StdEncoding.EncodeToString(png), nil
}

func today() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 22, 0, 0, 0, now.Location())
}
