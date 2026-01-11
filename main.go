package main

import (
	"fmt"
	"lab7-ddd-michailov/internal/application"
	"lab7-ddd-michailov/internal/domain"
	"lab7-ddd-michailov/internal/infrastructure"
)

func main() {
	repo := infrastructure.NewMemoryRepo()
	service := application.NewOrderService(repo)

	items := []domain.OrderItem{
		{ProductID: "laptop", Price: 1500, Quantity: 1},
	}

	err := service.PlaceOrder("order-1", "user-42", items)
	if err == nil {
		fmt.Println("Success: Order placed following DDD principles!")
	}
}
