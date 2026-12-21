// Package domain определяет основные бизнес-сущности и интерфейсы слоёв приложения.
package domain

import (
	"context"
	"errors"
)

var ErrOrderNotFound = errors.New("order not found")
var ErrNoFieldsToUpdate = errors.New("no fields provided for update")
var ErrOrderNoRows = errors.New("no orders")
var ErrOrderAlreadyExists = errors.New("order already exists")

// Order представляет заказ в системе.
type Order struct {
	Num        string
	Name       string
	Phone      string
	DelivAdrs  *string // при null самовывоз
	PayType    string
	TotalPrice int64
	Prepay     *int64 // при null предоплата не требуется
	Status     string
}

// OrderUpdateInput представляет входящие данные для обновления в базе.
type OrderUpdateInput struct {
	Name       *string
	Phone      *string
	DelivAdrs  *string
	PayType    *string
	TotalPrice *int64
	Prepay     *int64
	Status     *string
}

// OrderService определяет контракт взаимодействия с сервисом заказов.
type OrderService interface {
	CreateNextOrder(ctx context.Context) (string, error)
	GetNumOrders(ctx context.Context) ([]string, error)
	GetOrder(ctx context.Context, numOrder string) (Order, error)
	DeleteOrder(ctx context.Context, numOrder string) error
	UpdateOrder(ctx context.Context, numOrder string, order OrderUpdateInput) (Order, error)
}

// OrderRepository определяет контракт взаимодействия с хранилищем заказов.
type OrderRepository interface {
	GetLastNumber(ctx context.Context) (string, error)
	CreateOrder(ctx context.Context, num string) (string, error)
	UpdateOrder(ctx context.Context, numOrder string, order OrderUpdateInput) (Order, error)
	DeleteOrder(ctx context.Context, order string) error
	GetNumOrders(ctx context.Context) ([]string, error)
	GetOrder(ctx context.Context, numOrder string) (Order, error)
}
