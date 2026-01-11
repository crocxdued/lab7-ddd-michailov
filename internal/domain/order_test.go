package domain

import "testing"

func TestOrder_CalculateTotal(t *testing.T) {
	order := Order{
		Items: []OrderItem{
			{ProductID: "p1", Price: 100, Quantity: 2},
			{ProductID: "p2", Price: 50, Quantity: 1},
		},
	}

	order.CalculateTotal()

	expected := 250.0
	if order.Total != expected {
		t.Errorf("expected total %.2f, got %.2f", expected, order.Total)
	}
}

func TestOrder_Validate(t *testing.T) {
	// Тест на пустой заказ
	order := Order{Items: []OrderItem{}}
	err := order.Validate()

	if err == nil {
		t.Error("expected error for empty items, got nil")
	}
}
