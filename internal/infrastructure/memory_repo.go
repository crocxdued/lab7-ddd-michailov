package infrastructure

import (
	"lab7-ddd-michailov/internal/domain"
)

type MemoryOrderRepository struct {
	orders map[string]domain.Order
}

func NewMemoryRepo() *MemoryOrderRepository {
	return &MemoryOrderRepository{orders: make(map[string]domain.Order)}
}

func (r *MemoryOrderRepository) Save(order domain.Order) error {
	r.orders[order.ID] = order
	return nil
}
