package application

import (
	"lab7-ddd-michailov/internal/domain"
	"lab7-ddd-michailov/internal/infrastructure"
)

type OrderService struct {
	repo *infrastructure.MemoryOrderRepository
}

func NewOrderService(repo *infrastructure.MemoryOrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) PlaceOrder(id, customerID string, items []domain.OrderItem) error {
	order := domain.Order{ID: id, CustomerID: customerID, Items: items}

	if err := order.Validate(); err != nil {
		return err
	}

	order.CalculateTotal()
	return s.repo.Save(order)
}
