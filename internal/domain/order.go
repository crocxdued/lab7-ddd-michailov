package domain

import "errors"

type Order struct {
	ID         string
	CustomerID string
	Items      []OrderItem
	Total      float64
}

type OrderItem struct {
	ProductID string
	Price     float64
	Quantity  int
}

// Бизнес-логика: расчет суммы заказа
func (o *Order) CalculateTotal() {
	var total float64
	for _, item := range o.Items {
		total += item.Price * float64(item.Quantity)
	}
	o.Total = total
}

// Валидация заказа
func (o *Order) Validate() error {
	if len(o.Items) == 0 {
		return errors.New("order must have items")
	}
	return nil
}
