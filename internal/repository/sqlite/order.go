// Package sqlite реализует хранение заказов в базе данных SQLite.
package sqlite

import (
	"context"
	"database/sql"
	"erplite/internal/domain"
	"erplite/internal/logger"
	"errors"
	"fmt"
	"log/slog"

	sq "github.com/Masterminds/squirrel"
)

// Repo представляет объект репозитория.
type Repo struct {
	db *sql.DB
}

// NewRepoOrder создает объект репозитория.
func NewRepoOrder(db *sql.DB) *Repo {
	return &Repo{db: db}
}

// ExistsNumber проверяет существование номера заказа.
func (r *Repo) ExistsNumber(ctx context.Context, num string) (bool, error) {
	var exists bool

	err := r.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM orders WHERE num = ?)", num).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("sqlite.Repo.ExistsNumber: check order existence %s: %w", num, err)
	}

	return exists, nil
}

// GetLastNumber предоставляет номер последнего заказа для генерации нового заказа.
func (r *Repo) GetLastNumber(ctx context.Context) (string, error) {
	var lastNumOrder string

	err := r.db.QueryRowContext(ctx, "SELECT num FROM orders ORDER BY id DESC LIMIT 1").Scan(&lastNumOrder)
	if err != nil {
		return "", fmt.Errorf("sqlite.Repo.GetLastNumber: query last order number: %w", err)
	}

	return lastNumOrder, nil
}

// GetNumOrders предоставляет все номера заказов.
func (r *Repo) GetNumOrders(ctx context.Context) ([]string, error) {
	queryRows, err := r.db.QueryContext(ctx, "SELECT num FROM orders WHERE num != ?", "")
	if err != nil {
		return nil, fmt.Errorf("sqlite.Repo.GetOrders: query failed: %w", err)
	}
	defer queryRows.Close()

	var orders []string

	for queryRows.Next() {
		var orderNum string
		if err := queryRows.Scan(&orderNum); err != nil {
			return nil, fmt.Errorf("sqlite.Repo.GetOrders: row scan failed: %w", err)
		}
		orders = append(orders, orderNum)
	}

	if err := queryRows.Err(); err != nil {
		return nil, fmt.Errorf("sqlite.Repo.GetOrders: iteration error: %w", err)
	}

	return orders, nil
}

// GetOrder предоставляет данные заказа.
func (r *Repo) GetOrder(ctx context.Context, numOrder string) (domain.Order, error) {
	var order domain.Order

	err := r.db.QueryRowContext(ctx, `SELECT num,
								 name, 
								 phone, 
								 deliv_adrs, 
								 pay_type, 
								 total_price, 
								 prepay, 
								 status 
								 FROM orders WHERE num = ?`, numOrder).Scan(
		&order.Num, &order.Name, &order.Phone, &order.DelivAdrs, &order.PayType, &order.TotalPrice, &order.Prepay, &order.Status)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Order{}, fmt.Errorf("sqlite.Repo.GetOrder: order %s: %w", numOrder, domain.ErrOrderNotFound)
		}
		return domain.Order{}, fmt.Errorf("sqlite.Repo.GetOrder: query failed: %w", err)
	}

	return domain.Order{
		Num:        order.Num,
		Name:       order.Name,
		Phone:      order.Phone,
		DelivAdrs:  order.DelivAdrs,
		PayType:    order.PayType,
		TotalPrice: order.TotalPrice,
		Prepay:     order.Prepay,
		Status:     order.Status,
	}, nil
}

// CreateOrder создает заказ.
func (r *Repo) CreateOrder(ctx context.Context, num string) (string, error) {
	var numConf string // подтвержденный свободный номер заказа
	err := r.db.QueryRowContext(ctx, "INSERT INTO orders (num) VALUES (?) RETURNING num", num).Scan(&numConf)
	if err != nil {
		return "", fmt.Errorf("sqlite.Repo.CreateOrder: query failed: %w", err)
	}

	return numConf, nil
}

// UpdateOrder обновляет заказ.
func (r *Repo) UpdateOrder(ctx context.Context, numOrder string, input domain.OrderUpdateInput) (domain.Order, error) {
	orderUpMap := make(map[string]any, 8)

	// Сопоставление принятых данных от клиента.
	if input.Name != nil {
		orderUpMap["name"] = *input.Name
	}
	if input.Phone != nil {
		orderUpMap["phone"] = *input.Phone
	}
	if input.DelivAdrs != nil {
		orderUpMap["deliv_adrs"] = *input.DelivAdrs
	}
	if input.PayType != nil {
		orderUpMap["pay_type"] = *input.PayType
	}
	if input.TotalPrice != nil {
		orderUpMap["total_price"] = *input.TotalPrice
	}
	if input.Prepay != nil {
		orderUpMap["prepay"] = *input.Prepay
	}
	if input.Status != nil {
		orderUpMap["status"] = *input.Status
	}

	if len(orderUpMap) == 0 {
		return domain.Order{}, fmt.Errorf("sqlite.Repo.UpdateOrder: %w", domain.ErrNoFieldsToUpdate)
	}

	builder := sq.Update("orders").
		SetMap(orderUpMap).
		Where(sq.Eq{"num": numOrder}).
		Suffix("RETURNING num, name, phone, deliv_adrs, pay_type, total_price, prepay, status")

	query, args, err := builder.ToSql()
	if err != nil {
		return domain.Order{}, err
	}

	var updated domain.Order

	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&updated.Num,
		&updated.Name,
		&updated.Phone,
		&updated.DelivAdrs,
		&updated.PayType,
		&updated.TotalPrice,
		&updated.Prepay,
		&updated.Status,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Order{}, fmt.Errorf("sqlite.Repo.UpdateOrder: order %s: %w", numOrder, domain.ErrOrderNotFound)
		}
		return domain.Order{}, fmt.Errorf("sqlite.Repo.UpdateOrder: query failed: %w", err)
	}

	// Логирование изменений после обновления.
	logger.FromContext(ctx).
		LogAttrs(ctx, slog.LevelInfo, "Order updated",
			slog.String("numOrder", numOrder),
			slog.Any("orderUpData", orderUpMap),
		)

	return updated, nil
}

// DeleteOrder удаляет заказ.
func (r *Repo) DeleteOrder(ctx context.Context, numOrder string) error {
	logCtx := logger.FromContext(ctx)

	res, err := r.db.ExecContext(ctx, "DELETE FROM orders WHERE num = ?", numOrder)
	if err != nil {
		return fmt.Errorf("sqlite.Repo.DeleteOrder: query failed: %w", err)
	}

	// Контроль числа удаленных строк.
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite.Repo.DeleteOrder: counting the deleted rows: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("sqlite.Repo.DeleteOrder: %w", domain.ErrOrderNotFound)
	}

	logCtx.Info("delete order", slog.String("order", numOrder))

	return nil
}
