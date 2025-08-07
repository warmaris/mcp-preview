package orders

import (
	"encoding/binary"
	"time"
)

type OrderPickUpClaim struct {
	ID         uint64
	CustomerID uint64
	UntilTime  time.Time
}

func (o *OrderPickUpClaim) MarshalBinary() ([]byte, error) {
	idBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(idBytes, o.ID)

	untilTimeBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(untilTimeBytes, uint64(o.UntilTime.Unix()))

	customerIDBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(customerIDBytes, o.CustomerID)

	data := append(idBytes, untilTimeBytes...)
	data = append(data, customerIDBytes...)

	return data, nil
}

func (o *OrderPickUpClaim) UnmarshalBinary(data []byte) error {
	idBytes := data[:8]
	untilTimeBytes := data[8:16]
	customerIDBytes := data[16:]

	o.ID = binary.BigEndian.Uint64(idBytes)
	o.CustomerID = binary.BigEndian.Uint64(customerIDBytes)
	o.UntilTime = time.Unix(int64(binary.BigEndian.Uint64(untilTimeBytes)), 0)

	return nil
}
