package handler

import (
	"net/http"
)

// RegisterRoute регистрирует HTTP-маршруты сервиса в мультиплексоре.
func RegisterRoute(srv *handlerSrv) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /order", srv.handleCreateOrder())
	mux.HandleFunc("GET /order/{num}", srv.handleGetOneOrder())
	mux.HandleFunc("PATCH /order/{num}", srv.handleUpdateOrder())
	mux.HandleFunc("DELETE /order/{num}", srv.handleDeleteOrder())
	mux.HandleFunc("GET /orders", srv.handleGetNumOrders())

	return mux
}
