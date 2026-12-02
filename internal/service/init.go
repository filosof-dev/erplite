package service

import (
	"erplite/internal/domain"
)

// OrderService представляет сервис заказов.
type OrderService struct {
	OrderRepo domain.OrderRepository
}

// NewOrderService создает сервис заказов.
func NewOrderService(orderRepo domain.OrderRepository) *OrderService {
	return &OrderService{OrderRepo: orderRepo}
}
