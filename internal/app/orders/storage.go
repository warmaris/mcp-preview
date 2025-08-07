package orders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/warmaris/mcppreview/internal/app/core"
)

type sqlStorage struct {
	conn *sql.DB
}

func NewSqlStorage(conn *sql.DB) Storage {
	return &sqlStorage{conn: conn}
}

func (s *sqlStorage) ListOrdersForCustomer(ctx context.Context, customerID uint64) ([]core.Order, error) {
	q := `select id, status, created_at, estimated_delivery_date from orders where customer_id = ?`
	rows, err := s.conn.QueryContext(ctx, q, customerID)
	if err != nil {
		return nil, fmt.Errorf("selecting orders: %w", err)
	}
	defer rows.Close()

	res := make([]core.Order, 0)
	for rows.Next() {
		var o core.Order
		err = rows.Scan(&o.ID, &o.Status, &o.CreatedAt, &o.DeliveryDate)
		if err != nil {
			return nil, fmt.Errorf("scanning order: %w", err)
		}
		if o.Status == core.OrderStatusDelivered {
			o.DeliveredAt = &o.DeliveryDate
		}
		o.CustomerID = customerID
		res = append(res, o)
	}

	return res, nil
}

func (s *sqlStorage) GetOrder(ctx context.Context, customerID, orderID uint64) (core.Order, error) {
	q := `select id, status, created_at, estimated_delivery_date from orders where customer_id = ? and id = ?`

	row := s.conn.QueryRowContext(ctx, q, customerID, orderID)
	if row.Err() != nil {
		return core.Order{}, fmt.Errorf("selecting order: %w", row.Err())
	}

	var o core.Order
	err := row.Scan(&o.ID, &o.Status, &o.CreatedAt, &o.DeliveryDate)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Order{}, OrderError{Msg: "order not found"}
	}
	if err != nil {
		return core.Order{}, fmt.Errorf("scanning order: %w", err)
	}
	o.CustomerID = customerID
	return o, nil
}
