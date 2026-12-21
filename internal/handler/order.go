// Package handler реализует HTTP-транспорт, роутинг и мидлвейры.
package handler

import (
	"encoding/json"
	"erplite/internal/domain"
	"erplite/internal/logger"
	"errors"
	"log/slog"
	"net/http"
)

// handlerSrv представляет объект API сервиса.
type handlerSrv struct {
	orderSrv domain.OrderService
}

// NewHandlerSrv создает API сервис.
func NewHandlerSrv(srv domain.OrderService) *handlerSrv {
	return &handlerSrv{orderSrv: srv}
}

// handleGetAllOrders получает все номера заказов.
func (h *handlerSrv) handleGetNumOrders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logCtx := logger.FromContext(r.Context())

		orders, err := h.orderSrv.GetNumOrders(r.Context())
		if err != nil {
			logCtx.Error(r.Context(), "failed get orders", err)
			http.Error(w, "Failed to get orders", http.StatusInternalServerError)
			return
		}

		response := struct {
			OrderNumbers []string `json:"orders_num"`
			Status       string   `json:"status"`
		}{
			OrderNumbers: orders,
			Status:       "success",
		}

		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			logCtx.Error(r.Context(), "error encoding get orders response", err)
		}
	}
}

// handleCreateOrder создает новый заказ.
func (h *handlerSrv) handleCreateOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logCtx := logger.FromContext(r.Context())

		numOrder, err := h.orderSrv.CreateNextOrder(r.Context())
		if err != nil {
			if errors.Is(err, domain.ErrOrderAlreadyExists) {
				http.Error(w, "Failed to create order", http.StatusConflict)
			} else {
				http.Error(w, "Failed to create order", http.StatusInternalServerError)
			}

			logCtx.Error(r.Context(), "failed to create order", err)
			return
		}

		response := struct {
			OrderNumber string `json:"order_number"`
			Status      string `json:"status"`
		}{
			OrderNumber: numOrder,
			Status:      "created",
		}

		w.WriteHeader(http.StatusCreated)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			logCtx.Error(r.Context(), "error encoding create order response", err)
		}
	}
}

// handleUpdateOrder обновляет заказ.
func (h *handlerSrv) handleUpdateOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logCtx := logger.FromContext(r.Context())

		numOrder := r.PathValue("num")

		var orderJSON OrderRequest

		if err := json.NewDecoder(r.Body).Decode(&orderJSON); err != nil {
			logCtx.Error(r.Context(), "error decoding update request", err)
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		orderUp := domain.OrderUpdateInput{
			Name:       orderJSON.Name,
			Phone:      orderJSON.Phone,
			DelivAdrs:  orderJSON.DelivAdrs,
			PayType:    orderJSON.PayType,
			TotalPrice: orderJSON.TotalPrice,
			Prepay:     orderJSON.Prepay,
			Status:     orderJSON.Status,
		}

		order, err := h.orderSrv.UpdateOrder(r.Context(), numOrder, orderUp)
		if err != nil {
			if errors.Is(err, domain.ErrOrderNotFound) {
				http.Error(w, "Order not found", http.StatusNotFound)
				return
			} else if errors.Is(err, domain.ErrNoFieldsToUpdate) {
				http.Error(w, "No fields provided for update", http.StatusBadRequest)
				return
			}
			logCtx.Error(r.Context(), "failed update order", err, slog.String("order", numOrder))
			http.Error(w, "Failed to update order", http.StatusInternalServerError)
			return
		}

		response := OrderResponse{
			Num:        order.Num,
			Name:       order.Name,
			Phone:      order.Phone,
			DelivAdrs:  order.DelivAdrs,
			PayType:    order.PayType,
			TotalPrice: order.TotalPrice,
			Prepay:     order.Prepay,
			Status:     order.Status,
		}

		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			logCtx.Error(r.Context(), "error encoding update response", err)
		}
	}
}

// handleDeleteOrder удаляет заказ.
func (h *handlerSrv) handleDeleteOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logCtx := logger.FromContext(r.Context())
		numOrder := r.PathValue("num")

		err := h.orderSrv.DeleteOrder(r.Context(), numOrder)
		if err != nil {
			if errors.Is(err, domain.ErrOrderNotFound) {
				http.Error(w, "Order not found", http.StatusNotFound)
				return
			}

			logCtx.Error(r.Context(), "failed to delete order", err, slog.String("order", numOrder))
			http.Error(w, "Failed to delete order", http.StatusInternalServerError)
			return
		}

		response := struct {
			OrderNumber string `json:"order_number"`
			Status      string `json:"status"`
		}{
			OrderNumber: numOrder,
			Status:      "deleted",
		}

		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			logCtx.Error(r.Context(), "error encoding delete response", err)
		}
	}
}

// handleGetOneOrder получает всю информации по одному заказу.
func (h *handlerSrv) handleGetOneOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logCtx := logger.FromContext(r.Context())
		numOrder := r.PathValue("num")

		orderValues, err := h.orderSrv.GetOrder(r.Context(), numOrder)
		if err != nil {
			if errors.Is(err, domain.ErrOrderNotFound) {
				http.Error(w, "Order not found", http.StatusNotFound)
				return
			}

			logCtx.Error(r.Context(), "failed get order", err, slog.String("order", numOrder))
			http.Error(w, "Failed to get order", http.StatusInternalServerError)
			return
		}

		response := struct {
			OrderValues domain.Order `json:"order_values"`
			Status      string       `json:"status"`
		}{
			OrderValues: orderValues,
			Status:      "success",
		}

		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			logCtx.Error(r.Context(), "error encoding get order response", err, slog.String("order", numOrder))
		}
	}
}
