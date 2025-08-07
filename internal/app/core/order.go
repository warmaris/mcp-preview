package core

import "time"

type OrderStatus string

const (
	OrderStatusPacking        OrderStatus = "PACKING"
	OrderStatusDelivering     OrderStatus = "DELIVERING"
	OrderStatusAwaitingPickUp OrderStatus = "AWAITING_PICK_UP"
	OrderStatusDelivered      OrderStatus = "DELIVERED"
)

type Order struct {
	ID           uint64      `json:"id"`
	CustomerID   uint64      `json:"customer_id"`
	Status       OrderStatus `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
	DeliveryDate time.Time   `json:"expected_delivery_date"`
	DeliveredAt  *time.Time  `json:"delivered_at"`
}
