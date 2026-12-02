// Package service содержит бизнес-логику обработки заказов.
package service

import (
	"context"
	"database/sql"
	"erplite/internal/domain"
	"erplite/internal/logger"
	"errors"
	"fmt"
	"log/slog"
)

// GetNumOrders получает все номера заказов.
func (s *OrderService) GetNumOrders(ctx context.Context) ([]string, error) {
	numOrders, err := s.OrderRepo.GetNumOrders(ctx)
	if err != nil {
		return nil, fmt.Errorf("service.OrderService.GetNumOrders: %w", err)
	}

	return numOrders, nil
}

// CreateNextOrder генерирует следующий номер заказа и сохраняет его в БД.
func (s *OrderService) CreateNextOrder(ctx context.Context) (string, error) {
	logCtx := logger.FromContext(ctx)

	firstOrder := "N1"
	var newNum string

	lastNum, err := s.OrderRepo.GetLastNumber(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logCtx.Info("creating first order")
			newNum = firstOrder
		} else {
			return "", fmt.Errorf("service.OrderService.CreateNextOrder: getting last number error: %w", err)
		}
	}

	if newNum != firstOrder {
		newNum, err = s.generateNext(lastNum)
		if err != nil {
			return "", fmt.Errorf("service.OrderService.CreateNextOrder: generating number error: %w", err)
		}
	}

	numConf, err := s.OrderRepo.CreateOrder(ctx, newNum)
	if err != nil {
		return "", fmt.Errorf("service.OrderService.CreateNextOrder: %w", err)
	}

	return numConf, nil
}

// GetOrder предоставляет все поля заказа по его номеру.
func (s *OrderService) GetOrder(ctx context.Context, numOrder string) (order domain.Order, err error) {
	logCtx := logger.FromContext(ctx)

	order, err = s.OrderRepo.GetOrder(ctx, numOrder)
	if err != nil {
		return domain.Order{}, fmt.Errorf("service.OrderService.GetOrder: %w", err)
	}

	logCtx.Info("order request", slog.String("order", numOrder))

	return order, nil
}

// UpdateOrder обновляет данные заказа по его номеру.
func (s *OrderService) UpdateOrder(ctx context.Context, numOrder string, input domain.OrderUpdateInput) (domain.Order, error) {
	orderData, err := s.OrderRepo.UpdateOrder(ctx, numOrder, input)
	if err != nil {
		return domain.Order{}, fmt.Errorf("service.OrderService.UpdateOrder: %w", err)
	}

	return orderData, nil
}

// DeleteOrder удаляет заказ по его номеру.
func (s *OrderService) DeleteOrder(ctx context.Context, numOrder string) error {
	err := s.OrderRepo.DeleteOrder(ctx, numOrder)
	if err != nil {
		return fmt.Errorf("service.OrderService.DeleteOrder: %w", err)
	}

	return nil
}
