package application

import (
	"lab7-ddd-michailov/internal/domain"
	"lab7-ddd-michailov/internal/infrastructure"
	"testing"
)

func TestOrderService_PlaceOrder(t *testing.T) {
	repo := infrastructure.NewMemoryRepo()
	service := NewOrderService(repo)

	items := []domain.OrderItem{
		{ProductID: "apple", Price: 10, Quantity: 5},
	}

	err := service.PlaceOrder("order-101", "user-1", items)

	if err != nil {
		t.Errorf("failed to place order: %v", err)
	}
}
